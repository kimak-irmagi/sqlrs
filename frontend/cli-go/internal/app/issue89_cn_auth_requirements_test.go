// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/cli/internal/authsession"
	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/client"
)

// Keep the real app delegation even when another fixture replaces its hook.
var issue89CNDefaultProviderLoader = authProviderLoader

// CN02 tests callback wiring, not actual OAuth or the manager's refresh policy.
// Every unexpected manager action fails, so partial success cannot trigger an
// unnoticed rollback/retry. See the approved CN matrix in the CLI follow-up.
type issue89CNAuthManager struct {
	t       *testing.T
	login   func(authLoginOptions) (authLoginResult, error)
	logout  func(authLogoutOptions) (authLogoutResult, error)
	resolve func(authResolveOptions) (authResolvedBearerToken, error)
}

func (m issue89CNAuthManager) LoginOIDC(_ context.Context, o authLoginOptions) (authLoginResult, error) {
	if m.login == nil {
		m.t.Fatal("unexpected login")
	}
	return m.login(o)
}
func (m issue89CNAuthManager) Logout(_ context.Context, o authLogoutOptions) (authLogoutResult, error) {
	if m.logout == nil {
		m.t.Fatal("unexpected logout/rollback")
	}
	return m.logout(o)
}
func (m issue89CNAuthManager) ResolveBearerToken(_ context.Context, o authResolveOptions) (authResolvedBearerToken, error) {
	if m.resolve == nil {
		m.t.Fatal("unexpected token resolution")
	}
	return m.resolve(o)
}
func (m issue89CNAuthManager) Status(context.Context, authStatusOptions) (authStatusResult, error) {
	m.t.Fatal("unexpected status")
	return authStatusResult{}, nil
}

func issue89CNInstallAuth(t *testing.T, m authManager, loader func(context.Context, string, string) (client.AuthProviderConfiguration, error)) {
	t.Helper()
	factory, previousLoader := authManagerFactory, authProviderLoader
	t.Cleanup(func() { authManagerFactory, authProviderLoader = factory, previousLoader })
	authManagerFactory = func() authManager { return m }
	if loader != nil {
		authProviderLoader = loader
	}
	t.Setenv("SQLRS_TOKEN", "")
}

// issue89CNProvider supplies the current installation-owned exchange contract
// while preserving CN02/CN03's provider-field and callback observations. See
// docs/adr/2026-11-14-issue174-inherited-test-adaptation.md.
func issue89CNProvider(control string) client.AuthProviderConfiguration {
	return client.AuthProviderConfiguration{
		ID: "google", DisplayName: "CN Google", Adapter: "oidc", ConfigurationVersion: 2,
		Flow: "authorizationCodePKCE", Issuer: "https://issuer.example.test", ClientID: "cn-client",
		AuthorizationEndpoint:                      "https://issuer.example.test/authorize",
		ExchangeEndpoint:                           control + "/v1/auth/providers/google/exchange",
		RefreshEndpoint:                            control + "/v1/auth/providers/google/refresh",
		RevocationEndpoint:                         "https://issuer.example.test/revoke",
		AuthorizationResponseISSParameterSupported: true, Scopes: []string{"openid"},
	}
}

func TestIssue89CNDefaultProviderDelegation(t *testing.T) {
	for _, refuse := range []bool{false, true} {
		t.Run(map[bool]string{false: "provider", true: "refusal"}[refuse], func(t *testing.T) {
			requests := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != "GET" || r.URL.Path != "/v1/auth/providers/google" || r.Header.Get("Authorization") != "" {
					t.Error("unexpected public-provider request")
				}
				w.Header().Set("Content-Type", "application/json")
				if refuse {
					w.WriteHeader(403)
					_, _ = io.WriteString(w, `{"code":"cn_provider_refused","message":"CN provider refusal"}`)
					return
				}
				if err := json.NewEncoder(w).Encode(issue89CNProvider("http://" + r.Host)); err != nil {
					t.Error(err)
				}
			}))
			defer s.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			got, err := issue89CNDefaultProviderLoader(ctx, s.URL, "google")
			if refuse {
				var problem *client.ErrorResponseError
				if !errors.As(err, &problem) || problem.Code != "cn_provider_refused" || problem.StatusCode != 403 {
					t.Fatal("lost structured provider refusal", err)
				}
			} else if err != nil || !reflect.DeepEqual(got, issue89CNProvider(s.URL)) {
				t.Fatal("default delegation lost provider", err)
			}
			if requests != 1 {
				t.Fatal("unexpected provider request count", requests)
			}
		})
	}
}

func TestIssue89CNProviderCallbackWiring(t *testing.T) {
	for _, action := range []string{"logout", "resolve"} {
		for _, refuse := range []bool{false, true} {
			t.Run(action+map[bool]string{false: "/provider", true: "/refusal"}[refuse], func(t *testing.T) {
				root := t.TempDir()
				setTestDirs(t, root)
				endpoint := "https://endpoint.example.invalid/acme"
				writeProjectConfig(t, root, authTestConfig("remote", endpoint, "remoteSession"))
				problem := errors.New("cn-provider-unavailable")
				managerCalls, loaderCalls := 0, 0
				want := issue89CNProvider("https://endpoint.example.invalid")
				check := func(callback func(context.Context, string) (authsession.ProviderConfiguration, error)) error {
					managerCalls++
					if callback == nil {
						t.Fatal("missing provider callback")
					}
					got, err := callback(t.Context(), "google")
					if refuse {
						if !errors.Is(err, problem) || !reflect.DeepEqual(got, authsession.ProviderConfiguration{}) {
							t.Fatal("lost callback refusal or returned partial provider", err)
						}
						return err
					}
					expected := authsession.ProviderConfiguration{ID: want.ID, Issuer: want.Issuer, ClientID: want.ClientID, RefreshEndpoint: want.RefreshEndpoint}
					if action == "logout" {
						expected.RevocationEndpoint = want.RevocationEndpoint
					}
					if err != nil || !reflect.DeepEqual(got, expected) {
						t.Fatal("provider mapping lost fields", got, err)
					}
					return nil
				}
				m := issue89CNAuthManager{t: t}
				if action == "logout" {
					m.logout = func(o authLogoutOptions) (authLogoutResult, error) {
						return authLogoutResult{}, check(o.ProviderResolver)
					}
				} else {
					m.resolve = func(o authResolveOptions) (authResolvedBearerToken, error) {
						err := check(o.ProviderResolver)
						return authResolvedBearerToken{Token: "cn-resolved"}, err
					}
				}
				issue89CNInstallAuth(t, m, func(_ context.Context, url, provider string) (client.AuthProviderConfiguration, error) {
					loaderCalls++
					if url != endpoint || provider != "google" {
						t.Fatal("wrong provider binding")
					}
					if refuse {
						return client.AuthProviderConfiguration{}, problem
					}
					return want, nil
				})
				var out, diagnostics bytes.Buffer
				var err error
				if action == "logout" {
					err = runAuth(&out, &diagnostics, root, cli.GlobalOptions{Workspace: root}, []string{"logout"})
				} else {
					ctx := issue89CFRemoteContext(endpoint)
					ctx.authToken = ""
					ctx.profile.Auth.Mode = "remoteSession"
					_, err = resolveEffectiveAuthToken(t.Context(), ctx)
				}
				if refuse {
					if !errors.Is(err, problem) {
						t.Fatal("outer operation lost callback refusal", err)
					}
				} else if err != nil {
					t.Fatal(err)
				}
				if managerCalls != 1 || loaderCalls != 1 {
					t.Fatal("callback not invoked exactly once", managerCalls, loaderCalls)
				}
				issue89CFNoToken(t, out.String()+diagnostics.String(), err)
			})
		}
	}
}

func TestIssue89CNAuthEarlyRefusals(t *testing.T) {
	for _, variant := range []string{"unicode", "provider-refusal"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			setTestDirs(t, root)
			contents := authTestConfig("remote", "https://endpoint.example.invalid", "remoteSession")
			writeProjectConfig(t, root, contents)
			loaderCalls := 0
			problem := errors.New("cn-discovery-refused")
			issue89CNInstallAuth(t, issue89CNAuthManager{t: t}, func(context.Context, string, string) (client.AuthProviderConfiguration, error) {
				loaderCalls++
				return client.AuthProviderConfiguration{}, problem
			})
			args := []string{"login", "google"}
			if variant == "unicode" {
				args = append(args, "—no-browser")
			}
			var out, diagnostics bytes.Buffer
			err := runAuth(&out, &diagnostics, root, cli.GlobalOptions{Workspace: root}, args)
			if variant == "unicode" {
				var exit *ExitError
				if !errors.As(err, &exit) || exit.Code != 2 || loaderCalls != 0 {
					t.Fatal("unicode flags reached discovery", err, loaderCalls)
				}
			} else if !errors.Is(err, problem) || loaderCalls != 1 {
				t.Fatal("lost discovery refusal", err, loaderCalls)
			}
			if out.Len() != 0 {
				t.Fatal("early refusal reported login success")
			}
			if got, err := os.ReadFile(filepath.Join(root, ".sqlrs", "config.yaml")); err != nil || string(got) != contents {
				t.Fatal("early refusal rewrote configuration", err)
			}
			issue89CFNoToken(t, out.String()+diagnostics.String(), err)
		})
	}
}

func TestIssue89CNAuthLoginOutputFailure(t *testing.T) {
	for _, fail := range []bool{true, false} {
		t.Run(map[bool]string{true: "writer-refusal", false: "control"}[fail], func(t *testing.T) {
			requests := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != "GET" || r.URL.Path != "/v1/users/me" || r.Header.Get("Authorization") != "Bearer "+issue89CFToken {
					t.Error("unexpected post-login reconciliation request")
				}
				w.WriteHeader(http.StatusNotFound)
			}))
			defer s.Close()
			root := t.TempDir()
			setTestDirs(t, root)
			contents := "client:\n  output: json\n" + authTestConfig("remote", s.URL, "remoteSession")
			writeProjectConfig(t, root, contents)
			calls, loaderCalls := 0, 0
			provider := issue89CNProvider(s.URL)
			issue89CNInstallAuth(t, issue89CNAuthManager{t: t, login: func(o authLoginOptions) (authLoginResult, error) {
				calls++
				if o.InstallationID != "installation-1" || o.ControlEndpoint != s.URL || o.ExchangeEndpoint != provider.ExchangeEndpoint || o.RefreshEndpoint != provider.RefreshEndpoint || !o.RequireCallbackIssuer {
					t.Fatal("login lost installation-owned exchange binding")
				}
				return authLoginResult{LoggedIn: true, Provider: "google", BearerToken: issue89CFToken, AuthorizationURL: "https://authorization.invalid/private-cn"}, nil
			}}, func(_ context.Context, endpoint, id string) (client.AuthProviderConfiguration, error) {
				loaderCalls++
				if endpoint != s.URL || id != provider.ID {
					t.Fatal("wrong login provider binding")
				}
				return provider, nil
			})
			var out, diagnostics bytes.Buffer
			var writer io.Writer = &out
			problem := errors.New("cn-json-writer-refused")
			if fail {
				writer = issue89CFWriter{problem: problem}
			}
			err := runAuth(writer, &diagnostics, root, cli.GlobalOptions{Workspace: root}, []string{"login", "google"})
			if fail {
				if !errors.Is(err, problem) {
					t.Fatal("lost JSON write refusal", err)
				}
			} else {
				var decoded map[string]any
				if err != nil || json.Unmarshal(out.Bytes(), &decoded) != nil || decoded["provider"] != "google" {
					t.Fatal("missing sanitized login JSON", err)
				}
			}
			if calls != 1 || loaderCalls != 1 || requests != 1 {
				t.Fatal("wrong login/discovery/reconciliation count", calls, loaderCalls, requests)
			}
			issue89CFNoToken(t, out.String()+diagnostics.String(), err)
			if strings.Contains(out.String()+diagnostics.String(), "private-cn") {
				t.Fatal("post-login authorization URL leaked")
			}
		})
	}
}

func TestIssue89CNAuthLoginReconciliationFailure(t *testing.T) {
	for _, format := range []string{"human", "json"} {
		t.Run(format, func(t *testing.T) {
			loginCalls, requests := 0, 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if loginCalls != 1 || r.Method != "GET" || r.URL.Path != "/v1/users/me" {
					t.Error("reconciliation did not follow completed login")
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(403)
				_, _ = io.WriteString(w, `{"code":"cn_reconcile_refused","message":"CN reconciliation refused"}`)
			}))
			defer s.Close()
			root := t.TempDir()
			setTestDirs(t, root)
			contents := "client:\n  output: " + format + "\n" + authTestConfig("remote", s.URL, "remoteSession")
			writeProjectConfig(t, root, contents)
			issue89CNInstallAuth(t, issue89CNAuthManager{t: t, login: func(o authLoginOptions) (authLoginResult, error) {
				loginCalls++
				if o.InstallationID != "installation-1" || o.ControlEndpoint != s.URL || !o.RequireCallbackIssuer {
					t.Fatal("login lost installation trust binding")
				}
				return authLoginResult{LoggedIn: true, Provider: "google", BearerToken: issue89CFToken}, nil
			}}, func(context.Context, string, string) (client.AuthProviderConfiguration, error) {
				return issue89CNProvider(s.URL), nil
			})
			var out, diagnostics bytes.Buffer
			err := runAuth(&out, &diagnostics, root, cli.GlobalOptions{Workspace: root}, []string{"login", "google"})
			var exit *ExitError
			if !errors.As(err, &exit) || exit.Code != 1 || !strings.Contains(err.Error(), "login succeeded; endpoint reconciliation requires recovery") {
				t.Fatal("lost partial-success outcome", err)
			}
			if loginCalls != 1 || requests != 1 || out.Len() == 0 || !strings.Contains(diagnostics.String(), "CN reconciliation refused") {
				t.Fatal("lost login-before-refusal evidence", loginCalls, requests)
			}
			if got, err := os.ReadFile(filepath.Join(root, ".sqlrs", "config.yaml")); err != nil || string(got) != contents {
				t.Fatal("reconciliation refusal changed profile", err)
			}
			issue89CFNoToken(t, out.String()+diagnostics.String(), err)
		})
	}
}
