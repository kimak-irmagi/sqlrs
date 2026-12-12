package remotesource

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/sqlrs/cli/internal/client"
)

// TestLiquibaseSearchPathTransportRetry exercises SP10's real JSON/HTTP/source
// handshake independently of either normalizer. The stub accepts a queued job,
// not a successful transformation: explicit-none lookup failure and authoritative
// server admission are qualified separately in the engine tests.
func TestLiquibaseSearchPathTransportRetry(t *testing.T) {
	for _, consumer := range []string{"prepare", "plan", "cache_explain"} {
		for _, mode := range []string{"inherit", "empty_override", "explicit_roots", "explicit_none"} {
			t.Run(consumer+"/"+mode, func(t *testing.T) {
				root := t.TempDir()
				base := filepath.Join(root, "nested", "invocation")
				const relativeDefaults = "nested/invocation/config/lb.properties"
				contents := "liquibase.searchPath=db\n"
				if mode == "inherit" {
					contents = "# no configured search list\n"
				}
				if err := writeSourceFile(root, relativeDefaults, contents); err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256([]byte(contents))
				digest := hex.EncodeToString(sum[:])
				args := []string{"update", "--changelog-file", "master.xml", "--defaults-file", filepath.Join(base, "config", "lb.properties")}
				switch mode {
				case "empty_override":
					// Empty CLI must survive transport; it does not override the
					// nonempty defaults. This is separate from effective inherit.
					args = append(args, "--search-path", "")
				case "explicit_roots":
					args = append(args, "--search-path", filepath.Join(base, "db")+","+base)
				case "explicit_none":
					args = append(args, "--search-path=,")
				}
				request := client.PrepareJobRequest{PrepareKind: "lb", ImageID: "postgres:17", LiquibaseArgs: args, WorkDir: base, PlanOnly: consumer == "plan"}
				endpoint := "/v1/prepare-jobs"
				if consumer == "cache_explain" {
					endpoint = "/v1/cache/explain/prepare"
				}
				var mu sync.Mutex
				var received []client.PrepareJobRequest
				var uploaded []string
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodPut && r.URL.Path == "/v1/source-blobs/sha256/"+digest {
						body, err := io.ReadAll(r.Body)
						if err != nil {
							http.Error(w, err.Error(), http.StatusBadRequest)
							return
						}
						mu.Lock()
						uploaded = append(uploaded, string(body))
						mu.Unlock()
						w.WriteHeader(http.StatusNoContent)
						return
					}
					if r.Method != http.MethodPost || r.URL.Path != endpoint {
						http.NotFound(w, r)
						return
					}
					var decoded client.PrepareJobRequest
					decoder := json.NewDecoder(r.Body)
					decoder.DisallowUnknownFields()
					if err := decoder.Decode(&decoded); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					mu.Lock()
					received = append(received, decoded)
					count := len(received)
					mu.Unlock()
					w.Header().Set("Content-Type", "application/json")
					if count == 1 {
						w.WriteHeader(http.StatusConflict)
						_ = json.NewEncoder(w).Encode(client.SourceInputsMissingErrorResponse{Code: "source_inputs_missing", Message: "owned defaults needed", MissingManifestEntries: []client.SourceMissingManifestEntry{{Path: relativeDefaults, Kind: "file_hash"}}, MissingBlobs: []client.SourceMissingBlob{{Path: relativeDefaults, Hash: "sha256:" + digest}}})
						return
					}
					w.Header().Set("Location", "/v1/prepare-jobs/search-job")
					w.WriteHeader(http.StatusAccepted)
					_ = json.NewEncoder(w).Encode(client.PrepareJobAccepted{JobID: "search-job", StatusURL: "/v1/prepare-jobs/search-job", EventsURL: "/v1/prepare-jobs/search-job/events"})
				}))
				t.Cleanup(server.Close)
				api := client.New(server.URL, client.Options{})
				submit := api.CreatePrepareJob
				if consumer == "cache_explain" {
					submit = api.AdmitLiquibaseCacheExplain
				}
				accepted, err := Execute(context.Background(), Options{Enabled: true, WorkspaceRoot: root, WorkDir: base, Uploader: api}, request, submit)
				if err != nil || accepted.JobID != "search-job" {
					t.Fatalf("source retry failed: %+v %v", accepted, err)
				}
				mu.Lock()
				defer mu.Unlock()
				if len(received) != 2 || !reflect.DeepEqual(uploaded, []string{contents}) {
					t.Fatalf("wrong protocol sequence: posts=%d uploads=%q", len(received), uploaded)
				}
				for _, wire := range received {
					if !reflect.DeepEqual(wire.LiquibaseArgs, args) || wire.WorkDir != base || wire.PlanOnly != request.PlanOnly {
						t.Errorf("resource/search/plan semantics changed over JSON or retry: %+v", wire)
					}
					if wire.SourceManifest == nil || wire.SourceManifest.WorkspaceRef == nil || wire.SourceManifest.WorkspaceRef.RootPath != root || wire.SourceManifest.WorkspaceRef.WorkDir != base {
						t.Errorf("source coordinate base changed: %+v", wire.SourceManifest)
					}
				}
				if received[1].SourceManifest == nil || received[1].SourceManifest.Files[relativeDefaults] != "sha256:"+digest {
					t.Error("retry lost requested defaults bytes/hash")
				}
			})
		}
	}
}
