package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync"

	"modernc.org/sqlite"
)

var errSQLiteBoundary = errors.New("injected SQLite semantic boundary failure")

// sqliteBoundaryFault delegates to the project's pinned real SQLite driver.
// CP07-F/CP08-D/CP10-C select failures by semantic SQL boundary, never a call
// number. The wrapper does not manufacture query rows or successful writes.
type sqliteBoundaryFault struct {
	// next activates only after this exact cut fired. It models a separately
	// unavailable reconciliation read after an actual committed reply loss.
	// Unaffected operations still execute against the real SQLite driver.
	next     *sqliteBoundaryFault
	mu       sync.Mutex
	enabled  bool
	fired    bool
	stage    string
	kind     string
	match    func(string, []driver.NamedValue) bool
	afterSQL string
	// Retain only the actual SQLite error for fixture diagnostics; no SQL
	// parameters, captured output or credential-bearing values are recorded.
	lastUnderlyingFailure string
	// RC02 observes actual driver COMMIT attempts without changing their
	// result or cleaning up a failed transaction. Protected by mu.
	actualCommitCount int
	lastCommitError   error
	lastCommitCode    int
}

func (f *sqliteBoundaryFault) take(kind, query string, args []driver.NamedValue) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.enabled && f.fired && f.next != nil {
		return f.next.take(kind, query, args)
	}
	if !f.enabled || f.fired || f.kind != kind || f.afterSQL != "" && f.stage != "after-required-write" || f.match != nil && !f.match(strings.Join(strings.Fields(query), " "), args) {
		return false
	}
	f.fired = true
	return true
}

func (f *sqliteBoundaryFault) observe(query string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.afterSQL != "" && strings.Contains(strings.Join(strings.Fields(query), " "), f.afterSQL) {
		f.stage = "after-required-write"
	}
}

type sqliteBoundaryConnector struct {
	path  string
	fault *sqliteBoundaryFault
}

func (c sqliteBoundaryConnector) Driver() driver.Driver { return &sqlite.Driver{} }
func (c sqliteBoundaryConnector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := c.Driver().Open(c.path)
	if err != nil {
		return nil, err
	}
	return &sqliteBoundaryConn{Conn: conn, fault: c.fault}, nil
}

func openSQLiteBoundaryStore(path string, fault *sqliteBoundaryFault) *sql.DB {
	db := sql.OpenDB(sqliteBoundaryConnector{path: path, fault: fault})
	db.SetMaxOpenConns(1)
	return db
}

type sqliteBoundaryConn struct {
	driver.Conn
	fault *sqliteBoundaryFault
}

func (c *sqliteBoundaryConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *sqliteBoundaryConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if c.fault.take("begin", "", nil) {
		return nil, errSQLiteBoundary
	}
	tx, err := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &sqliteBoundaryTx{Tx: tx, fault: c.fault}, nil
}

func (c *sqliteBoundaryConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if c.fault.take("exec", query, args) {
		return nil, errSQLiteBoundary
	}
	result, err := c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
	if err == nil {
		c.fault.observe(query)
		// This separate cut proves rollback after a real successful write,
		// rather than treating a pre-write failure as the same observation.
		if c.fault.take("exec-after", query, args) {
			return nil, errSQLiteBoundary
		}
	} else {
		c.fault.mu.Lock()
		c.fault.lastUnderlyingFailure = err.Error()
		c.fault.mu.Unlock()
	}
	return result, err
}

func (c *sqliteBoundaryConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if c.fault.take("query", query, args) {
		return nil, errSQLiteBoundary
	}
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil {
		return nil, err
	}
	return &sqliteBoundaryRows{Rows: rows, fault: c.fault, query: query, args: args}, nil
}

type sqliteBoundaryRows struct {
	driver.Rows
	fault *sqliteBoundaryFault
	query string
	args  []driver.NamedValue
}

func (r *sqliteBoundaryRows) Next(values []driver.Value) error {
	if r.fault.take("rows", r.query, r.args) {
		return errSQLiteBoundary
	}
	return r.Rows.Next(values)
}

type sqliteBoundaryTx struct {
	driver.Tx
	fault *sqliteBoundaryFault
}

func (t *sqliteBoundaryTx) Commit() error {
	if t.fault.take("commit-before", "", nil) {
		// Model a rejected, rolled-back commit, not an unknown outcome.
		// The separate after-commit variant establishes the ambiguous case
		// by actually committing SQLite and then losing its response.
		return errors.Join(errSQLiteBoundary, t.Tx.Rollback())
	}
	err := t.Tx.Commit()
	t.fault.mu.Lock()
	t.fault.actualCommitCount++
	t.fault.lastCommitError = err
	t.fault.lastCommitCode = 0
	var coded interface{ Code() int }
	if errors.As(err, &coded) {
		t.fault.lastCommitCode = coded.Code()
	}
	t.fault.mu.Unlock()
	if err != nil {
		return err
	}
	if t.fault.take("commit-after", "", nil) {
		return errSQLiteBoundary
	}
	return nil
}

var (
	_ driver.Connector      = sqliteBoundaryConnector{}
	_ driver.ConnBeginTx    = (*sqliteBoundaryConn)(nil)
	_ driver.ExecerContext  = (*sqliteBoundaryConn)(nil)
	_ driver.QueryerContext = (*sqliteBoundaryConn)(nil)
)
