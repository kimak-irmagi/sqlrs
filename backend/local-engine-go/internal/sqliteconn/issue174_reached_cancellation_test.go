package sqliteconn

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"
)

// BP02: match pinned database/sql/ctxutil.go when cancellation is reached
// after a successful legacy opening, before ownership can be handed to SQL.
type bpReachedCancellationConn struct {
	driver.Conn
	cancel                       context.CancelFunc
	closedStatements, rolledBack int
}

func (c *bpReachedCancellationConn) Prepare(q string) (driver.Stmt, error) {
	stmt, err := c.Conn.Prepare(q)
	if err != nil {
		return nil, err
	}
	c.cancel()
	return &bpReachedCancellationStmt{Stmt: stmt, owner: c}, nil
}
func (c *bpReachedCancellationConn) Begin() (driver.Tx, error) {
	tx, err := c.Conn.Begin()
	if err != nil {
		return nil, err
	}
	c.cancel()
	return &bpReachedCancellationTx{Tx: tx, owner: c}, nil
}

type bpReachedCancellationStmt struct {
	driver.Stmt
	owner *bpReachedCancellationConn
}

func (s *bpReachedCancellationStmt) Close() error { s.owner.closedStatements++; return s.Stmt.Close() }

type bpReachedCancellationTx struct {
	driver.Tx
	owner *bpReachedCancellationConn
}

func (tx *bpReachedCancellationTx) Rollback() error { tx.owner.rolledBack++; return tx.Tx.Rollback() }

func TestIssue174ReachedLegacyCancellation(t *testing.T) {
	for _, operation := range []string{"prepare", "begin"} {
		t.Run(operation, func(t *testing.T) {
			_, _, source := bpDatabase(t)
			native, err := source.Open(source.path)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			legacy := &bpReachedCancellationConn{Conn: native, cancel: cancel}
			conn := bpProtectChild(t, legacy, source)
			if operation == "prepare" {
				stmt, e := conn.(driver.ConnPrepareContext).PrepareContext(ctx, "SELECT 1")
				if stmt != nil || !errors.Is(e, context.Canceled) || legacy.closedStatements != 1 {
					t.Fatal("reached cancellation published or leaked statement", e, legacy.closedStatements)
				}
			} else {
				tx, e := conn.(driver.ConnBeginTx).BeginTx(ctx, driver.TxOptions{})
				if tx != nil || !errors.Is(e, context.Canceled) || legacy.rolledBack != 1 {
					t.Fatal("reached cancellation published or leaked transaction", e, legacy.rolledBack)
				}
				probe, e := conn.Begin()
				if e != nil {
					t.Fatal("cancelled native transaction remained active", e)
				}
				_ = probe.Rollback()
			}
			if !conn.(driver.Validator).IsValid() || source.opens != 1 || source.closes != 0 {
				t.Fatal("ordinary cancellation corrupted healthy ownership")
			}
		})
	}
}
