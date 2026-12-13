package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/sqliteconn"
)

// BP14/BP15 and T02: complete authoritative readback establishes the committed
// effect before read-transaction cleanup. A cleanup interruption cannot revoke
// that result. See liquibase-finalization-connection-ownership.md and
// issue174-sqlite-driver-panic-tests-2026-11-20.md.
type issue174ReconciledCleanupSource struct {
	*issue174SettlementSource
	fault  string
	panics int
	value  *struct{ name string }
}

func (s *issue174ReconciledCleanupSource) Connect(ctx context.Context) (driver.Conn, error) {
	native, err := s.issue174SettlementSource.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174ReconciledCleanupConn{native.(*issue174SettlementConn), s}, nil
}

type issue174ReconciledCleanupConn struct {
	*issue174SettlementConn
	source *issue174ReconciledCleanupSource
}

func (c *issue174ReconciledCleanupConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	readback := c.source.lost
	tx, err := c.issue174SettlementConn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &issue174ReconciledCleanupTx{tx, c.source, readback}, nil
}

func (c *issue174ReconciledCleanupConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	s := c.source
	probe := s.armed && s.lost && s.probes == 1 && query == "BEGIN"
	if probe && s.fault == "probe-before" {
		s.panics++
		panic(s.value)
	}
	result, err := c.issue174SettlementConn.ExecContext(ctx, query, args)
	if probe && s.fault == "probe-after" && err == nil {
		s.panics++
		panic(s.value)
	}
	return result, err
}

type issue174ReconciledCleanupTx struct {
	driver.Tx
	source   *issue174ReconciledCleanupSource
	readback bool
}

func (tx *issue174ReconciledCleanupTx) Rollback() error {
	s := tx.source
	if tx.readback && s.armed && s.fault == "rollback-before" {
		s.panics++
		panic(s.value)
	}
	err := tx.Tx.Rollback()
	if tx.readback && s.armed && err == nil {
		switch s.fault {
		case "rollback-after":
			s.panics++
			panic(s.value)
		case "probe-before", "probe-after":
			return errHandoffLostReply
		}
	}
	return err
}

func TestIssue174ProtectedReconciledCommitCleanupPanic(t *testing.T) {
	seed := newIssue174PlanningMatrix(t, "complete")
	for _, fault := range []string{"control", "rollback-before", "rollback-after", "probe-before", "probe-after"} {
		t.Run(fault, func(t *testing.T) {
			f, base := seed.seed.copy(t)
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			s := &issue174ReconciledCleanupSource{
				issue174SettlementSource: &issue174SettlementSource{
					handoffReplyConnector: handoffReplyConnector{path: file, native: base.native},
					mode:                  "reconciled-cleanup",
				},
				fault: fault, value: &struct{ name string }{"readback cleanup"},
			}
			connector, err := sqliteconn.ProtectConnector(s)
			handoffCheck(t, err)
			db := sql.OpenDB(connector)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { s.armed = false; _ = db.Close() })
			q, err := queue.New(db)
			handoffCheck(t, err)
			before := issue174ConsumerInventory(t, f.peer)
			job := seed.p.attempt.JobID
			s.armed = true
			var got queue.JobCancellation
			var recovered any
			func() {
				defer func() { recovered = recover() }()
				got, err = q.RequestJobCancellation(t.Context(), job, issue174Later)
			}()
			s.armed = false

			// Prove the real committed tuple independently even on the red run.
			var count int
			var at string
			handoffCheck(t, f.peer.QueryRow("SELECT count(*),coalesce(min(requested_at),'') FROM prepare_liquibase_job_cancellations WHERE job_id=?", job).Scan(&count, &at))
			if count != 1 || at != issue174Later || s.commits != 1 || s.begins != 2 {
				t.Fatal("lost reply did not reach one real commit and authoritative readback", count, at, s.commits, s.begins)
			}
			after := issue174ConsumerInventory(t, f.peer)
			for table, old := range before {
				if table != "prepare_liquibase_job_cancellations" && after[table] != old {
					t.Fatal("readback cleanup changed unrelated history", table)
				}
			}
			if recovered != nil || err != nil || got != (queue.JobCancellation{JobID: job, RequestedAt: issue174Later}) {
				t.Errorf("cleanup revoked established committed effect: panic=%v err=%v result=%+v", recovered, err, got)
			}
			wantFaults, wantCloses := 1, 1
			if fault == "control" {
				wantFaults, wantCloses = 0, 0
			}
			if s.panics != wantFaults || s.closes != wantCloses || db.Stats().InUse != 0 {
				t.Fatal("cleanup boundary missed or owned borrower leaked", s.panics, s.closes, db.Stats().InUse)
			}
			var enabled int
			handoffCheck(t, db.QueryRow("PRAGMA foreign_keys").Scan(&enabled))
			if enabled != 1 || s.opens != wantCloses+1 {
				t.Fatal("interrupted owner was reused or replacement lost configuration", enabled, s.opens)
			}
		})
	}
}
