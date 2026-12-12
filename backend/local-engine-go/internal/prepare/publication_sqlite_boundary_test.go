package prepare

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync"

	"modernc.org/sqlite"
)

var errPublicationBoundary = errors.New("injected SQLite semantic boundary failure")

// publicationBoundaryFault delegates to the project's pinned real SQLite driver.
// CP13-F selects failures by semantic SQL boundary, never a call
// number. The wrapper does not manufacture query rows or successful writes.
type publicationBoundaryFault struct {
	mu       sync.Mutex
	enabled  bool
	fired    bool
	stage    string
	kind     string
	match    func(string, []driver.NamedValue) bool
	afterSQL string
	// next models a second independent outage only after the first cut fired,
	// e.g. a lost committed reply followed by unavailable reconciliation.
	next *publicationBoundaryFault
	// afterWrite independently observes visibility after the real SQLite write
	// but before Commit; it never replaces a write or manufactures a result.
	afterWrite func(string)
	// afterCommit observes a real committed transaction before its reply is
	// delivered. CS04 uses a separate connection to expose conflicting durable
	// readback; it never fabricates successful rows in the wrapped driver.
	afterCommit func()
	// Retain only the actual SQLite error for fixture diagnostics; no SQL
	// parameters, captured output or credential-bearing values are recorded.
	lastUnderlyingFailure string
}

func (f *publicationBoundaryFault) take(kind, query string, args []driver.NamedValue) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.enabled {
		return false
	}
	if f.fired {
		if f.next != nil {
			return f.next.take(kind, query, args)
		}
		return false
	}
	if f.kind != kind || f.afterSQL != "" && f.stage != "after-required-write" || f.match != nil && !f.match(strings.Join(strings.Fields(query), " "), args) {
		return false
	}
	f.fired = true
	return true
}

func (f *publicationBoundaryFault) observe(query string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.afterSQL != "" && strings.Contains(strings.Join(strings.Fields(query), " "), f.afterSQL) {
		f.stage = "after-required-write"
	}
}

type publicationBoundaryConnector struct {
	path  string
	fault *publicationBoundaryFault
}

func (c publicationBoundaryConnector) Driver() driver.Driver { return &sqlite.Driver{} }
func (c publicationBoundaryConnector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := c.Driver().Open(c.path)
	if err != nil {
		return nil, err
	}
	return &publicationBoundaryConn{Conn: conn, fault: c.fault}, nil
}

func openPublicationBoundaryStore(path string, fault *publicationBoundaryFault) *sql.DB {
	db := sql.OpenDB(publicationBoundaryConnector{path: path, fault: fault})
	db.SetMaxOpenConns(1)
	return db
}

type publicationBoundaryConn struct {
	driver.Conn
	fault *publicationBoundaryFault
}

func (c *publicationBoundaryConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *publicationBoundaryConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if c.fault.take("begin", "", nil) {
		return nil, errPublicationBoundary
	}
	tx, err := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &publicationBoundaryTx{Tx: tx, fault: c.fault}, nil
}

func (c *publicationBoundaryConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if c.fault.take("exec", query, args) {
		return nil, errPublicationBoundary
	}
	result, err := c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
	if err == nil {
		c.fault.observe(query)
		if c.fault.afterWrite != nil {
			c.fault.afterWrite(strings.Join(strings.Fields(query), " "))
		}
		// This separate cut proves rollback after a real successful write,
		// rather than treating a pre-write failure as the same observation.
		if c.fault.take("exec-after", query, args) {
			return nil, errPublicationBoundary
		}
	} else {
		c.fault.mu.Lock()
		c.fault.lastUnderlyingFailure = err.Error()
		c.fault.mu.Unlock()
	}
	return result, err
}

func (c *publicationBoundaryConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if c.fault.take("query", query, args) {
		return nil, errPublicationBoundary
	}
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil {
		return nil, err
	}
	return &publicationBoundaryRows{Rows: rows, fault: c.fault, query: query, args: args}, nil
}

type publicationBoundaryRows struct {
	driver.Rows
	fault *publicationBoundaryFault
	query string
	args  []driver.NamedValue
}

func (r *publicationBoundaryRows) Next(values []driver.Value) error {
	if r.fault.take("rows", r.query, r.args) {
		return errPublicationBoundary
	}
	return r.Rows.Next(values)
}

type publicationBoundaryTx struct {
	driver.Tx
	fault *publicationBoundaryFault
}

func (t *publicationBoundaryTx) Commit() error {
	if t.fault.take("commit-before", "", nil) {
		// Model a rejected, rolled-back commit, not an unknown outcome.
		// The separate after-commit variant establishes the ambiguous case
		// by actually committing SQLite and then losing its response.
		return errors.Join(errPublicationBoundary, t.Tx.Rollback())
	}
	if err := t.Tx.Commit(); err != nil {
		return err
	}
	if t.fault.afterCommit != nil {
		t.fault.afterCommit()
	}
	if t.fault.take("commit-after", "", nil) {
		return errPublicationBoundary
	}
	return nil
}

var (
	_ driver.Connector      = publicationBoundaryConnector{}
	_ driver.ConnBeginTx    = (*publicationBoundaryConn)(nil)
	_ driver.ExecerContext  = (*publicationBoundaryConn)(nil)
	_ driver.QueryerContext = (*publicationBoundaryConn)(nil)
)
