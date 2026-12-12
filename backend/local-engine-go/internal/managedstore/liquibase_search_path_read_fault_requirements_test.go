package managedstore

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	storesqlite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// searchPreflightReadDriver targets the saved-request query rather than an
// arbitrary SQL ordinal. All writes still pass the existing DDL/DML observer.
type searchPreflightReadDriver struct {
	audit              finalizationPreflightAuditDriver
	mode               string
	injected, disabled bool
}

func (d *searchPreflightReadDriver) Open(name string) (driver.Conn, error) {
	conn, err := d.audit.Open(name)
	if err != nil {
		return nil, err
	}
	return &searchPreflightReadConn{Conn: conn, owner: d}, nil
}

type searchPreflightReadConn struct {
	driver.Conn
	owner *searchPreflightReadDriver
}

func (c *searchPreflightReadConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	return c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
}
func (c *searchPreflightReadConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}
func (c *searchPreflightReadConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	return c.Conn.(driver.ConnPrepareContext).PrepareContext(ctx, query)
}
func (c *searchPreflightReadConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	lower := strings.ToLower(query)
	selected := !c.owner.disabled && strings.Contains(lower, "prepare_jobs") &&
		(strings.Contains(lower, "request_json") || strings.Contains(lower, "select *") || strings.Contains(lower, "select j.*"))
	if selected && c.owner.mode == "query" {
		c.owner.injected = true
		return nil, errors.New("saved search request read unavailable")
	}
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil || !selected {
		return rows, err
	}
	return &searchPreflightReadRows{Rows: rows, owner: c.owner}, nil
}

type searchPreflightReadRows struct {
	driver.Rows
	owner     *searchPreflightReadDriver
	delivered bool
}

func (r *searchPreflightReadRows) Next(values []driver.Value) error {
	if r.delivered && !r.owner.disabled {
		r.owner.injected = true
		return errors.New("saved search request stream interrupted")
	}
	err := r.Rows.Next(values)
	if err == nil {
		r.delivered = true
	}
	return err
}

// TestLiquibaseSearchPathStartupReadFailures checks SP16/F10 both at query
// admission and after a valid row was delivered. Neither is an empty queue;
// refusal must precede writes and preserve the accepted job/source ownership.
func TestLiquibaseSearchPathStartupReadFailures(t *testing.T) {
	ctx := context.Background()
	seed, image := searchPreflightSeed(t)
	for _, mode := range []string{"query", "rows_after_valid_request"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "state.db")
			if err := os.WriteFile(path, seed, 0600); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`UPDATE prepare_jobs SET request_json=? WHERE job_id='guard-job'`, searchPreflightRequest(t, image, json.RawMessage(`1`))); err != nil {
				t.Fatal(err)
			}
			catalog := completeCatalogForMigrationTest(t, db)
			columns := map[string][]string{}
			before := finalizationSnapshotData(t, db, columns)
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			fault := &searchPreflightReadDriver{mode: mode}
			name := fmt.Sprintf("search-preflight-read-%d", searchPreflightDriverSequence.Add(1))
			sql.Register(name, fault)
			opened, err := sql.Open(name, path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = opened.Close() })
			inventory := 0
			_, openErr := Initialize(ctx, opened, func(context.Context) error { inventory++; return nil })
			if !fault.injected || !errors.Is(openErr, storesqlite.ErrManagedPreflightUnavailable) || len(fault.audit.writes) != 0 || inventory != 0 {
				t.Errorf("read refusal was not pre-effect: injected=%t err=%v writes=%d inventory=%d", fault.injected, openErr, len(fault.audit.writes), inventory)
			}
			fault.disabled = true
			if !reflect.DeepEqual(catalog, completeCatalogForMigrationTest(t, opened)) || !reflect.DeepEqual(before, finalizationSnapshotData(t, opened, columns)) {
				t.Error("unavailable request read changed saved history/owners")
			}
			// Disabling exactly this read fault must allow the same intact
			// current-format store to reopen; no repair/mutation is performed.
			if _, err := Initialize(ctx, opened, func(context.Context) error { return nil }); err != nil {
				t.Fatal("same store failed after read access restored", err)
			}
			if !reflect.DeepEqual(before, finalizationSnapshotData(t, opened, columns)) {
				t.Error("restored read access rewrote saved work")
			}
		})
	}
}
