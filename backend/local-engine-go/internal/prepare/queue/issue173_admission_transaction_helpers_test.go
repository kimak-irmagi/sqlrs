package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	storesqlite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// searchAdmissionCurrentStore uses the actual coordinated schema and identity
// owner. E14 is a SQL atomicity test, not source publication or native execution.
func searchAdmissionCurrentStore(t *testing.T) (*sql.DB, managedidentity.BaseSelection) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "admission-source.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	format, err := managedstore.Initialize(t.Context(), db, func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	store, err := storesqlite.New(db)
	if err != nil {
		t.Fatal(err)
	}
	service, err := managedidentity.NewService(store)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := managedidentity.NewOwner(service, format.DomainRef, strings.Repeat("b", 64))
	if err != nil {
		t.Fatal(err)
	}
	selected, err := owner.ResolveBase(t.Context(), "sha256:"+strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	return db, selected
}

// Clone with SQLite's real backup operation; only the owned copy uses faults.
func copySQLiteFixtureWithFault(t *testing.T, source *sql.DB, fault *sqliteBoundaryFault) (*queue.SQLiteStore, *sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fault-control.db")
	if _, err := source.Exec(`VACUUM INTO '` + strings.ReplaceAll(filepath.ToSlash(path), `'`, `''`) + `'`); err != nil {
		t.Fatal(err)
	}
	db := openSQLiteBoundaryStore(path, fault)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`PRAGMA foreign_keys=ON`); err != nil {
		t.Fatal(err)
	}
	q, err := queue.New(db)
	if err != nil {
		t.Fatal(err)
	}
	return q, db, path
}

// durableSQLBoundary identifies a transaction stage, not its incidental call
// order. match may distinguish proof/lease identities within one SQL statement.
type durableSQLBoundary struct {
	name, kind, sql string
	// afterSQL distinguishes a write-transaction commit from an earlier
	// read-only preflight commit using an actual successful SQL boundary.
	afterSQL string
	match    func([]driver.NamedValue) bool
	next     *durableSQLBoundary
	// reconcilesCommitReply is specific to APIs that independently read back
	// a committed transaction and can therefore return success after reply loss.
	reconcilesCommitReply bool
}

// checkDurableSQLBoundary observes the complete real catalog/rows, then opens
// two independent connections after the failure. converge must reconcile a
// possibly committed operation, not blindly repeat an external action. verify
// supplies the operation-specific oracle (CP08/CP09/CP10 in the approved plan).
func checkDurableSQLBoundary(t *testing.T, source *sql.DB, point durableSQLBoundary,
	operation, converge func(*queue.SQLiteStore) error, verify func(*queue.SQLiteStore, *sql.DB)) {
	t.Helper()
	fault := &sqliteBoundaryFault{kind: point.kind, afterSQL: point.afterSQL, match: func(query string, args []driver.NamedValue) bool {
		return strings.Contains(query, point.sql) && (point.match == nil || point.match(args))
	}}
	if point.next != nil {
		fault.next = &sqliteBoundaryFault{enabled: true, kind: point.next.kind, match: func(query string, args []driver.NamedValue) bool {
			return strings.Contains(query, point.next.sql) && (point.next.match == nil || point.next.match(args))
		}}
	}
	q, db, path := copySQLiteFixtureWithFault(t, source, fault)
	before := schemaAndRowsSnapshot(t, db)
	fault.enabled = point.name != "control"
	err := operation(q)
	fault.enabled = false
	if point.name == "control" {
		if err != nil || fault.fired {
			t.Fatalf("valid transaction rejected: %v; underlying SQLite error: %s", err, fault.lastUnderlyingFailure)
		}
	} else if !fault.fired || err == nil && !(point.kind == "commit-after" && point.reconcilesCommitReply) {
		t.Fatalf("boundary not reached/rejected: fired=%t err=%v", fault.fired, err)
	}
	if point.next != nil && !fault.next.fired {
		t.Fatal("independent readback failure was not reached")
	}
	if point.name != "control" && point.kind != "commit-after" && schemaAndRowsSnapshot(t, db) != before {
		t.Fatal("precommit failure left partially committed journal facts")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	var committed string
	for reopen := 0; reopen < 2; reopen++ {
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		db.SetMaxOpenConns(1)
		if _, err := db.Exec(`PRAGMA foreign_keys=ON`); err != nil {
			t.Fatal(err)
		}
		q, err = queue.New(db)
		if err != nil {
			t.Fatal(err)
		}
		if err := converge(q); err != nil {
			t.Fatalf("reopen=%d reconciliation failed: %v", reopen, err)
		}
		verify(q, db)
		var fk, violations int
		if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&fk); err != nil || fk != 1 {
			t.Fatalf("foreign keys disabled: %v", err)
		}
		if err := db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&violations); err != nil || violations != 0 {
			t.Fatalf("foreign key violations=%d err=%v", violations, err)
		}
		after := schemaAndRowsSnapshot(t, db)
		if reopen != 0 && after != committed {
			t.Fatal("second reconciliation duplicated or changed saved facts")
		}
		committed = after
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func readFixtureRows(t *testing.T, db *sql.DB, table string, columns []string) ([]string, string) {
	t.Helper()
	quote := func(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }
	selection := "*"
	if len(columns) != 0 {
		names := make([]string, len(columns))
		for i, column := range columns {
			names[i] = quote(column)
		}
		selection = strings.Join(names, ",")
	}
	rows, err := db.Query(`SELECT ` + selection + ` FROM ` + quote(table) + ` ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err = rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var contents [][]any
	for rows.Next() {
		values, destinations := make([]any, len(columns)), make([]any, len(columns))
		for i := range values {
			destinations[i] = &values[i]
		}
		if err := rows.Scan(destinations...); err != nil {
			t.Fatal(err)
		}
		contents = append(contents, values)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(contents)
	if err != nil {
		t.Fatal(err)
	}
	return columns, string(encoded)
}

// schemaAndRowsSnapshot observes the real catalog and all current table rows.
// It intentionally closes the catalog cursor before opening another query:
// migration tests use a single pinned SQLite connection.
func schemaAndRowsSnapshot(t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.Query(`SELECT name,coalesce(sql,'') FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name, definition string
		if err := rows.Scan(&name, &definition); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	rows, err = db.Query(`SELECT type,name,tbl_name,coalesce(sql,'') FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY type,name`)
	if err != nil {
		t.Fatal(err)
	}
	var catalog [][4]string
	for rows.Next() {
		var item [4]string
		if err := rows.Scan(&item[0], &item[1], &item[2], &item[3]); err != nil {
			t.Fatal(err)
		}
		catalog = append(catalog, item)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	contents := make(map[string]string, len(tables))
	columns := make(map[string][]string, len(tables))
	for _, table := range tables {
		columns[table], contents[table] = readFixtureRows(t, db, table, nil)
	}
	encoded, err := json.Marshal(struct {
		Catalog [][4]string
		Rows    map[string]string
		Columns map[string][]string
	}{catalog, contents, columns})
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}
