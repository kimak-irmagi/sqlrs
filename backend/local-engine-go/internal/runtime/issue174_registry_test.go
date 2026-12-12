package runtime

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type s01RegistryTransport func(*http.Request) (*http.Response, error)

func (f s01RegistryTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type s01RegistryBody struct {
	io.Reader
	closed bool
	err    error
}

func (b *s01RegistryBody) Read(p []byte) (int, error) {
	if b.err != nil {
		return 0, b.err
	}
	return b.Reader.Read(p)
}
func (b *s01RegistryBody) Close() error { b.closed = true; return nil }

func s01RegistryIndex() string {
	return fmt.Sprintf(`{"schemaVersion":2,"mediaType":%q,"manifests":[{"mediaType":%q,"digest":%q,"platform":{"os":"linux","architecture":"amd64"}}]}`, ociIndexMediaType, ociManifestMediaType, "sha256:"+strings.Repeat("a", 64))
}

// S01/R01: malformed registry responses cannot bind a local tag, platform or
// partial identity. Existing fresh-index and scoped-bearer controls are retained.
func TestS01RegistryIndexRefusals(t *testing.T) {
	for _, kind := range []string{"status", "mime", "mime-syntax", "json", "schema", "empty", "body-type", "descriptor-type", "descriptor-digest", "oversize", "body-read", "transport", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			body := &s01RegistryBody{Reader: strings.NewReader(s01RegistryIndex())}
			requests := 0
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if kind == "cancelled" {
				cancel()
			}
			client := &http.Client{Transport: s01RegistryTransport(func(r *http.Request) (*http.Response, error) {
				requests++
				if r.Method != "GET" || r.URL.Path != "/v2/liquibase/liquibase/manifests/5.0.3" || r.Header.Get("Authorization") != "" {
					t.Fatal("unexpected registry request")
				}
				if kind == "transport" {
					return nil, errors.New("registry unavailable")
				}
				if kind == "cancelled" {
					return nil, r.Context().Err()
				}
				status := 200
				media := ociIndexMediaType
				raw := s01RegistryIndex()
				switch kind {
				case "status":
					status = 503
				case "mime":
					media = "text/plain"
				case "mime-syntax":
					media = "["
				case "json":
					raw = "{"
				case "schema":
					raw = strings.Replace(raw, `"schemaVersion":2`, `"schemaVersion":1`, 1)
				case "empty":
					raw = `{"schemaVersion":2,"manifests":[]}`
				case "body-type":
					raw = strings.Replace(raw, ociIndexMediaType, dockerIndexMediaType, 1)
				case "descriptor-type":
					raw = strings.Replace(raw, ociManifestMediaType, "application/unknown", 1)
				case "descriptor-digest":
					raw = strings.Replace(raw, "sha256:"+strings.Repeat("a", 64), "bad", 1)
				case "oversize":
					raw = strings.Repeat("x", maxRunnerIndexBytes+1)
				case "body-read":
					body.err = io.ErrUnexpectedEOF
				}
				body.Reader = strings.NewReader(raw)
				return &http.Response{StatusCode: status, Status: http.StatusText(status), Header: http.Header{"Content-Type": []string{media}}, Body: body, Request: r}, nil
			})}
			got, e := newRunnerImageResolver("http://registry.test", client).Resolve(ctx, "5.0.3", RunnerPlatform{OS: "linux", Architecture: "amd64"})
			if e == nil || !reflect.DeepEqual(got, RunnerImageBinding{}) || requests != 1 {
				t.Fatal("malformed registry granted binding", e, requests)
			}
			if kind != "transport" && kind != "cancelled" && !body.closed {
				t.Fatal("refused registry body leaked")
			}
		})
	}
}

func TestS01RegistryBearerRefusals(t *testing.T) {
	for _, kind := range []string{"scheme", "relative-realm", "scope", "token-status", "token-json", "token-empty", "access-token", "token-transport", "retry-transport"} {
		t.Run(kind, func(t *testing.T) {
			calls, tokens := 0, 0
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/token" {
					tokens++
					if r.Header.Get("Authorization") != "" {
						t.Error("registry token sent to token endpoint")
					}
					if r.URL.Query().Get("service") != "registry.test" || r.URL.Query().Get("scope") != "repository:liquibase/liquibase:pull" {
						t.Error("token scope changed")
					}
					switch kind {
					case "token-status":
						w.WriteHeader(403)
					case "token-json":
						_, _ = io.WriteString(w, "{")
					case "token-empty":
						_, _ = io.WriteString(w, `{}`)
					default:
						_, _ = io.WriteString(w, `{"access_token":"scoped"}`)
					}
					return
				}
				calls++
				if r.Header.Get("Authorization") == "Bearer scoped" {
					w.Header().Set("Content-Type", ociIndexMediaType)
					_, _ = io.WriteString(w, s01RegistryIndex())
					return
				}
				challenge := `Bearer realm="` + server.URL + `/token",service="registry.test"`
				switch kind {
				case "scheme":
					challenge = "Basic realm=test"
				case "relative-realm":
					challenge = `Bearer realm="/token"`
				case "scope":
					challenge += `,scope="repository:foreign/project:pull"`
				}
				w.Header().Set("Www-Authenticate", challenge)
				w.WriteHeader(401)
			}))
			defer server.Close()
			client := server.Client()
			native := client.Transport
			client.Transport = s01RegistryTransport(func(r *http.Request) (*http.Response, error) {
				if kind == "token-transport" && r.URL.Path == "/token" {
					return nil, io.ErrUnexpectedEOF
				}
				if kind == "retry-transport" && r.Header.Get("Authorization") != "" {
					return nil, io.ErrUnexpectedEOF
				}
				return native.RoundTrip(r)
			})
			got, e := newRunnerImageResolver(server.URL, client).Resolve(t.Context(), "latest", RunnerPlatform{OS: "linux", Architecture: "amd64"})
			if kind == "access-token" {
				if e != nil || got.ManifestDigest != "sha256:"+strings.Repeat("a", 64) || calls != 2 || tokens != 1 {
					t.Fatal("access token control failed", e, calls, tokens)
				}
			} else if e == nil || !reflect.DeepEqual(got, RunnerImageBinding{}) {
				t.Fatal("unsafe authentication granted binding", e)
			}
			if (kind == "scheme" || kind == "relative-realm" || kind == "scope") && tokens != 0 {
				t.Fatal("invalid challenge reached token endpoint")
			}
		})
	}
}

func TestS01RegistryRejectsDowngrade(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Www-Authenticate", `Bearer realm="http://registry.test/token"`)
		w.WriteHeader(401)
	}))
	defer server.Close()
	if got, e := newRunnerImageResolver(server.URL, server.Client()).Resolve(t.Context(), "latest", RunnerPlatform{OS: "linux", Architecture: "amd64"}); e == nil || !reflect.DeepEqual(got, RunnerImageBinding{}) {
		t.Fatal("TLS authentication downgraded", e)
	}
}
