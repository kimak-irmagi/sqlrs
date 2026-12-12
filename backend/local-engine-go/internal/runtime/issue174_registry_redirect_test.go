package runtime

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// S01/R01: exercise actual net/http redirects between unrelated hostnames,
// with real token exchange. Only the challenged registry receives its bearer;
// neither a token request nor a foreign redirect target inherits credentials.
func TestS01RegistryRedirectCredentialScope(t *testing.T) {
	for _, phase := range []string{"manifest", "token"} {
		t.Run(phase, func(t *testing.T) {
			var registryCalls, tokenCalls, foreignCalls, leaks atomic.Int32
			foreign := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				foreignCalls.Add(1)
				if r.Header.Get("Authorization") != "" {
					leaks.Add(1)
				}
				if phase == "token" {
					_, _ = io.WriteString(w, `{"token":"private-redirect-canary"}`)
				} else {
					w.Header().Set("Content-Type", ociIndexMediaType)
					_, _ = io.WriteString(w, s01RegistryIndex())
				}
			}))
			defer foreign.Close()
			// localhost differs from the registry's 127.0.0.1 authority; both are owned
			// loopback servers and no external endpoint is contacted.
			foreignURL := strings.Replace(foreign.URL, "127.0.0.1", "localhost", 1)
			var registry *httptest.Server
			registry = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/token" {
					tokenCalls.Add(1)
					if r.Header.Get("Authorization") != "" {
						leaks.Add(1)
					}
					if r.URL.Query().Get("scope") != "repository:liquibase/liquibase:pull" {
						t.Error("changed token scope")
					}
					if phase == "token" {
						http.Redirect(w, r, foreignURL+"/token", http.StatusFound)
					} else {
						_, _ = io.WriteString(w, `{"token":"private-redirect-canary"}`)
					}
					return
				}
				registryCalls.Add(1)
				if r.Header.Get("Authorization") == "" {
					w.Header().Set("Www-Authenticate", fmt.Sprintf(`Bearer realm=%q,service="owned-registry"`, registry.URL+"/token"))
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				if r.Header.Get("Authorization") != "Bearer private-redirect-canary" {
					t.Error("registry received wrong scoped credential")
				}
				if phase == "manifest" {
					http.Redirect(w, r, foreignURL+"/manifest", http.StatusFound)
				} else {
					w.Header().Set("Content-Type", ociIndexMediaType)
					_, _ = io.WriteString(w, s01RegistryIndex())
				}
			}))
			defer registry.Close()
			got, err := newRunnerImageResolver(registry.URL, registry.Client()).Resolve(t.Context(), "latest", RunnerPlatform{OS: "linux", Architecture: "amd64"})
			if err != nil || got.ManifestDigest != "sha256:"+strings.Repeat("a", 64) || registryCalls.Load() != 2 || tokenCalls.Load() != 1 || foreignCalls.Load() != 1 || leaks.Load() != 0 {
				t.Fatal("redirect escaped credential scope or lost binding", err, registryCalls.Load(), tokenCalls.Load(), foreignCalls.Load(), leaks.Load())
			}
		})
	}
}
