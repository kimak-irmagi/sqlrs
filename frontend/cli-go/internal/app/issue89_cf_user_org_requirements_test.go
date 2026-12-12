// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/authsession"
	"github.com/sqlrs/cli/internal/client"
	"github.com/sqlrs/cli/internal/config"
)

const issue89CFToken = "cf-secret-not-for-output"
const issue89CFOrgJSON = `{"organization":{"id":"org_cf","slug":"acme","endpoint":"%s"},"membership":{"user_id":"usr_cf","organization_id":"org_cf","role":"admin"}}`

// CF03 uses actual handlers and a private HTTP endpoint. No real identity or
// remote account is involved (issue89-cli-coverage-followup-2026-10-27.md).
func issue89CFRemoteContext(endpoint string) commandContext {
	return commandContext{mode: "remote", profileName: "remote", output: "human", authToken: issue89CFToken,
		profile: config.ProfileConfig{Endpoint: endpoint}}
}

func issue89CFNoToken(t *testing.T, output string, err error) {
	t.Helper()
	if strings.Contains(output, issue89CFToken) || err != nil && strings.Contains(err.Error(), issue89CFToken) {
		t.Fatal("synthetic token leaked")
	}
}

func TestIssue89CFUserOrgParserAndHelpShortCircuit(t *testing.T) {
	for _, tc := range []struct {
		name      string
		org, help bool
		args      []string
	}{
		{"user-unicode", false, false, []string{"register", "—email", "x@example.test"}},
		{"org-unicode", true, false, []string{"create", "acme", "—name", "Acme"}},
		{"blank-ref", true, false, []string{"get", " "}},
		{"blank-slug", true, false, []string{"create", " "}},
		{"user-help", false, true, []string{"--help"}},
		{"org-help", true, true, []string{"--help"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				t.Error("argument/help path contacted service")
				w.WriteHeader(500)
			}))
			defer s.Close()
			ctx := issue89CFRemoteContext(s.URL)
			var out bytes.Buffer
			var err error
			if tc.org {
				err = runOrg(&out, ctx, tc.args, "human")
			} else {
				err = runUser(&out, ctx, tc.args, "human")
			}
			if tc.help {
				kind := "user"
				if tc.org {
					kind = "org"
				}
				if err != nil || !strings.Contains(out.String(), kind) {
					t.Fatal("missing matching help", out.String(), err)
				}
			} else {
				var exit *ExitError
				if !errors.As(err, &exit) || exit.Code != 2 {
					t.Fatal("lost argument refusal", err)
				}
				if out.Len() != 0 {
					t.Fatal("invalid command reported success", out.String())
				}
			}
			if requests != 0 {
				t.Fatal("unexpected request count", requests)
			}
			issue89CFNoToken(t, out.String(), err)
		})
	}
}

func TestIssue89CFUserOrgStructuredRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, method, path string
		org                bool
		args               []string
	}{
		{"me", "GET", "/v1/users/me", false, []string{"me"}},
		{"register", "PUT", "/v1/users/me", false, []string{"register"}},
		{"create-user", "PUT", "/v1/users/by-identity", false, []string{"create", "--identity-provider", "google", "--identity-issuer", "https://issuer.example.test", "--identity-subject", "sub-cf"}},
		{"create-org", "POST", "/v1/organizations", true, []string{"create", "acme"}},
		{"list-org", "GET", "/v1/organizations", true, []string{"ls"}},
		{"get-org", "GET", "/v1/organizations/acme", true, []string{"get", "acme"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != tc.method || r.URL.Path != tc.path {
					t.Error("unexpected request", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_, _ = io.WriteString(w, `{"error":{"code":"cf_refused","message":"CF structured refusal"}}`)
			}))
			defer s.Close()
			var out bytes.Buffer
			var err error
			ctx := issue89CFRemoteContext(s.URL)
			if tc.org {
				err = runOrg(&out, ctx, tc.args, "json")
			} else {
				err = runUser(&out, ctx, tc.args, "json")
			}
			if err == nil || !strings.Contains(err.Error(), "CF structured refusal") {
				t.Fatal("lost service refusal", err)
			}
			if requests != 1 || out.Len() != 0 {
				t.Fatal("refusal retried or reported success", requests, out.String())
			}
			issue89CFNoToken(t, out.String(), err)
		})
	}
}

type issue89CFWriter struct{ problem error }

func (w issue89CFWriter) Write([]byte) (int, error) { return 0, w.problem }

func TestIssue89CFOrganizationJSONWriteFailure(t *testing.T) {
	for _, args := range [][]string{{"create", "acme"}, {"get", "acme"}} {
		t.Run(args[0], func(t *testing.T) {
			for _, fail := range []bool{true, false} {
				t.Run(map[bool]string{true: "write-refused", false: "control"}[fail], func(t *testing.T) {
					requests := 0
					s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						requests++
						method, path := "GET", "/v1/organizations/acme"
						if args[0] == "create" {
							method, path = "POST", "/v1/organizations"
						}
						if r.Method != method || r.URL.Path != path {
							t.Error("unexpected request", r.Method, r.URL.Path)
						}
						w.Header().Set("Content-Type", "application/json")
						if args[0] == "create" {
							w.WriteHeader(http.StatusCreated)
						}
						_, _ = io.WriteString(w, strings.ReplaceAll(issue89CFOrgJSON, "%s", "https://example.test/acme"))
					}))
					defer s.Close()
					problem := errors.New("cf-output-refused")
					var out bytes.Buffer
					var writer io.Writer = &out
					if fail {
						writer = issue89CFWriter{problem}
					}
					err := runOrg(writer, issue89CFRemoteContext(s.URL), args, "json")
					if fail {
						if !errors.Is(err, problem) {
							t.Fatal("lost write error", err)
						}
					} else {
						var decoded struct {
							Organization struct {
								ID string `json:"id"`
							} `json:"organization"`
						}
						decodeErr := json.Unmarshal(out.Bytes(), &decoded)
						if err != nil || decodeErr != nil || decoded.Organization.ID != "org_cf" {
							t.Fatal("missing organization result", out.String(), err)
						}
					}
					if requests != 1 {
						t.Fatal("write outcome retried command", requests)
					}
					issue89CFNoToken(t, out.String(), err)
				})
			}
		})
	}
}

// CF03.5 distinguishes a completed remote creation from a subsequent profile
// failure. Output may already exist, but another create is never authorized.
func TestIssue89CFOrganizationCreatedButProfileNotSaved(t *testing.T) {
	for _, format := range []string{"human", "json"} {
		t.Run(format, func(t *testing.T) {
			requests := 0
			var canonical string
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != "POST" || r.URL.Path != "/v1/organizations" {
					t.Error("unexpected create request", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(201)
				_, _ = io.WriteString(w, strings.ReplaceAll(issue89CFOrgJSON, "%s", canonical))
			}))
			defer s.Close()
			canonical = s.URL + "/acme"
			if err := client.ValidateConnectionInfo(client.ConnectionInfo{InstallationID: "cf-installation", Endpoints: client.ConnectionEndpoints{Control: s.URL, Current: canonical}}); err != nil {
				t.Fatal("fixture must pass trust validation before persistence", err)
			}
			ctx := issue89CFRemoteContext(s.URL)
			ctx.profile.InstallationID = "cf-installation"
			ctx.profile.InstallationEndpoint = s.URL
			ctx.profile.Auth.Mode = "remoteSession"
			ctx.authTokenSource = authsession.TokenSourceStoredRemoteSession
			// No configured writable destination: existing persistence boundary
			// must refuse, not silently pick another profile or working directory.
			root := t.TempDir()
			ctx.cwd = root
			ctx.workspaceRoot = root
			var out bytes.Buffer
			err := runOrg(&out, ctx, []string{"create", "acme"}, format)
			var exit *ExitError
			if !errors.As(err, &exit) || exit.Code != 1 || !strings.Contains(err.Error(), "organization created; profile switch requires recovery") {
				t.Fatal("lost partial-success category", err)
			}
			if requests != 1 || !strings.Contains(out.String(), "acme") {
				t.Fatal("creation repeated or result lost", requests, out.String())
			}
			if _, err := os.Stat(filepath.Join(root, ".sqlrs")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("picked an unconfigured persistence target", err)
			}
			issue89CFNoToken(t, out.String(), err)
		})
	}
}

func TestIssue89CFOrganizationReconciliationNoOpScope(t *testing.T) {
	for _, variant := range []string{"already-scoped", "no-installation"} {
		t.Run(variant, func(t *testing.T) {
			ctx := issue89CFRemoteContext("https://example.test/acme")
			ctx.profile.Auth.Mode = "remoteSession"
			ctx.authTokenSource = authsession.TokenSourceStoredRemoteSession
			if variant == "already-scoped" {
				ctx.profile.InstallationEndpoint = "https://example.test"
			}
			var warnings bytes.Buffer
			if err := reconcileCreatedOrganization(ctx, client.Organization{Slug: "other", Endpoint: "https://untrusted.test"}, &warnings); err != nil || warnings.Len() != 0 {
				t.Fatal("out-of-scope profile was switched", warnings.String(), err)
			}
		})
	}
}
