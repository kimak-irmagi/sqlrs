package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/sqliteconn"
)

// F02/T01-T03: all transactions and committed effects belong to real SQLite.
// Both caller-owned and explicitly protected connectors observe exact physical
// Close calls. RA05 retains all original cases/assertions for both configurations;
// see issue174-main-test-alignment-2026-12-12.md.
type issue174SettlementSource struct {
	handoffReplyConnector
	mode                                              string
	armed, lost                                       bool
	opens, closes, begins, commits, rollbacks, probes int
}

func (s *issue174SettlementSource) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := s.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	s.opens++
	return &issue174SettlementConn{handoffReplyConn: raw.(*handoffReplyConn), s: s}, nil
}

type issue174SettlementConn struct {
	*handoffReplyConn
	s *issue174SettlementSource
}

func (c *issue174SettlementConn) Close() error { c.s.closes++; return c.handoffReplyConn.Close() }
func (c *issue174SettlementConn) BeginTx(ctx context.Context, o driver.TxOptions) (driver.Tx, error) {
	if c.s.armed {
		c.s.begins++
		if c.s.mode == "acquire-begin" || (c.s.lost && c.s.mode == "read-begin") {
			return nil, errHandoffReadback
		}
	}
	tx, err := c.handoffReplyConn.BeginTx(ctx, o)
	if err != nil {
		return nil, err
	}
	return &issue174SettlementTx{Tx: tx, s: c.s, readback: c.s.lost}, nil
}
func (c *issue174SettlementConn) QueryContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Rows, error) {
	if c.s.armed && c.s.mode == "acquire-setting" && q == "PRAGMA busy_timeout" {
		// Set a real nonzero timeout; the owner must refuse before any business SQL.
		if _, err := c.Conn.(driver.ExecerContext).ExecContext(ctx, "PRAGMA busy_timeout=1", nil); err != nil {
			return nil, err
		}
	}
	if c.s.armed && c.s.lost && c.s.mode == "unreadable-rollback" && strings.HasPrefix(q, "SELECT c.job_id,c.requested_at,j.prepare_kind,b.job_id") {
		return nil, errHandoffReadback
	}
	return c.handoffReplyConn.QueryContext(ctx, q, a)
}
func (c *issue174SettlementConn) ExecContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Result, error) {
	if c.s.armed && q == "BEGIN" {
		c.s.probes++
		if c.s.mode == "probe-begin" || c.s.mode == "rollback-probe" || (c.s.probes == 2 && (c.s.mode == "matched-rollback" || c.s.mode == "unreadable-rollback")) {
			return nil, errHandoffReadback
		}
	}
	if c.s.armed && q == "ROLLBACK" && c.s.probes > 0 && c.s.mode == "probe-rollback" {
		return nil, errHandoffReadback
	}
	return c.handoffReplyConn.ExecContext(ctx, q, a)
}

type issue174SettlementTx struct {
	driver.Tx
	s        *issue174SettlementSource
	readback bool
}

func (tx *issue174SettlementTx) Commit() error {
	err := tx.Tx.Commit()
	if tx.s.armed && err == nil {
		tx.s.commits++
		if tx.s.mode != "control" && tx.s.mode != "rollback-probe" {
			tx.s.lost = true
			return errHandoffLostReply
		}
	}
	return err
}
func (tx *issue174SettlementTx) Rollback() error {
	err := tx.Tx.Rollback()
	if tx.s.armed {
		tx.s.rollbacks++
		if err == nil && ((tx.readback && (tx.s.mode == "matched-rollback" || tx.s.mode == "unreadable-rollback")) || tx.s.mode == "rollback-probe") {
			return errHandoffLostReply
		}
	}
	return err
}

func TestIssue174FinalizationReachedSettlementRefusals(t *testing.T) {
	issue174ReachedSettlementRefusals(t, false)
}

func TestIssue174ProtectedFinalizationReachedSettlementRefusals(t *testing.T) {
	issue174ReachedSettlementRefusals(t, true)
}

// issue174ReachedSettlementRefusals shares literal outcomes and SQLite observers,
// changing only the connector wiring so neither original configuration is lost.
func issue174ReachedSettlementRefusals(t *testing.T, protect bool) {
	t.Helper()
	seed := newIssue174PlanningMatrix(t, "complete")
	for _, mode := range []string{"control", "acquire-closed-pool", "acquire-setting", "acquire-begin", "probe-begin", "probe-rollback", "read-begin", "matched-rollback", "unreadable-rollback", "rollback-probe"} {
		t.Run(mode, func(t *testing.T) {
			f, base := seed.seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			s := &issue174SettlementSource{handoffReplyConnector: handoffReplyConnector{path: file, native: base.native}, mode: mode}
			var connector driver.Connector = s
			if protect {
				var err error
				connector, err = sqliteconn.ProtectConnector(s)
				handoffCheck(t, err)
			}
			db := sql.OpenDB(connector)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { s.armed = false; _ = db.Close() })
			q, err := queue.New(db)
			handoffCheck(t, err)
			s.armed = true
			if mode == "acquire-closed-pool" {
				handoffCheck(t, db.Close())
			}
			job := seed.p.attempt.JobID
			if mode == "rollback-probe" {
				job = "not-admitted"
			}
			got, err := q.RequestJobCancellation(t.Context(), job, issue174Later)
			s.armed = false
			if db.Stats().InUse != 0 {
				t.Fatal("settlement leaked its owned borrower")
			}
			committed := mode == "control" || mode == "probe-begin" || mode == "probe-rollback" || mode == "read-begin" || mode == "matched-rollback" || mode == "unreadable-rollback"
			accepted := mode == "control" || mode == "matched-rollback"
			if accepted {
				if err != nil || got != (queue.JobCancellation{JobID: job, RequestedAt: issue174Later}) {
					t.Fatal("complete committed readback lost established effect", err)
				}
			} else if err == nil || got != (queue.JobCancellation{}) {
				t.Fatal("unavailable settlement granted cancellation authority", err)
			}
			if committed {
				var at string
				handoffCheck(t, f.peer.QueryRow("SELECT requested_at FROM prepare_liquibase_job_cancellations WHERE job_id=?", job).Scan(&at))
				if at != issue174Later || s.commits != 1 {
					t.Fatal("settlement replayed or changed real committed effect", s.commits)
				}
				after := issue174ConsumerInventory(t, f.peer)
				for table, old := range before {
					if table != "prepare_liquibase_job_cancellations" && after[table] != old {
						t.Fatal("settlement changed unrelated history", table)
					}
				}
			} else {
				issue174ConsumerUnchanged(t, f.peer, before)
			}
			if mode == "probe-begin" || mode == "probe-rollback" || mode == "read-begin" || mode == "unreadable-rollback" || mode == "rollback-probe" {
				if !errors.Is(err, queue.ErrFinalizationIndeterminate) {
					t.Fatal("uncertain settlement lost indeterminate classification", err)
				}
			}
			if mode != "control" && mode != "acquire-closed-pool" && (s.opens != 1 || s.closes != 1) {
				t.Fatal("refused owner was not physically retired exactly once", s.opens, s.closes)
			}
			if mode == "matched-rollback" && (s.begins != 2 || s.rollbacks != 1 || s.probes != 2) {
				t.Fatal("confirmed effect retried business SQL or missed failed readback cleanup", s.begins, s.rollbacks, s.probes)
			}
		})
	}
}
