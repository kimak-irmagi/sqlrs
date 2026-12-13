package queue

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/sqliteconn"
	"modernc.org/sqlite"
)

// BP12/BP13/BP15 use the real schema/readers and owning finalization helper.
// No synthetic domain error transport replaces the actual redaction functions.
type bpQueueSource struct {
	path                                             string
	queryPanic, rollbackPanic, closePanic, stmtPanic bool
	primary, secondary                               any
	cancel                                           context.CancelFunc
	opens, closes, rollbacks, commits                int
}

func (s *bpQueueSource) Driver() driver.Driver { return &sqlite.Driver{} }
func (s *bpQueueSource) Connect(ctx context.Context) (driver.Conn, error) {
	n, e := (&sqlite.Driver{}).Open(s.path)
	if e != nil {
		return nil, e
	}
	if _, e = n.(driver.ExecerContext).ExecContext(ctx, "PRAGMA foreign_keys=ON; PRAGMA busy_timeout=0; PRAGMA read_uncommitted=0", nil); e != nil {
		_ = n.Close()
		return nil, e
	}
	s.opens++
	return &bpQueueConn{Conn: n, s: s}, nil
}

type bpQueueConn struct {
	driver.Conn
	s *bpQueueSource
}

func (c *bpQueueConn) Close() error {
	c.s.closes++
	e := c.Conn.Close()
	if c.s.closePanic {
		panic(c.s.secondary)
	}
	return e
}
func (c *bpQueueConn) BeginTx(ctx context.Context, o driver.TxOptions) (driver.Tx, error) {
	v, e := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, o)
	if e != nil {
		return nil, e
	}
	return &bpQueueTx{Tx: v, s: c.s}, nil
}
func (c *bpQueueConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	v, e := c.Conn.(driver.ConnPrepareContext).PrepareContext(ctx, q)
	if e != nil {
		return nil, e
	}
	return &bpQueueStmt{Stmt: v, s: c.s}, nil
}
func (c *bpQueueConn) ExecContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Result, error) {
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, q, a)
}
func (c *bpQueueConn) QueryContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Rows, error) {
	if c.s.queryPanic && strings.HasPrefix(q, "SELECT f.job_id,") {
		if c.s.cancel != nil {
			defer c.s.cancel()
		}
		panic(c.s.primary)
	}
	return c.Conn.(driver.QueryerContext).QueryContext(ctx, q, a)
}
func (c *bpQueueConn) Ping(ctx context.Context) error { return c.Conn.(driver.Pinger).Ping(ctx) }

type bpQueueTx struct {
	driver.Tx
	s *bpQueueSource
}

func (tx *bpQueueTx) Commit() error { tx.s.commits++; return tx.Tx.Commit() }
func (tx *bpQueueTx) Rollback() error {
	tx.s.rollbacks++
	e := tx.Tx.Rollback()
	if tx.s.rollbackPanic {
		panic(tx.s.secondary)
	}
	return e
}

type bpQueueStmt struct {
	driver.Stmt
	s *bpQueueSource
}

func (s *bpQueueStmt) Close() error {
	e := s.Stmt.Close()
	if s.s.stmtPanic {
		panic(s.s.secondary)
	}
	return e
}

func bpQueueDB(t *testing.T) (*SQLiteStore, *sql.DB, *bpQueueSource) {
	t.Helper()
	source := &bpQueueSource{path: filepath.Join(t.TempDir(), "queue.sqlite"), primary: &struct{ n string }{"primary"}, secondary: &struct{ n string }{"secondary"}}
	connector, e := sqliteconn.ProtectConnector(source)
	if e != nil {
		t.Fatal(e)
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		source.queryPanic = false
		source.rollbackPanic = false
		source.closePanic = false
		source.stmtPanic = false
		_ = db.Close()
	})
	q, e := New(db)
	if e != nil {
		t.Fatal(e)
	}
	return q, db, source
}

func TestIssue174FinalizationDomainPanic(t *testing.T) {
	for _, reader := range []string{"finalization", "failure-owners", "suppressed"} {
		for _, cancel := range []bool{false, true} {
			t.Run(reader+map[bool]string{false: "", true: "/cancel"}[cancel], func(t *testing.T) {
				q, db, s := bpQueueDB(t)
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				if cancel {
					s.cancel = stop
				}
				s.queryPanic = true
				var got any
				func() {
					defer func() { got = recover() }()
					_, _ = withFinalization(ctx, q, func(f *finalizationConnection) (int, error) {
						var err error
						if reader == "failure-owners" {
							_, err = loadLiquibaseFailureOwnersTx(ctx, f.tx, FinalizationSnapshot{JobID: "missing"})
						} else {
							_, _, err = loadFinalization(ctx, f.tx, "missing")
						}
						if !errors.Is(err, ErrLiquibaseFinalization) && !errors.Is(err, context.Canceled) {
							t.Fatal("reader did not retain safe domain contract", err)
						}
						if reader == "suppressed" {
							return 1, f.commit(func(context.Context, *sql.Tx) (bool, error) {
								t.Fatal("suppressed interruption authorized settlement")
								return false, nil
							})
						}
						return 0, err
					})
				}()
				if got != s.primary || s.closes != 1 || s.rollbacks != 1 || s.commits != 0 || db.Stats().InUse != 0 {
					t.Fatal("lost primary or cleanup authority", got == s.primary, s.closes, s.rollbacks, s.commits, db.Stats())
				}
				s.queryPanic = false
				if err := db.PingContext(t.Context()); err != nil || s.opens != 2 {
					t.Fatal("retired owner reused", err, s.opens)
				}
			})
		}
	}
}

func TestIssue174FinalizationSecondaryPanic(t *testing.T) {
	for _, primary := range []string{"application", "ordinary", "driver"} {
		t.Run(primary, func(t *testing.T) {
			q, db, s := bpQueueDB(t)
			s.rollbackPanic = true
			s.closePanic = true
			ordinary := errors.New("work failure")
			var got any
			var result error
			func() {
				defer func() { got = recover() }()
				_, result = withFinalization(t.Context(), q, func(f *finalizationConnection) (int, error) {
					if primary == "application" {
						panic(s.primary)
					}
					if primary == "driver" {
						s.queryPanic = true
						_, _, e := loadFinalization(t.Context(), f.tx, "missing")
						return 0, e
					}
					return 0, ordinary
				})
			}()
			if primary == "ordinary" {
				if got != nil || !errors.Is(result, ordinary) {
					t.Fatal("cleanup replaced ordinary failure", result)
				}
			} else if got != s.primary {
				t.Fatal("cleanup replaced primary panic")
			}
			if s.closes != 1 || s.rollbacks != 1 || db.Stats().InUse != 0 {
				t.Fatal("cleanup stages skipped or repeated", s.closes, s.rollbacks, db.Stats())
			}
		})
	}
}

func TestIssue174FinalizationCommittedCleanupPanic(t *testing.T) {
	q, db, s := bpQueueDB(t)
	if _, e := db.Exec("CREATE TABLE bp_committed(value INTEGER)"); e != nil {
		t.Fatal(e)
	}
	value, err := withFinalization(t.Context(), q, func(f *finalizationConnection) (int, error) {
		stmt, e := f.tx.Prepare("INSERT INTO bp_committed VALUES(1)")
		if e != nil {
			return 0, e
		}
		if _, e = stmt.Exec(); e != nil {
			return 0, e
		}
		s.stmtPanic = true
		e = f.commit(func(context.Context, *sql.Tx) (bool, error) {
			t.Fatal("successful commit triggered settlement")
			return false, nil
		})
		return 42, e
	})
	if err != nil || value != 42 || s.commits != 1 || s.closes != 1 {
		t.Fatal("cleanup converted established success into failure", value, err, s.commits, s.closes)
	}
	s.stmtPanic = false
	var count int
	if e := db.QueryRow("SELECT count(*) FROM bp_committed").Scan(&count); e != nil || count != 1 {
		t.Fatal("commit replayed or lost", count, e)
	}
}

func TestIssue174FinalizationOrdinaryDeferredClosePanic(t *testing.T) {
	q, db, s := bpQueueDB(t)
	ordinary := errors.New("ordinary work failure")
	_, err := withFinalization(t.Context(), q, func(f *finalizationConnection) (int, error) {
		stmt, e := f.tx.Prepare("SELECT 1")
		if e != nil {
			return 0, e
		}
		defer stmt.Close()
		s.stmtPanic = true
		return 0, ordinary
	})
	if !errors.Is(err, ordinary) || s.closes != 1 || s.commits != 0 || db.Stats().InUse != 0 {
		t.Fatal("deferred cleanup lost earlier work failure", err, s.closes, s.commits)
	}
}

func TestIssue174FinalizationCommittedPhysicalClosePanic(t *testing.T) {
	q, db, s := bpQueueDB(t)
	if _, err := db.Exec("CREATE TABLE bp_success(value INTEGER)"); err != nil {
		t.Fatal(err)
	}
	db.SetMaxIdleConns(0)
	before := s.closes
	_, err := withFinalization(t.Context(), q, func(f *finalizationConnection) (int, error) {
		if _, e := f.tx.Exec("INSERT INTO bp_success VALUES(7)"); e != nil {
			return 0, e
		}
		s.closePanic = true
		return 1, f.commit(func(context.Context, *sql.Tx) (bool, error) {
			t.Fatal("successful commit was reconciled")
			return false, nil
		})
	})
	if err != nil || s.closes != before+1 || s.commits != 1 || db.Stats().InUse != 0 {
		t.Fatal("physical close replaced committed success", err, s.closes, s.commits)
	}
	s.closePanic = false
	var count int
	if e := db.QueryRow("SELECT count(*) FROM bp_success").Scan(&count); e != nil || count != 1 {
		t.Fatal("success effect lost or replayed", count, e)
	}
}

// BP17 models the exact legal interleaving after Conn.Close returns the
// physical owner to the pool but before withFinalization's deferred fallback.
// A healthy old lease must already be detached, and its fallback must not
// revoke the next borrower's lease.
func TestIssue174FinalizationHealthyLeaseHandover(t *testing.T) {
	q, db, s := bpQueueDB(t)
	f, err := acquireFinalization(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.finish(nil); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	lease, err := sqliteconn.ObserveFault(conn)
	if err != nil {
		t.Fatal("healthy old lease leaked across pool return", err)
	}
	defer lease.Release()
	f.fallback()
	if _, err = sqliteconn.ObserveFault(conn); err == nil {
		t.Fatal("old fallback revoked the new lease")
	}
	if err = conn.PingContext(t.Context()); err != nil || s.opens != 1 || s.closes != 0 {
		t.Fatal("healthy handover replaced its physical owner", err, s.opens, s.closes)
	}
}

func TestIssue174FinalizationCancellationCleanupPanic(t *testing.T) {
	q, db, source := bpQueueDB(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	source.rollbackPanic, source.closePanic = true, true
	_, err := withFinalization(ctx, q, func(*finalizationConnection) (int, error) { cancel(); return 0, ctx.Err() })
	if !errors.Is(err, context.Canceled) || source.rollbacks != 1 || source.closes != 1 || source.commits != 0 || db.Stats().InUse != 0 {
		t.Fatal("cleanup displaced cancellation", err, source.rollbacks, source.closes)
	}
}
