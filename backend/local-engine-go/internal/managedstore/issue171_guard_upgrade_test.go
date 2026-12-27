package managedstore

import (
	"context"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"path/filepath"
	"reflect"
	"testing"
)

// BG1/BG2. Install the frozen predecessor independently of managed startup.
// See issue171-b-handoff-review-2026-12-25.
func bgPrior(t *testing.T, path string) niSnapshot {
	t.Helper()
	db := niBaseline(t, path)
	niSeedHistory(t, db, "succeeded")
	niExec(t, db, "PRAGMA foreign_keys=OFF")
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := queue.InstallLiquibaseMainPathSchema(t.Context(), tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	before := niSnapshotAll(t, db)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return before
}
func TestIssue171BG1Upgrade(t *testing.T) {
	for _, mode := range []string{"fresh", "prior", "lost"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "state.db")
			var before niSnapshot
			if mode != "fresh" {
				before = bgPrior(t, path)
			}
			trace := &niSQLTrace{lostCommitReply: mode == "lost"}
			db := openNIAudited(t, path, trace)
			format, err := Initialize(t.Context(), db, func(context.Context) error { return nil })
			if err != nil || !trace.committed {
				t.Fatal("install", err)
			}
			niAssertTarget(t, db)
			after := niSnapshotAll(t, db)
			if mode != "fresh" {
				changed := 0
				for name, obj := range before.Catalog {
					if obj != after.Catalog[name] {
						changed++
						before.Catalog[name] = after.Catalog[name]
					}
				}
				if changed != 4 || !reflect.DeepEqual(before, after) {
					t.Fatal("unexpected catalog or data changes", changed)
				}
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				again := &niSQLTrace{}
				db = openNIAudited(t, path, again)
				saved, err := Initialize(t.Context(), db, nil)
				if err != nil || format != saved || again.mutations() != 0 {
					t.Fatal("reopen", err, again.mutations())
				}
				niAssertUnchanged(t, db, after)
				db.Close()
			}
		})
	}
}
func TestIssue171BG2Atomicity(t *testing.T) {
	for _, cut := range []string{"mixed", "altered", "read", "drop", "create", "commit"} {
		t.Run(cut, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "store.db")
			before := bgPrior(t, path)
			trace := &niSQLTrace{}
			switch cut {
			case "mixed", "altered":
				db := niOpen(t, path)
				name := "prepare_liquibase_session_cursor_guard"
				defs, err := queue.MainPathSchemaDefinitions(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				definition := defs[name]
				if cut == "altered" {
					definition = "CREATE TRIGGER " + name + " BEFORE UPDATE ON prepare_liquibase_sessions BEGIN SELECT 1; END"
				}
				niExec(t, db, "DROP TRIGGER "+name)
				niExec(t, db, definition)
				before = niSnapshotAll(t, db)
				db.Close()
			case "read":
				trace.faults = []niOrderedFault{{kind: "query", needle: "sqlite_master", when: "before", requireWrite: true}}
			case "drop", "create":
				prefix := "DROP TRIGGER"
				if cut == "create" {
					prefix = "CREATE TRIGGER"
				}
				trace.faults = []niOrderedFault{{kind: "exec", needle: prefix, when: "after", skip: 2}}
			case "commit":
				trace.faults = []niOrderedFault{{kind: "commit", when: "before"}}
			}
			db := openNIAudited(t, path, trace)
			_, err := Initialize(t.Context(), db, nil)
			if err == nil || trace.hits() != len(trace.faults) || len(trace.faults) == 0 && trace.mutations() != 0 {
				t.Fatal("unsafe upgrade", err, trace.hits(), trace.mutations())
			}
			db.Close()
			niAssertUnchanged(t, niOpen(t, path), before)
		})
	}
}
