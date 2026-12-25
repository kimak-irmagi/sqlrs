package prepare

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
)

// BW2 observes only the original job, after the independent donor succeeded.
type bwTransfer struct {
	*queue.SQLiteStore
	job, cut               string
	armed, selected, fired bool
	stopped                func()
}

func (q *bwTransfer) fail(cut string) bool {
	if q.armed && !q.fired && q.cut == cut {
		q.fired = true
		return true
	}
	return false
}
func (q *bwTransfer) RequestLiquibaseSessionRunnerStop(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	if s.JobID == q.job && q.fail("stop") {
		return bwUnavailable
	}
	return q.SQLiteStore.RequestLiquibaseSessionRunnerStop(ctx, s)
}
func (q *bwTransfer) ReadLiquibaseSession(ctx context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	s, ok, err := q.SQLiteStore.ReadLiquibaseSession(ctx, id)
	if ok && s.JobID == q.job && s.RunnerPhase == "stopped" {
		if q.fail("session-read") {
			return s, false, bwUnavailable
		}
		if q.fail("session-changed") {
			s.WorkerGeneration++
		}
		if q.fail("marker") {
			q.stopped()
		}
	}
	return s, ok, err
}
func (q *bwTransfer) SaveLiquibaseSessionCacheDisposal(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, at string) error {
	err := q.SQLiteStore.SaveLiquibaseSessionCacheDisposal(ctx, s, i, at)
	if s.JobID == q.job && err == nil {
		q.selected = true
	}
	return err
}
func (q *bwTransfer) ListTasks(ctx context.Context, job string) ([]queue.TaskRecord, error) {
	tasks, err := q.SQLiteStore.ListTasks(ctx, job)
	if job == q.job && q.selected {
		if q.fail("tasks") {
			return nil, bwUnavailable
		}
		if q.fail("position") {
			for i := range tasks {
				if tasks[i].TaskID == "execute-2" {
					tasks[i].Position++
				}
			}
		}
	}
	return tasks, err
}
func (q *bwTransfer) GetLiquibaseExecutionForJob(ctx context.Context, job string) (queue.LiquibaseExecutionRecord, bool, error) {
	v, ok, err := q.SQLiteStore.GetLiquibaseExecutionForJob(ctx, job)
	if job == q.job && q.selected {
		if q.fail("execution") {
			return v, false, bwUnavailable
		}
		if q.fail("missing-execution") {
			return v, false, nil
		}
		if q.fail("binding") {
			v.ExecutionFingerprint = "invalid"
		}
	}
	return v, ok, err
}
func (q *bwTransfer) BindStep(ctx context.Context, job, task string, b queue.ExecutionBinding, at string) error {
	if job == q.job && q.selected && q.fail("save-binding") {
		return bwUnavailable
	}
	return q.SQLiteStore.BindStep(ctx, job, task, b, at)
}
func (q *bwTransfer) NextCloneGeneration(ctx context.Context, job string) (int, error) {
	if job == q.job && q.selected && q.fail("generation") {
		return 0, bwUnavailable
	}
	return q.SQLiteStore.NextCloneGeneration(ctx, job)
}
func (q *bwTransfer) CommitLiquibaseSessionCacheSupersession(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target string, next *queue.LiquibaseSessionLaunch, dir, kind string, v queue.LiquibaseSessionAbsenceVerifier, at string) error {
	if s.JobID == q.job {
		if q.fail("write") {
			return bwUnavailable
		}
		if q.fail("witness") {
			s.RunnerID = "changed"
			return v.VerifyReleasedLiquibaseSession(ctx, s, queue.ClonePlan{}, "")
		}
	}
	return q.SQLiteStore.CommitLiquibaseSessionCacheSupersession(ctx, s, i, target, next, dir, kind, v, at)
}

type bwAbsence struct {
	*issue174WorkflowRuntime
	q *bwTransfer
}

func (r *bwAbsence) VerifyContainerAbsent(ctx context.Context, id string) error {
	if r.q.selected && r.q.fail("absence") {
		return bwUnavailable
	}
	return r.issue174WorkflowRuntime.VerifyContainerAbsent(ctx, id)
}

// BW2, issue171-b-coverage-2026-12-25. Failure before selection leaves
// no pin. After selection it must survive until an authorized disposition.
func TestIssue171BW2Transfer(t *testing.T) {
	for _, cut := range []string{"stop", "session-read", "session-changed", "marker", "tasks", "position", "execution", "missing-execution", "binding", "save-binding", "generation", "absence", "witness", "write"} {
		t.Run(cut, func(t *testing.T) {
			m, p, job, db, r := newIssue174Workflow(t)
			q := &bwTransfer{SQLiteStore: m.queue.(*queue.SQLiteStore), job: job, cut: cut}
			m.queue = q
			m.runtime = &bwAbsence{issue174WorkflowRuntime: r, q: q}
			var starts, calls int
			var target, dir string
			r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
				if id.JobID != job || id.TaskID != "execute-1" || q.armed {
					return
				}
				donor := job + "-bw2"
				req := admitIssue174WorkflowAgain(t, m, p, donor, "prepare")
				if runIssue174Workflow(t, m, req, donor) != preparecost.Succeeded {
					t.Fatal("donor failed")
				}
				tasks, err := q.ListTasks(t.Context(), donor)
				if err != nil {
					t.Fatal(err)
				}
				for _, task := range tasks {
					if task.TaskID == id.TaskID {
						target = *task.OutputStateID
					}
				}
				entry, ok, err := m.store.GetState(t.Context(), target)
				if err != nil || !ok {
					t.Fatal("donor target", err)
				}
				dir, err = m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, target)
				if err != nil {
					t.Fatal(err)
				}
				q.stopped = func() {
					marker := statefs.PublishedMarkerPath(dir, "copy")
					data, err := os.ReadFile(marker)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.Remove(marker); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() {
						if err := os.WriteFile(marker, data, 0600); err != nil {
							t.Error(err)
						}
					})
				}
				starts, calls = r.starts, r.invocations
				q.armed = true
			}
			result := runIssue174Workflow(t, m, p, job)
			status, found := m.Get(job)
			if !found || !q.fired || result != preparecost.Failed || status.Status != "recovery_required" || status.Result != nil || starts != r.starts || calls != r.invocations {
				t.Fatal("handoff refusal", q.fired, result, status.Status, status.Error, starts, r.starts, calls, r.invocations)
			}
			var sessions, cached int
			if err := db.QueryRow("SELECT (SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=?1),(SELECT count(*) FROM prepare_tasks WHERE job_id=?1 AND task_id='execute-1' AND status='succeeded' AND cached=1)", job).Scan(&sessions, &cached); err != nil || sessions != 1 || cached != 0 {
				t.Fatal("unexpected successor or task", sessions, cached, err)
			}
			choice, ok, err := q.LoadLiquibaseCacheTarget(t.Context(), job, "execute-1", 1)
			if err != nil || ok != q.selected || ok && (choice.TargetStateID != target || choice.TransferredAt != nil || choice.ReleasedAt != nil) {
				t.Fatal("incorrect selection", err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
			if err != nil || string(data) != "owned baseline\n" {
				t.Fatal("donor changed", err)
			}
		})
	}
}
