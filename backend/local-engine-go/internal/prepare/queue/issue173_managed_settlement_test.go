package queue_test

import (
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/sqliteconn"
)

// F02 qualifies the existing managed-file CloseObserver using its native
// connector. Wrong connection settings must retire that exact physical owner;
// a healthy borrower's return is not physical Close. No panic adapter is used.
func TestIssue173ManagedFinalizationConnectionOwnership(t *testing.T) {
	seed := newIssue174PlanningMatrix(t, "complete")
	for _, mode := range []string{"control", "invalid-settings"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := seed.seed.copy(t)
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			if !filepath.IsAbs(file) {
				t.Fatal("normal journal has no actual SQLite file")
			}
			db, err := sqliteconn.Open(file)
			handoffCheck(t, err)
			t.Cleanup(func() { handoffCheck(t, db.Close()) })
			q, err := queue.New(db)
			handoffCheck(t, err)
			borrower, err := db.Conn(t.Context())
			handoffCheck(t, err)
			observation, err := sqliteconn.ObserveClose(borrower)
			handoffCheck(t, err)
			original := observation.Snapshot()
			if original.Attempted || original.Completed {
				t.Fatal("fresh managed connection already closed")
			}
			if mode == "invalid-settings" {
				_, err := borrower.ExecContext(t.Context(), "PRAGMA busy_timeout=1")
				handoffCheck(t, err)
			}
			handoffCheck(t, borrower.Close())
			before := issue174ConsumerInventory(t, f.peer)
			job := seed.p.attempt.JobID
			got, err := q.RequestJobCancellation(t.Context(), job, issue174Later)
			if db.Stats().InUse != 0 {
				t.Fatal("finalization retained a borrower")
			}
			closed := observation.Snapshot()
			if mode == "control" {
				if err != nil || got != (queue.JobCancellation{JobID: job, RequestedAt: issue174Later}) || closed.Attempted || closed.Completed {
					t.Fatal("healthy settlement confused pool return with physical close", err, closed)
				}
			} else {
				if err == nil || got != (queue.JobCancellation{}) || !closed.Attempted || !closed.Completed || closed.Err != nil || closed.ID != original.ID {
					t.Fatal("invalid settings granted authority or lost exact native retirement", err, closed)
				}
				issue174ConsumerUnchanged(t, f.peer, before)
				got, err = q.RequestJobCancellation(t.Context(), job, issue174Later)
				if err != nil || got != (queue.JobCancellation{JobID: job, RequestedAt: issue174Later}) {
					t.Fatal("fresh configured connection could not settle once", err)
				}
				borrower, err := db.Conn(t.Context())
				handoffCheck(t, err)
				fresh, err := sqliteconn.ObserveClose(borrower)
				handoffCheck(t, err)
				if snapshot := fresh.Snapshot(); snapshot.ID == original.ID || snapshot.Attempted {
					t.Fatal("refused physical connection was reused", snapshot)
				}
				handoffCheck(t, borrower.Close())
				if observation.Snapshot() != closed {
					t.Fatal("retry changed old physical-close evidence")
				}
			}
			var at string
			handoffCheck(t, f.peer.QueryRow("SELECT requested_at FROM prepare_liquibase_job_cancellations WHERE job_id=?", job).Scan(&at))
			if at != issue174Later {
				t.Fatal("normal effect changed its stable timestamp")
			}
			after := issue174ConsumerInventory(t, f.peer)
			for table, old := range before {
				if table != "prepare_liquibase_job_cancellations" && after[table] != old {
					t.Fatal("settlement changed unrelated history", table)
				}
			}
			// Confirm the caller-owned peer still reads normally after exact retirement.
			var one int
			if err := f.peer.QueryRow("SELECT 1").Scan(&one); err != nil {
				t.Fatal(err)
			}
			if one != 1 {
				t.Fatal("retirement affected the independent peer")
			}
		})
	}
}
