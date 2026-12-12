package main

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/store/sqlite"
)

// S01/M01: reach the state-store factory after genuine managed initialization,
// and refuse without advertising an endpoint or retaining the owned DB handle.
func TestS01InitializedStoreFactoryRefusal(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "state.db")
	state := filepath.Join(root, "engine.json")
	t.Setenv("SQLRS_STATE_STORE", root)
	t.Setenv("SQLRS_STATE_DB", dbPath)
	previous := newStoreFn
	t.Cleanup(func() { newStoreFn = previous })
	var owned *sql.DB
	calls := 0
	newStoreFn = func(db *sql.DB) (*sqlite.Store, error) {
		calls++
		owned = db
		var formats int
		if e := db.QueryRow("SELECT count(*) FROM managed_store_format WHERE slot=1").Scan(&formats); e != nil || formats != 1 {
			t.Fatal("factory preceded real initialization", formats, e)
		}
		return nil, errors.New("S01 state factory refused")
	}
	code, e := run([]string{"--listen=127.0.0.1:0", "--write-engine-json=" + state})
	if code != 1 || e == nil || e.Error() != "open state db: S01 state factory refused" || calls != 1 {
		t.Fatal("startup refusal lost", code, e, calls)
	}
	if _, e := os.Lstat(state); !os.IsNotExist(e) {
		t.Fatal("failed startup advertised endpoint", e)
	}
	if owned == nil || owned.PingContext(t.Context()) == nil {
		t.Fatal("startup retained its DB handle")
	}
}
