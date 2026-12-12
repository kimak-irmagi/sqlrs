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

// TestLiquibaseSearchPathStartupBindingCorruption covers the structural F8/F9
// subset in liquibase-search-path-tests.md. Every mutation starts from the same
// literal revision-1 inheritance request; no product parser builds the oracle.
// Missing sources, root containment and effective-digest agreement require
// separate bundle-backed controls and are not claimed by this matrix.
func TestLiquibaseSearchPathStartupBindingCorruption(t *testing.T) {
	seed, image := searchPreflightSeed(t)
	variants := []struct {
		name   string
		mutate func(map[string]any, map[string]any)
	}{
		{"missing_binding", func(snapshot, _ map[string]any) { delete(snapshot, "search_binding") }},
		{"null_binding", func(snapshot, _ map[string]any) { snapshot["search_binding"] = nil }},
		{"missing_mode", func(_, binding map[string]any) { delete(binding, "mode") }},
		{"unknown_mode", func(_, binding map[string]any) { binding["mode"] = "discover_current_directory" }},
		{"roots_mode_without_roots", func(_, binding map[string]any) { binding["mode"] = "explicit_roots" }},
		{"missing_resources", func(_, binding map[string]any) { delete(binding, "resources") }},
		{"empty_resources", func(_, binding map[string]any) { binding["resources"] = []any{} }},
		{"resource_path_traversal", func(_, binding map[string]any) {
			binding["resources"].([]any)[0].(map[string]any)["path"] = "../outside.xml"
		}},
		{"resource_name_disagrees_with_argv", func(_, binding map[string]any) {
			binding["resources"].([]any)[0].(map[string]any)["resource_name"] = "other.xml"
		}},
		{"projected_argv_disagrees_with_selection", func(snapshot, _ map[string]any) {
			snapshot["normalized_args"] = []string{"update", "--changelog-file", "other.xml"}
		}},
	}
	for _, status := range []string{"queued", "running", "recovery_required"} {
		for _, variant := range variants {
			t.Run(status+"/"+variant.name, func(t *testing.T) {
				var request map[string]any
				if err := json.Unmarshal([]byte(searchPreflightRequest(t, image, json.RawMessage(`1`))), &request); err != nil {
					t.Fatal(err)
				}
				snapshot := request["_sqlrs_container_admission"].(map[string]any)
				binding := snapshot["search_binding"].(map[string]any)
				variant.mutate(snapshot, binding)
				encoded, err := json.Marshal(request)
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(t.TempDir(), "state.db")
				if err := os.WriteFile(path, seed, 0600); err != nil {
					t.Fatal(err)
				}
				db, err := sql.Open("sqlite", path)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = db.Close() })
				if _, err := db.Exec(`UPDATE prepare_jobs SET status=?,request_json=? WHERE job_id='guard-job'`, status, string(encoded)); err != nil {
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
					name := fmt.Sprintf("search-binding-corruption-%d", searchPreflightDriverSequence.Add(1))
					sql.Register(name, audit)
					opened, err := sql.Open(name, path)
					if err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = opened.Close() })
					inventory := 0
					_, openErr := Initialize(context.Background(), opened, func(context.Context) error { inventory++; return nil })
					if !errors.Is(openErr, storesqlite.ErrManagedPreflightUnavailable) {
						t.Errorf("damaged binding accepted on reopen %d: %v", reopen, openErr)
					}
					if inventory != 0 || len(audit.writes) != 0 {
						t.Errorf("refusal followed effects on reopen %d: inventory=%d writes=%d", reopen, inventory, len(audit.writes))
					}
					if !reflect.DeepEqual(catalog, completeCatalogForMigrationTest(t, opened)) || !reflect.DeepEqual(before, finalizationSnapshotData(t, opened, columns)) {
						t.Error("damaged binding startup changed schema, rows or ownership")
					}
					if err := opened.Close(); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}
