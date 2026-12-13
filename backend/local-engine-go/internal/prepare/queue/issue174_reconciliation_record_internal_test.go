package queue

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/sqliteconn"
)

// BP12's independent first-panic record also constrains reconciliation: a
// callback that suppresses its read failure cannot certify a committed result.
// Requirements: issue174-sqlite-driver-panic-tests-2026-11-20.md.
type bpReconciliationReplySource struct {
	*bpQueueSource
	drop bool
}

func (s *bpReconciliationReplySource) Connect(ctx context.Context) (driver.Conn, error) {
	native, err := s.bpQueueSource.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &bpReconciliationReplyConn{native.(*bpQueueConn), s}, nil
}

type bpReconciliationReplyConn struct {
	*bpQueueConn
	source *bpReconciliationReplySource
}

func (c *bpReconciliationReplyConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	tx, err := c.bpQueueConn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &bpReconciliationReplyTx{tx, c.source}, nil
}

type bpReconciliationReplyTx struct {
	driver.Tx
	source *bpReconciliationReplySource
}

func (tx *bpReconciliationReplyTx) Commit() error {
	err := tx.Tx.Commit()
	if err == nil && tx.source.drop {
		tx.source.drop = false
		return errors.New("lost ordinary commit reply")
	}
	return err
}

func TestIssue174FinalizationReconciliationSuppressedPanic(t *testing.T) {
	for _, suppress := range []bool{false, true} {
		name := "control"
		if suppress {
			name = "suppressed"
		}
		t.Run(name, func(t *testing.T) {
			s := &bpReconciliationReplySource{bpQueueSource: &bpQueueSource{
				path:    filepath.Join(t.TempDir(), "queue.sqlite"),
				primary: &struct{ name string }{"readback business panic"},
			}}
			connector, err := sqliteconn.ProtectConnector(s)
			if err != nil {
				t.Fatal(err)
			}
			db := sql.OpenDB(connector)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { s.queryPanic = false; _ = db.Close() })
			q, err := New(db)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec("CREATE TABLE bp_reconciled(value INTEGER)"); err != nil {
				t.Fatal(err)
			}
			s.drop = true
			var value int
			var recovered any
			func() {
				defer func() { recovered = recover() }()
				value, err = withFinalization(t.Context(), q, func(f *finalizationConnection) (int, error) {
					if _, e := f.tx.Exec("INSERT INTO bp_reconciled VALUES(1)"); e != nil {
						return 0, e
					}
					return 42, f.commit(func(ctx context.Context, tx *sql.Tx) (bool, error) {
						if suppress {
							s.queryPanic = true
							_, _, e := loadFinalization(ctx, tx, "missing")
							if !errors.Is(e, ErrLiquibaseFinalization) {
								t.Fatal("reader lost its safe domain error", e)
							}
							// Deliberately dishonest callback, as in BP12's work
							// control: the independent record must still win.
							return true, nil
						}
						var count int
						e := tx.QueryRowContext(ctx, "SELECT count(*) FROM bp_reconciled WHERE value=1").Scan(&count)
						return count == 1, e
					})
				})
			}()
			s.queryPanic = false
			if suppress {
				if recovered != s.primary || value != 0 || s.closes != 1 {
					t.Errorf("suppressed read interruption authorized success: panic=%v value=%d closes=%d", recovered, value, s.closes)
				}
			} else if recovered != nil || err != nil || value != 42 || s.closes != 0 {
				t.Fatal("ordinary complete readback failed its positive control", recovered, value, err, s.closes)
			}
			if s.commits != 1 || db.Stats().InUse != 0 {
				t.Fatal("reconciliation replayed commit or leaked ownership", s.commits, db.Stats().InUse)
			}
			var count int
			if e := db.QueryRow("SELECT count(*) FROM bp_reconciled WHERE value=1").Scan(&count); e != nil || count != 1 {
				t.Fatal("independent observation lost the actual committed effect", count, e)
			}
		})
	}
}
