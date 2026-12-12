// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

// W03: cancellation after planning/suffix persistence but before session
// transfer has a separate destructive owner. Context cancellation alone never
// substitutes the actual persisted request. No recovery producer is introduced.
type issue174RetainedCancelJournal struct {
	*queue.SQLiteStore
	ready, cut, accept bool
	cancel             context.CancelFunc
	t                  *testing.T
}

func (q *issue174RetainedCancelJournal) AppendPlanningSuffix(ctx context.Context, job string, tasks []queue.TaskRecord) error {
	err := q.SQLiteStore.AppendPlanningSuffix(ctx, job, tasks)
	if err == nil {
		q.ready = true
	}
	return err
}
func (q *issue174RetainedCancelJournal) GetLiquibaseExecutionForJob(ctx context.Context, job string) (queue.LiquibaseExecutionRecord, bool, error) {
	got, found, err := q.SQLiteStore.GetLiquibaseExecutionForJob(ctx, job)
	if err == nil && found && q.ready && !q.cut {
		q.cut = true
		if q.accept {
			if _, err := q.SQLiteStore.RequestJobCancellation(context.WithoutCancel(ctx), job, mainPathCancellationTime); err != nil {
				q.t.Fatal("normal cancellation admission failed", err)
			}
		}
		q.cancel()
	}
	return got, found, err
}

const mainPathCancellationTime = "2026-11-25T00:00:00Z"

func TestIssue174RetainedPlanningCancellationBoundary(t *testing.T) {
	t.Run("control", func(t *testing.T) {
		m, p, job, _, _ := newIssue174Workflow(t)
		if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
			t.Fatal("normal retained planning control failed")
		}
	})
	for _, accept := range []bool{true, false} {
		name := "accepted"
		if !accept {
			name = "context-only"
		}
		t.Run(name, func(t *testing.T) {
			m, p, job, db, r := newIssue174Workflow(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			q := &issue174RetainedCancelJournal{SQLiteStore: m.queue.(*queue.SQLiteStore), accept: accept, cancel: cancel, t: t}
			m.queue = q
			runner := m.registerRunner(job, cancel)
			defer func() { close(runner.done); m.unregisterRunner(job) }()
			outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, runner, p, job)
			status, found := m.Get(job)
			if !q.cut || !found || r.invocations != 0 || r.starts != 1 || status.Result != nil || status.CacheExplainResult != nil || status.Error == nil {
				t.Fatal("pre-transfer cancellation missed its exact no-SQL boundary", outcome, status.Error)
			}
			var cancellations, sessions, instances, states int
			for query, target := range map[string]*int{
				"SELECT count(*) FROM prepare_liquibase_job_cancellations WHERE job_id=?": &cancellations,
				"SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=?":          &sessions,
			} {
				if err := db.QueryRow(query, job).Scan(target); err != nil {
					t.Fatal(err)
				}
			}
			if err := db.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("SELECT count(*) FROM states").Scan(&states); err != nil {
				t.Fatal(err)
			}
			if sessions != 0 || instances != 0 || states != 0 {
				t.Fatal("pre-transfer cancellation created a session or publication")
			}
			if accept {
				if outcome != preparecost.Cancelled || status.Status != StatusFailed || status.Error.Code != "cancelled" || status.FinishedAt == nil || cancellations != 1 || len(r.databases) != 0 || len(r.containers) != 0 {
					t.Fatal("accepted pre-transfer cancellation did not finish exact disposal", outcome, status.Error, len(r.databases))
				}
				var kind, at string
				if err := db.QueryRow("SELECT outcome_kind FROM prepare_liquibase_job_finalizations WHERE job_id=?", job).Scan(&kind); err != nil || kind != "cancelled" {
					t.Fatal("accepted cancellation lost terminal intent", err)
				}
				if err := db.QueryRow("SELECT requested_at FROM prepare_liquibase_job_cancellations WHERE job_id=?", job).Scan(&at); err != nil || at != mainPathCancellationTime {
					t.Fatal("accepted cancellation changed its original time", err)
				}
			} else if outcome != preparecost.Failed || status.Status != "recovery_required" || status.Error.Code != "recovery_required" || status.Error.Details != "" || status.FinishedAt != nil || cancellations != 0 || len(r.databases) != 1 {
				t.Fatal("context alone granted destructive/terminal cancellation authority", outcome, status.Error, len(r.databases))
			}
		})
	}
}
