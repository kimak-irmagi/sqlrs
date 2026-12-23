package store_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// A03's unreadable-owner case also distinguishes no journal from damage to an
// installed journal. These are negative catalog controls, never fabricated SQL
// success or positive cleanup authority. Every DROP uses actual SQLite guards
// with an empty valid catalog, without disabling foreign keys or constraints.
// Requirements: issue171 delivery plan section 4A, unreadable ownership fails closed.
func TestIssue171A03ProtectionNamespace(t *testing.T) {
	for _, variant := range []string{"standalone", "standalone-queue", "valid-empty", "missing-clones", "missing-format", "missing-clones-and-format", "empty-format", "closed-reader", "empty-id"} {
		t.Run(variant, func(t *testing.T) {
			db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "catalog.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = db.Close() })
			if variant != "standalone" && variant != "standalone-queue" {
				if _, err := managedstore.Initialize(t.Context(), db, func(context.Context) error { return nil }); err != nil {
					t.Fatal(err)
				}
			}
			switch variant {
			case "standalone-queue":
				if _, err := queue.New(db); err != nil {
					t.Fatal(err)
				}
			case "missing-clones":
				if _, err := db.Exec("DROP TABLE prepare_clones"); err != nil {
					t.Fatal(err)
				}
			case "missing-format":
				if _, err := db.Exec("DROP TABLE prepare_attempt_store_format"); err != nil {
					t.Fatal(err)
				}
			case "missing-clones-and-format":
				for _, table := range []string{"prepare_clones", "prepare_attempt_store_format"} {
					if _, err := db.Exec("DROP TABLE " + table); err != nil {
						t.Fatal(err)
					}
				}
			case "empty-format":
				if _, err := db.Exec("DELETE FROM prepare_attempt_store_format"); err != nil {
					t.Fatal(err)
				}
			case "closed-reader":
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			id := strings.Repeat("a", 64)
			if variant == "empty-id" {
				id = ""
			}
			var version int
			if variant != "closed-reader" {
				if err := db.QueryRow("PRAGMA schema_version").Scan(&version); err != nil {
					t.Fatal(err)
				}
			}
			held, err := store.ReadPrepareStateProtection(t.Context(), db, id)
			wantError := variant != "standalone" && variant != "standalone-queue" && variant != "valid-empty"
			if held || (err != nil) != wantError {
				t.Fatal("installed journal damage became absence of ownership", variant, held, err)
			}
			if variant != "closed-reader" {
				var after int
				if err := db.QueryRow("PRAGMA schema_version").Scan(&after); err != nil || after != version {
					t.Fatal("protection reader changed catalog", err)
				}
			}
		})
	}
}
