package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/registry"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
	storeSQLite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// Every runtime method is deliberately unavailable: a state-only deletion must
// not invent native work. Real managed metadata/fence/files supply the oracle.
type issue171NoNativeDeletion struct{ engineRuntime.Runtime }

// A09 exercises the actual HTTP route and deletion manager, not a stubbed
// DeleteResult. An actual pending common-copy assignment protects real bytes;
// this ordinary wiring check claims no SQL or native publication success.
// Requirements: issue171 delivery plan section 4A, DF07.
func TestIssue171A09DeletionHTTPContract(t *testing.T) {
	for _, variant := range []string{"leaf-blocked", "force-blocked", "recursive-blocked", "dry-run-blocked", "eligible-control"} {
		t.Run(variant, func(t *testing.T) {
			// Resolve the macOS temporary directory alias before opening the managed store.
			root, err := filepath.EvalSymlinks(t.TempDir())
			mustIssue171HTTP(t, err)
			db, err := sql.Open("sqlite", filepath.Join(root, "catalog.db"))
			mustIssue171HTTP(t, err)
			t.Cleanup(func() { _ = db.Close() })
			format, err := managedstore.Initialize(t.Context(), db, func(context.Context) error { return nil })
			mustIssue171HTTP(t, err)
			st, err := storeSQLite.New(db)
			mustIssue171HTTP(t, err)
			q, err := queue.New(db)
			mustIssue171HTTP(t, err)
			secrets, err := instanceaccess.OpenSecrets(filepath.Join(root, "secrets"))
			mustIssue171HTTP(t, err)
			t.Cleanup(func() { _ = secrets.Close() })
			access, err := instanceaccess.NewServiceWithPublicationPins(db, secrets, format.DomainRef, q)
			mustIssue171HTTP(t, err)
			identities, err := managedidentity.NewService(st)
			mustIssue171HTTP(t, err)
			identity, err := managedidentity.NewOwner(identities, format.DomainRef, strings.Repeat("d", 64))
			mustIssue171HTTP(t, err)
			selected, err := identity.ResolveBase(t.Context(), "sha256:"+strings.Repeat("c", 64))
			mustIssue171HTTP(t, err)
			source, image := strings.Repeat("a", 64), "postgres@sha256:"+strings.Repeat("c", 64)
			mustIssue171HTTP(t, st.CreateState(t.Context(), store.StateCreate{StateID: source, StateFingerprint: source, ImageID: image, PrepareKind: "psql", LineageRef: selected.LineageRef, IdentityDigest: selected.IdentityDigest, CreatedAt: "2026-12-15T00:00:00Z"}))
			fs := statefs.NewManager(statefs.Options{Backend: "copy", StateStoreRoot: root})
			dir, err := fs.StateDir(root, image, source)
			mustIssue171HTTP(t, err)
			mustIssue171HTTP(t, os.MkdirAll(dir, 0700))
			payload := filepath.Join(dir, "keep")
			mustIssue171HTTP(t, os.WriteFile(payload, []byte("independent source bytes"), 0600))
			mustIssue171HTTP(t, os.WriteFile(statefs.PublishedMarkerPath(dir, fs.Kind()), []byte("ok"), 0600))
			blocked := variant != "eligible-control"
			if blocked {
				_, err := access.Assign(t.Context(), "issue171-http-owner", filepath.Join(root, "jobs", "http-owner", "copy"), source, selected.IdentityBinding)
				mustIssue171HTTP(t, err)
			}
			rt := &issue171NoNativeDeletion{}
			owner, err := prepare.NewPrepareService(prepare.Options{Identity: identity, Access: access, Store: st, Queue: q, Runtime: rt, DBMS: dbms.NewPostgres(rt), StateFS: fs, StateStoreRoot: root})
			mustIssue171HTTP(t, err)
			deleter, err := deletion.NewManager(deletion.Options{Store: st, Access: access, Runtime: rt, StateFS: fs, StateStoreRoot: root, StateDeletionFence: owner.GuardStateDeletion})
			mustIssue171HTTP(t, err)
			handler := NewHandler(Options{AuthToken: "secret", Registry: registry.New(st), Prepare: owner, Deletion: deleter})
			query := ""
			switch variant {
			case "force-blocked":
				query = "?force=true"
			case "recursive-blocked":
				query = "?recurse=true&force=true"
			case "dry-run-blocked":
				query = "?dry_run=true"
			}
			request := httptest.NewRequest(http.MethodDelete, "/v1/states/"+source+query, nil)
			request.Header.Set("Authorization", "Bearer secret")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			wantCode, wantOutcome, reason := http.StatusOK, deletion.OutcomeDeleted, ""
			if blocked {
				wantCode, wantOutcome, reason = http.StatusConflict, deletion.OutcomeBlocked, deletion.BlockActiveTasks
			}
			if variant == "dry-run-blocked" {
				// Existing HTTP policy returns a successful projection for a dry
				// run, including its unchanged blocked outcome and reason.
				wantCode = http.StatusOK
			}
			if response.Code != wantCode {
				t.Fatal("wrong HTTP deletion status", response.Code)
			}
			var actual map[string]any
			mustIssue171HTTP(t, json.Unmarshal(response.Body.Bytes(), &actual))
			encoded, err := json.Marshal(deletion.DeleteResult{DryRun: variant == "dry-run-blocked", Outcome: wantOutcome, Root: deletion.DeleteNode{Kind: "state", ID: source, Blocked: reason}})
			mustIssue171HTTP(t, err)
			var expected map[string]any
			mustIssue171HTTP(t, json.Unmarshal(encoded, &expected))
			if !reflect.DeepEqual(actual, expected) {
				t.Fatal("HTTP deletion changed public shape or blocked reason", actual)
			}
			_, found, err := st.GetState(t.Context(), source)
			if err != nil || found != blocked {
				t.Fatal("HTTP result disagrees with durable state", found, err)
			}
			if blocked {
				data, err := os.ReadFile(payload)
				if err != nil || string(data) != "independent source bytes" {
					t.Fatal("blocked HTTP deletion changed bytes", err)
				}
				mustIssue171HTTP(t, statefs.VerifyPublishedMarker(dir, fs.Kind()))
			} else if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Fatal("eligible deletion retained bytes", err)
			}
		})
	}
}

func mustIssue171HTTP(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
