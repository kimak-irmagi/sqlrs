package managedstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	storesqlite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// searchPreflightRequest is a literal current-format inheritance control for
// SP16/F7. No source filesystem is accessed when reopening saved metadata.
// Other binding-mode/corruption controls are separate from this revision matrix.
func searchPreflightRequest(t *testing.T, image string, revision json.RawMessage) string {
	t.Helper()
	snapshot := map[string]any{
		"normalized_args":    []string{"update", "--changelog-file", "master.xml"},
		"container_work_dir": "/sqlrs/view/project",
		"mounts":             []string{"/sqlrs/view/project"},
		"search_binding": map[string]any{
			"mode": "inherit", "roots": []any{},
			"resources": []any{map[string]any{"operand_kind": "relative_resource", "resource_name": "master.xml", "path": "master.xml"}},
		},
	}
	if revision != nil {
		snapshot["search_semantics_revision"] = revision
	}
	encoded, err := json.Marshal(map[string]any{"prepare_kind": "lb", "image_id": image, "liquibase_version": "latest", "work_dir": "/project", "liquibase_args": []string{"update", "--changelog-file", "master.xml"}, "_sqlrs_container_admission": snapshot})
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

// searchPreflightSeed closes a complete, checkpointed store before copying its
// bytes into independent test-owned databases. No live SQLite file is copied.
func searchPreflightSeed(t *testing.T) ([]byte, string) {
	t.Helper()
	return searchPreflightStoreSeed(t, true)
}

// searchPreflightStoreSeed also constructs the independent unfinished-psql
// control without ever admitting an LB job. E13 authorizes current-owner setup;
// this control grants no authority to retire another job's source lease.
func searchPreflightStoreSeed(t *testing.T, admitGuard bool) ([]byte, string) {
	t.Helper()
	seed := searchPreflightCurrentStore(t, admitGuard)
	var seedPath, image string
	var ordinal int
	var databaseName string
	if err := seed.QueryRow(`PRAGMA database_list`).Scan(&ordinal, &databaseName, &seedPath); err != nil {
		t.Fatal(err)
	}
	if err := seed.QueryRow(`SELECT image_id FROM prepare_jobs WHERE job_id='psql-history'`).Scan(&image); err != nil {
		t.Fatal(err)
	}
	if _, err := seed.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}
	seedBytes, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatal(err)
	}
	return seedBytes, image
}

// TestLiquibaseSearchPathStartupRevision exercises Initialize rather
// than a JSON helper: refused startup must issue no DDL/DML, invoke no native
// inventory and preserve all rows/catalog/owners across two physical reopens.
// Requirements: liquibase-search-path-tests.md SP16, F7 and the component §5.
func TestLiquibaseSearchPathStartupRevision(t *testing.T) {
	ctx := context.Background()
	seedBytes, image := searchPreflightSeed(t)
	variants := []struct {
		name     string
		revision json.RawMessage
	}{
		{"missing", nil}, {"null", json.RawMessage(`null`)}, {"string", json.RawMessage(`"1"`)}, {"boolean", json.RawMessage(`true`)},
		{"zero", json.RawMessage(`0`)}, {"negative", json.RawMessage(`-1`)}, {"unknown_positive", json.RawMessage(`2`)}, {"fraction", json.RawMessage(`1.5`)},
	}
	for _, stage := range []string{"queued", "running", "recovery_required"} {
		for _, variant := range variants {
			t.Run(stage+"/"+variant.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "state.db")
				if err := os.WriteFile(path, seedBytes, 0600); err != nil {
					t.Fatal(err)
				}
				db, err := sql.Open("sqlite", path)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := db.Exec(`UPDATE prepare_jobs SET status=?,request_json=? WHERE job_id='guard-job'`, stage, searchPreflightRequest(t, image, variant.revision)); err != nil {
					t.Fatal(err)
				}
				catalog := completeCatalogForMigrationTest(t, db)
				columns := map[string][]string{}
				before := finalizationSnapshotData(t, db, columns)
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
				for reopen := 0; reopen < 2; reopen++ {
					audit := &finalizationPreflightAuditDriver{}
					name := fmt.Sprintf("search-preflight-%d", searchPreflightDriverSequence.Add(1))
					sql.Register(name, audit)
					opened, err := sql.Open(name, path)
					if err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = opened.Close() })
					inventoryCalls := 0
					_, openErr := Initialize(ctx, opened, func(context.Context) error { inventoryCalls++; return nil })
					if !errors.Is(openErr, storesqlite.ErrManagedPreflightUnavailable) {
						t.Errorf("unsupported search revision accepted on reopen %d: %v", reopen, openErr)
					}
					if inventoryCalls != 0 || len(audit.writes) != 0 {
						t.Errorf("refusal came after effects: inventory=%d writes=%d", inventoryCalls, len(audit.writes))
					}
					if !reflect.DeepEqual(catalog, completeCatalogForMigrationTest(t, opened)) || !reflect.DeepEqual(before, finalizationSnapshotData(t, opened, columns)) {
						t.Error("refused startup changed schema, data or owners")
					}
					if err := opened.Close(); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
	for _, control := range []string{"current_revision", "terminal_old_lb", "unfinished_psql"} {
		t.Run(control, func(t *testing.T) {
			controlSeed := seedBytes
			if control == "unfinished_psql" {
				controlSeed, _ = searchPreflightStoreSeed(t, false)
			}
			path := filepath.Join(t.TempDir(), "state.db")
			if err := os.WriteFile(path, controlSeed, 0600); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = db.Close() })
			switch control {
			case "current_revision":
				_, err = db.Exec(`UPDATE prepare_jobs SET request_json=? WHERE job_id='guard-job'`, searchPreflightRequest(t, image, json.RawMessage(`1`)))
			case "terminal_old_lb":
				// The current-owner seed has revision 1. Construct genuinely old
				// terminal history for this control, not a current-format surrogate.
				_, err = db.Exec(`UPDATE prepare_jobs SET status='failed',finished_at='2026-10-28T01:00:00Z',request_json=? WHERE job_id='guard-job'`, searchPreflightRequest(t, image, nil))
			case "unfinished_psql":
				// The independent psql history comes from its actual owner;
				// verify the intended setup before observing both physical reopens.
				var psql, lb, leases int
				err = db.QueryRow(`SELECT
(SELECT count(*) FROM prepare_jobs WHERE job_id='psql-history' AND prepare_kind='psql' AND status='queued'),
(SELECT count(*) FROM prepare_jobs WHERE prepare_kind='lb'),
(SELECT count(*) FROM prepare_artifact_leases)`).Scan(&psql, &lb, &leases)
				if err == nil && (psql != 1 || lb != 0 || leases != 0) {
					t.Fatal("independent unfinished psql control has wrong ownership", psql, lb, leases)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			catalog := completeCatalogForMigrationTest(t, db)
			columns := map[string][]string{}
			before := finalizationSnapshotData(t, db, columns)
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			for reopen := 0; reopen < 2; reopen++ {
				opened, err := sql.Open("sqlite", path)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = opened.Close() })
				if _, err := Initialize(ctx, opened, func(context.Context) error { return nil }); err != nil {
					t.Fatalf("eligible control rejected on reopen %d: %v", reopen, err)
				}
				if !reflect.DeepEqual(catalog, completeCatalogForMigrationTest(t, opened)) || !reflect.DeepEqual(before, finalizationSnapshotData(t, opened, columns)) {
					t.Error("control reopen changed schema or saved history")
				}
				if err := opened.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
