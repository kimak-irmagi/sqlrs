package prepare

import (
	"context"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// A03/CC04 retains a real normal psql checkpoint from its succeeded task until
// the owning job finishes. Current psql has no Liquibase-style generic attempt;
// retention authority must not invent an executor or claim replay permission.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func issue171TestUnfinishedPsqlOutput(t *testing.T) {
	t.Run("unfinished-output", func(t *testing.T) {
		m, p, _, _, runtime := newIssue174Workflow(t)
		m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
		m.async = false
		m.psql = &fakePsqlRunner{output: "SELECT 1\n"}
		observed := 0
		original := m.queue.(*queue.SQLiteStore)
		m.queue = &issue171PsqlOwnerJournal{SQLiteStore: original, after: func(ctx context.Context, jobID, taskID string) {
			tasks, err := original.ListTasks(ctx, jobID)
			if err != nil {
				t.Fatal(err)
			}
			for _, task := range tasks {
				if task.TaskID != taskID || task.Type != "state_execute" {
					continue
				}
				if task.Status != StatusSucceeded || task.OutputStateID == nil {
					t.Fatal("normal checkpoint not durably succeeded")
				}
				job, found, err := original.GetJob(ctx, jobID)
				if err != nil || !found || job.Status != StatusRunning {
					t.Fatal("published-output control already terminal", err)
				}
				observed++
				held, err := original.IsStatePinnedForPrepare(ctx, *task.OutputStateID)
				if err != nil || !held {
					t.Fatal("normal psql checkpoint lost unfinished ownership", held, err)
				}
				held, err = store.PrepareProtectsState(ctx, m.store, *task.OutputStateID)
				if err != nil || !held {
					t.Fatal("deletion and queue disagree on psql checkpoint", held, err)
				}
			}
		}}
		accepted, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
		if err != nil {
			t.Fatal(err)
		}
		status, found := m.Get(accepted.JobID)
		if !found || status.Status != StatusSucceeded || status.Result == nil || observed != 1 {
			t.Fatal("normal psql output control failed", status.Error, observed)
		}
		held, err := original.IsStatePinnedForPrepare(t.Context(), status.Result.StateID)
		if err != nil || held {
			t.Fatal("completed psql job retained unfinished-work pin", held, err)
		}
	})
}

// MP06 observes the actual committed task through its succeeded event, outside
// publication exclusion. No returned row or successful write is manufactured.
type issue171PsqlOwnerJournal struct {
	*queue.SQLiteStore
	after func(context.Context, string, string)
}

func (q *issue171PsqlOwnerJournal) AppendEvent(ctx context.Context, event queue.EventRecord) (int64, error) {
	id, err := q.SQLiteStore.AppendEvent(ctx, event)
	if err != nil {
		return id, err
	}
	if event.Type == "task" && event.TaskID != nil && event.Status != nil && *event.Status == StatusSucceeded {
		tasks, err := q.SQLiteStore.ListTasks(ctx, event.JobID)
		if err != nil {
			return id, err
		}
		for _, task := range tasks {
			if task.TaskID == *event.TaskID && task.Type == "state_execute" && task.Status == StatusSucceeded && task.FinishedAt != nil {
				q.after(ctx, event.JobID, task.TaskID)
				break
			}
		}
	}
	return id, nil
}
