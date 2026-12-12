package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/sqliteconn"
)

// T04: exceptional exits retain the original panic and retire their exact
// physical borrower, even if transaction rollback itself panics. See
// liquibase-finalization-connection-ownership.md, exceptional cleanup contract.
type issue174PanicOwner struct {
	handoffReplyConnector
	armed, acquisition, rollbackPanic bool
	primary, secondary                *struct{ name string }
	opened, closed, rollbacks         int
}

func (c *issue174PanicOwner) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	c.opened++
	return &issue174PanicOwnerConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174PanicOwnerConn struct {
	*handoffReplyConn
	control *issue174PanicOwner
}

func (c *issue174PanicOwnerConn) Close() error { c.control.closed++; return c.handoffReplyConn.Close() }
func (c *issue174PanicOwnerConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if c.control.armed && ((c.control.acquisition && q == "PRAGMA foreign_keys") || (!c.control.acquisition && strings.HasPrefix(q, "SELECT j.prepare_kind,j.status,b.job_id"))) {
		panic(c.control.primary)
	}
	return c.handoffReplyConn.QueryContext(ctx, q, args)
}
func (c *issue174PanicOwnerConn) BeginTx(ctx context.Context, o driver.TxOptions) (driver.Tx, error) {
	tx, err := c.handoffReplyConn.BeginTx(ctx, o)
	if err != nil {
		return nil, err
	}
	return &issue174PanicOwnerTx{Tx: tx, control: c.control}, nil
}

type issue174PanicOwnerTx struct {
	driver.Tx
	control *issue174PanicOwner
}

func (tx *issue174PanicOwnerTx) Rollback() error {
	err := tx.Tx.Rollback()
	tx.control.rollbacks++
	if tx.control.armed && tx.control.rollbackPanic {
		panic(tx.control.secondary)
	}
	return err
}

func TestIssue174FinalizationPanicOwnership(t *testing.T) {
	seed := newIssue174PlanningMatrix(t, "complete")
	for _, phase := range []string{"acquisition", "work", "rollback"} {
		t.Run(phase, func(t *testing.T) {
			f, native := seed.seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			c := &issue174PanicOwner{handoffReplyConnector: handoffReplyConnector{path: file, native: native.native}, primary: &struct{ name string }{"original"}, secondary: &struct{ name string }{"rollback"}, acquisition: phase == "acquisition", rollbackPanic: phase == "rollback"}
			protected, err := sqliteconn.ProtectConnector(c)
			handoffCheck(t, err)
			db := sql.OpenDB(protected)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { c.armed = false; _ = db.Close() })
			q, err := queue.New(db)
			handoffCheck(t, err)
			c.armed = true
			var recovered any
			func() {
				defer func() { recovered = recover() }()
				_, _ = q.RequestJobCancellation(t.Context(), seed.p.attempt.JobID, issue174Later)
			}()
			c.armed = false
			if recovered != c.primary {
				t.Fatal("cleanup replaced original panic", recovered)
			}
			if c.opened != 1 || c.closed != 1 || db.Stats().InUse != 0 {
				t.Fatal("panic leaked or reused its physical borrower", c.opened, c.closed, db.Stats().InUse)
			}
			if phase != "acquisition" && c.rollbacks != 1 {
				t.Fatal("panic cleanup retried transaction rollback", c.rollbacks)
			}
			f.unchanged(t, before)
			// A subsequent valid request must use a new physical connection and may
			// not certify or replay anything from the exceptional transaction.
			request, err := q.RequestJobCancellation(t.Context(), seed.p.attempt.JobID, issue174Later)
			handoffCheck(t, err)
			if c.opened != 2 || request.JobID != seed.p.attempt.JobID {
				t.Fatal("retired borrower reentered pool", c.opened)
			}
		})
	}
}
