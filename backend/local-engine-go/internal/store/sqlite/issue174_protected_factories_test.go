package sqlite

import (
	"database/sql"
	"database/sql/driver"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/sqliteconn"
)

// BP19 qualifies the actual standalone and private catalog factories. New(db)
// still accepts and leaves ownership with an ordinary caller-supplied pool.
func TestIssue174ProtectedStoreFactories(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "state.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	conn, err := store.db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	lease, err := sqliteconn.ObserveFault(conn)
	if err != nil {
		t.Fatal("standalone store bypassed panic boundary", err)
	}
	lease.Release()
	_ = conn.Close()
	if store.db.Stats().MaxOpenConnections != 1 {
		t.Fatal("standalone pool lost configured ownership")
	}
	catalog, err := openRuntimeV2Catalog()
	if err != nil {
		t.Fatal(err)
	}
	defer catalog.Close()
	shared, err := sqliteconn.Open(filepath.Join(t.TempDir(), "shared.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer shared.Close()
	for name, db := range map[string]*sql.DB{"shared": shared, "standalone": store.db, "private-catalog": catalog} {
		for generation := 0; generation < 2; generation++ {
			borrower, e := db.Conn(t.Context())
			if e != nil {
				t.Fatal(name, e)
			}
			lease, e := sqliteconn.ObserveFault(borrower)
			if e != nil {
				t.Fatal(name, e)
			}
			lease.Release()
			for setting, want := range map[string]int{"foreign_keys": 1, "busy_timeout": 0, "read_uncommitted": 0} {
				var got int
				if e = borrower.QueryRowContext(t.Context(), "PRAGMA "+setting).Scan(&got); e != nil || got != want {
					t.Fatal(name, generation, setting, got, e)
				}
			}
			if generation == 0 {
				_ = borrower.Raw(func(any) error { return driver.ErrBadConn })
			} else {
				_ = borrower.Close()
			}
		}
	}
	conn, err = catalog.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	lease, err = sqliteconn.ObserveFault(conn)
	if err != nil {
		t.Fatal("private catalog bypassed panic boundary", err)
	}
	lease.Release()
	_ = conn.Close()
	manifest, err := expectedRuntimeV2Manifest(t.Context())
	if err != nil || len(manifest) == 0 {
		t.Fatal("catalog contents changed", err)
	}
	caller, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "caller.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer caller.Close()
	if _, err = New(caller); err != nil {
		t.Fatal("ordinary caller-owned pool refused", err)
	}
	if err = caller.PingContext(t.Context()); err != nil {
		t.Fatal("constructor closed caller pool", err)
	}
}
