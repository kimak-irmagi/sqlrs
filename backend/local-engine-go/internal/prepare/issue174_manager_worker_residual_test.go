package prepare

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// O01/J02, issue174-coverage-program-2026-11-18: successful journal operations
// forward to real SQLite. Refusals occur only at named reached boundaries.
type issue174ManagerWorkerQueue struct {
	*queue.SQLiteStore
	fail      string
	calls     []string
	reads     int
	afterRead func()
}

func (q *issue174ManagerWorkerQueue) hit(phase string) error {
	q.calls = append(q.calls, phase)
	if q.fail == phase {
		return errIssue174WorkflowRefused
	}
	return nil
}
func (q *issue174ManagerWorkerQueue) GetJob(ctx context.Context, id string) (queue.JobRecord, bool, error) {
	q.reads++
	phase := "job-read"
	if q.reads > 1 {
		// Terminal retention reads metadata after the outcome is saved. It
		// does not resume the refused business phase or retry its initial read.
		phase = "retention-read"
	}
	if err := q.hit(phase); err != nil {
		return queue.JobRecord{}, false, err
	}
	job, found, err := q.SQLiteStore.GetJob(ctx, id)
	if q.afterRead != nil && q.reads == 1 {
		q.afterRead()
	}
	return job, found, err
}
func (q *issue174ManagerWorkerQueue) ListTasks(ctx context.Context, id string) ([]queue.TaskRecord, error) {
	if err := q.hit("task-read"); err != nil {
		return nil, err
	}
	return q.SQLiteStore.ListTasks(ctx, id)
}
func (q *issue174ManagerWorkerQueue) UpdateJob(ctx context.Context, id string, update queue.JobUpdate) error {
	if update.Signature != nil {
		if err := q.hit("signature"); err != nil {
			return err
		}
	}
	return q.SQLiteStore.UpdateJob(ctx, id, update)
}
func (q *issue174ManagerWorkerQueue) ReplaceTasks(ctx context.Context, id string, tasks []queue.TaskRecord) error {
	if err := q.hit("plan-save"); err != nil {
		return err
	}
	return q.SQLiteStore.ReplaceTasks(ctx, id, tasks)
}

func TestIssue174ManagerWorkerReachedRefusals(t *testing.T) {
	for _, phase := range []string{"plan-success", "missing-job", "job-read", "cancel-after-read", "store-validation", "task-read", "signature", "plan-save"} {
		t.Run(phase, func(t *testing.T) {
			m, prepared, db, _, _ := managedExecutionFixture(t)
			base := m.queue.(*queue.SQLiteStore)
			runtime := &fakeRuntime{}
			m.runtime = runtime
			m.validateStore = func(string) error {
				if phase == "store-validation" {
					return errIssue174WorkflowRefused
				}
				return nil
			}
			prepared.request.PlanOnly = true
			requestJSON, err := json.Marshal(prepared.request)
			if err != nil {
				t.Fatal(err)
			}
			const job = "issue174-manager-worker"
			if phase != "missing-job" {
				err = base.CreateJob(t.Context(), queue.JobRecord{JobID: job, Status: StatusQueued, Purpose: "prepare",
					PrepareKind: "psql", ImageID: prepared.request.ImageID, ResolvedImageID: prepared.effectiveImageID(),
					PlanOnly: true, SnapshotMode: "always", PrepareArgsNormalized: &prepared.argsNormalized,
					RequestJSON: strPtr(string(requestJSON)), LineageRef: prepared.managed.LineageRef,
					IdentityDigest: prepared.managed.IdentityDigest, CreatedAt: m.normalTimestamp()})
				if err != nil {
					t.Fatal("normal job admission prerequisite failed", err)
				}
			}
			q := &issue174ManagerWorkerQueue{SQLiteStore: base, fail: phase}
			m.queue = q
			cancelReached := false
			if phase == "cancel-after-read" {
				q.afterRead = func() {
					runner := m.getRunner(job)
					if runner == nil {
						t.Fatal("cancellation missed the active owner")
					}
					cancelReached = true
					runner.cancel()
				}
			}
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			m.runJob(prepared, job)
			if m.getRunner(job) != nil || len(runtime.startCalls) != 0 || len(runtime.execCalls) != 0 || len(runtime.initCalls) != 0 {
				t.Fatal("manager leaked its runner or executed native work")
			}
			after := issue174ManagerInventory(t, peer)
			if phase == "missing-job" {
				if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(q.calls, []string{"job-read"}) {
					t.Fatal("missing job created history or continued work")
				}
				return
			}
			actual, found, err := base.GetJob(t.Context(), job)
			if err != nil || !found || actual.FinishedAt == nil {
				t.Fatal("manager did not finish its public projection", err)
			}
			repeatTerminal := func() {
				q.fail, q.calls, q.reads, q.afterRead = "", nil, 0, nil
				saved := issue174ManagerInventory(t, peer)
				m.runJob(prepared, job)
				if !reflect.DeepEqual(saved, issue174ManagerInventory(t, peer)) || !reflect.DeepEqual(q.calls, []string{"job-read"}) || m.getRunner(job) != nil {
					t.Fatal("terminal job replayed or changed its retained history")
				}
				if len(runtime.startCalls) != 0 || len(runtime.execCalls) != 0 || len(runtime.initCalls) != 0 {
					t.Fatal("terminal repeat reached native work")
				}
			}
			if phase == "plan-success" {
				tasks, err := base.ListTasks(t.Context(), job)
				if err != nil || len(tasks) == 0 || actual.Status != StatusSucceeded || actual.ErrorJSON != nil {
					t.Fatal("real plan-only positive control failed", err)
				}
				for _, task := range tasks {
					if task.Status != StatusSucceeded {
						t.Fatal("positive control did not finish its durable plan")
					}
				}
				if !reflect.DeepEqual(q.calls, []string{"job-read", "task-read", "signature", "plan-save", "retention-read"}) {
					t.Fatal("positive control did not reach all planned boundaries", q.calls)
				}
				repeatTerminal()
				return
			}
			if actual.Status != StatusFailed || actual.ErrorJSON == nil {
				t.Fatal("refused worker reported success or lost its failure")
			}
			var problem ErrorResponse
			if err := json.Unmarshal([]byte(*actual.ErrorJSON), &problem); err != nil {
				t.Fatal(err)
			}
			wantCode, wantMessage := "internal_error", map[string]string{
				"job-read": "cannot load job", "store-validation": "state store not ready",
				"task-read": "cannot load tasks", "signature": "cannot update job signature", "plan-save": "cannot store tasks",
			}[phase]
			if phase == "cancel-after-read" {
				wantCode, wantMessage = "cancelled", "job cancelled"
				if !cancelReached {
					t.Fatal("cancellation boundary was not reached")
				}
			} else if !strings.Contains(problem.Details, errIssue174WorkflowRefused.Error()) {
				t.Fatal("failure projection lost its original refusal")
			}
			if problem.Code != wantCode || problem.Message != wantMessage {
				t.Fatal("failure projection selected a different cause")
			}
			wantCalls := []string{"job-read"}
			if phase == "task-read" || phase == "signature" || phase == "plan-save" {
				wantCalls = append(wantCalls, "task-read")
			}
			if phase == "signature" || phase == "plan-save" {
				wantCalls = append(wantCalls, "signature")
			}
			if phase == "plan-save" {
				wantCalls = append(wantCalls, "plan-save")
			}
			wantCalls = append(wantCalls, "retention-read")
			if !reflect.DeepEqual(q.calls, wantCalls) {
				t.Fatal("refused worker crossed its reached boundary", q.calls)
			}
			for table, rows := range before {
				if table != "prepare_jobs" && table != "prepare_events" && table != "sqlite_sequence" && !reflect.DeepEqual(rows, after[table]) {
					t.Fatal("worker refusal changed private ownership or saved a partial plan in", table)
				}
			}
			repeatTerminal()
		})
	}
}
