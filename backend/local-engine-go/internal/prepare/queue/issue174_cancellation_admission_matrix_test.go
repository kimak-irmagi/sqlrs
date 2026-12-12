// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T01/T02: admission, not a disposal fixture, owns the immutable cancellation
// request. A committed lost reply must be certified from the same borrower;
// unreadable settlement is not a false acceptance or permission to execute SQL.
func assertIssue174CancellationAdmission(t *testing.T, f *issue174FailureFixture, before map[string]string, jobID string) {
	t.Helper()
	after := mainPathJournalRows(t, f.peer)
	const table = "prepare_liquibase_job_cancellations"
	for name, raw := range before {
		if name != table && after[name] != raw {
			t.Fatal("cancellation changed unrelated history", name)
		}
	}
	old, now := f.namedRows(t, table, before[table]), f.namedRows(t, table, after[table])
	if len(now) != len(old)+1 {
		t.Fatal("cancellation inserted wrong number of rows")
	}
	for _, row := range old {
		found := false
		for _, current := range now {
			found = found || reflect.DeepEqual(row, current)
		}
		if !found {
			t.Fatal("cancellation rewrote foreign request")
		}
	}
	own := 0
	for _, row := range now {
		if row["job_id"] == jobID {
			own++
			if !reflect.DeepEqual(row, map[string]any{"job_id": jobID, "requested_at": issue174Later}) {
				t.Fatal("cancellation changed immutable request fields")
			}
		}
	}
	if own != 1 {
		t.Fatal("exact cancellation missing")
	}
}

func TestIssue174CancellationAdmissionMatrix(t *testing.T) {
	s := newIssue174PlanningMatrix(t, "complete")
	jobID := s.p.attempt.JobID
	call := func(f *issue174FailureFixture) (queue.JobCancellation, error) {
		return f.q.RequestJobCancellation(t.Context(), jobID, issue174Later)
	}
	f, c := s.seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	c.record = true
	got, err := call(f)
	handoffCheck(t, err)
	c.record = false
	if got != (queue.JobCancellation{JobID: jobID, RequestedAt: issue174Later}) {
		t.Fatal("admission changed request")
	}
	assertIssue174CancellationAdmission(t, f, before, jobID)
	committed := mainPathJournalRows(t, f.peer)
	repeated, err := f.q.RequestJobCancellation(t.Context(), jobID, "2026-11-09T12:00:00Z")
	handoffCheck(t, err)
	if repeated != got {
		t.Fatal("repeat changed original cancellation time")
	}
	f.unchanged(t, committed)
	for index, read := range c.reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%02d/stream_%t", index+1, stream), func(t *testing.T) {
				f, c := s.seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				c.record, c.failAt, c.stream = true, index+1, stream
				got, err := call(f)
				c.record = false
				if err == nil || got != (queue.JobCancellation{}) || c.hits != 1 || len(c.reads) != index+1 || c.reads[index] != read {
					t.Fatal("read refusal admitted cancellation", err, c.hits)
				}
				f.unchanged(t, before)
			})
		}
	}
	for index, write := range c.writes {
		if write.affected == 0 {
			continue
		}
		t.Run(fmt.Sprintf("statement_%02d", index+1), func(t *testing.T) {
			f, c := s.seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			c.record, c.abortAt = true, index+1
			got, err := call(f)
			c.record = false
			if err == nil || got != (queue.JobCancellation{}) || c.hits != 1 {
				t.Fatal("ABORT admitted cancellation", err, c.hits)
			}
			f.unchanged(t, before)
		})
	}
	for _, mode := range []string{"busy", "lost-reply", "unreadable-query", "unreadable-stream", "caller-cancel"} {
		t.Run(mode, func(t *testing.T) {
			f, c := s.seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			var held *sql.Tx
			ctx := t.Context()
			if mode == "busy" {
				var err error
				held, err = f.peer.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
				handoffCheck(t, err)
				defer held.Rollback()
				var n int
				handoffCheck(t, held.QueryRow("SELECT count(*) FROM prepare_jobs").Scan(&n))
			} else if mode == "caller-cancel" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				defer cancel()
				c.cancel, c.cancelAfter = cancel, "INSERT INTO prepare_liquibase_job_cancellations"
			} else {
				c.armOnWrite = true
				if mode != "lost-reply" {
					c.failAt = len(c.reads) + lenControlCancellationReads(t, s) + 1
					c.stream = mode == "unreadable-stream"
				}
			}
			c.record = true
			got, err := f.q.RequestJobCancellation(ctx, jobID, issue174Later)
			c.record = false
			if held != nil {
				handoffCheck(t, held.Rollback())
			}
			switch mode {
			case "busy":
				var code interface{ Code() int }
				if !errors.As(err, &code) || code.Code() != 5 || got != (queue.JobCancellation{}) {
					t.Fatal("not real COMMIT BUSY", err)
				}
				f.unchanged(t, before)
			case "caller-cancel":
				if !errors.Is(err, context.Canceled) || got != (queue.JobCancellation{}) || c.cancellations != 1 {
					t.Fatal("cancelled caller gained admission", err, c.cancellations)
				}
				f.unchanged(t, before)
			case "lost-reply":
				handoffCheck(t, err)
				if c.commits != 1 || got.JobID != jobID {
					t.Fatal("lost reply did not settle exact committed request", c.commits)
				}
				assertIssue174CancellationAdmission(t, f, before, jobID)
			default:
				if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || got != (queue.JobCancellation{}) || c.hits != 1 || c.commits != 1 {
					t.Fatal("unreadable settlement gained acceptance", err, c.hits, c.commits)
				}
				assertIssue174CancellationAdmission(t, f, before, jobID)
			}
		})
	}
	t.Run("contradictory-settlement", func(t *testing.T) {
		f, native := s.seed.copy(t)
		before := mainPathJournalRows(t, f.peer)
		q, c := issue174FinalizationObserver(t, f, native.native, "SELECT c.job_id,c.requested_at,j.prepare_kind,b.job_id", 1, "2026-11-09T12:00:00Z")
		c.armed = true
		got, err := q.RequestJobCancellation(t.Context(), jobID, issue174Later)
		if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, queue.ErrJobCancellationIndeterminate) || got != (queue.JobCancellation{}) || c.hits != 1 || c.commits != 1 {
			t.Fatal("contradictory request accepted", err, c.hits, c.commits)
		}
		assertIssue174CancellationAdmission(t, f, before, jobID)
	})
}

func lenControlCancellationReads(t *testing.T, s *issue174PlanningMatrix) int {
	t.Helper()
	f, c := s.seed.copy(t)
	c.record = true
	_, err := f.q.RequestJobCancellation(t.Context(), s.p.attempt.JobID, issue174Later)
	handoffCheck(t, err)
	c.record = false
	return len(c.reads)
}
