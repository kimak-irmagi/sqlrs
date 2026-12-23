package prepare

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

type issue171CommonAdmissionJournal struct {
	*issue171AdmissionJournal
	afterPlan  func()
	afterEvent func()
}

func (q *issue171CommonAdmissionJournal) ReplaceTasks(ctx context.Context, job string, tasks []queue.TaskRecord) error {
	if err := q.SQLiteStore.ReplaceTasks(ctx, job, tasks); err != nil {
		return err
	}
	q.job = job
	if q.afterPlan != nil {
		callback := q.afterPlan
		q.afterPlan = nil
		callback()
	}
	return nil
}

func (q *issue171CommonAdmissionJournal) AppendEvent(ctx context.Context, event queue.EventRecord) (int64, error) {
	id, err := q.SQLiteStore.AppendEvent(ctx, event)
	if err == nil && event.JobID == q.job && event.Type == "task" && event.TaskID != nil && *event.TaskID == q.task && event.Status != nil && *event.Status == StatusSucceeded && q.afterEvent != nil {
		callback := q.afterEvent
		q.afterEvent = nil
		callback()
	}
	return id, err
}

// A04's common planned hit is a real public psql preparation, not a fictional
// session fixture. The winning source admission commits its unfinished output
// pin under the actual OS descriptor; a losing stale prediction dispatches no
// SQL. Runtime/SQL doubles qualify ordinary ordering, not native execution.
// Requirements: issue171 delivery plan section 4A, CC09/DF02.
func TestIssue171A04CommonCachedPrediction(t *testing.T) {
	for _, order := range []string{"admission-first", "removal-first"} {
		t.Run(order, func(t *testing.T) {
			m, p, _, _, runtime := newIssue174Workflow(t)
			m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
			m.async = false
			sequence := 0
			m.idGen = func() (string, error) { sequence++; return fmt.Sprintf("issue171-common-admission-%d", sequence), nil }
			sql := &fakePsqlRunner{output: "SELECT 1\n"}
			m.psql = sql
			req := Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
			cold, err := m.Submit(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			status, found := m.Get(cold.JobID)
			if !found || status.Status != StatusSucceeded || status.Result == nil || len(sql.runs) != 1 {
				t.Fatal("real common source missing", status.Error)
			}
			source := status.Result.StateID
			d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
			if err != nil {
				t.Fatal(err)
			}
			result, found, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
			if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
				t.Fatal("source instance not lawfully retired", err)
			}
			base := m.queue.(*queue.SQLiteStore)
			journal := &issue171CommonAdmissionJournal{issue171AdmissionJournal: &issue171AdmissionJournal{SQLiteStore: base, task: "execute-0"}}
			m.queue = journal
			if order == "removal-first" {
				journal.afterPlan = func() {
					tasks, err := base.ListTasks(t.Context(), journal.job)
					if err != nil {
						t.Fatal(err)
					}
					predicted := false
					for _, task := range tasks {
						if task.Type == "state_execute" && task.Cached != nil && *task.Cached && task.OutputStateID != nil && *task.OutputStateID == source {
							predicted = true
						}
					}
					if !predicted {
						t.Fatal("real plan had no positive cache prediction")
					}
					result, found, err := d.DeleteState(t.Context(), source, deletion.DeleteOptions{})
					if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
						t.Fatal("lawful removal did not win", err, result)
					}
				}
				accepted, err := m.Submit(t.Context(), req)
				if err != nil {
					t.Fatal(err)
				}
				status, found := m.Get(accepted.JobID)
				if !found || status.Status == StatusSucceeded || len(sql.runs) != 1 {
					t.Fatal("lost planned source dispatched SQL or became a successful hit", status.Status, len(sql.runs))
				}
				return
			}
			admission, release, event, finish := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
			var releaseOnce, finishOnce sync.Once
			t.Cleanup(func() { releaseOnce.Do(func() { close(release) }); finishOnce.Do(func() { close(finish) }) })
			journal.beforeSuccess = func() error {
				probe, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
				defer cancel()
				journal.held = errors.Is(withEvictLock(probe, m.stateStoreRoot, func() error { return nil }), context.DeadlineExceeded)
				close(admission)
				if !journal.held {
					return errors.New("common cached admission bypassed descriptor")
				}
				<-release
				return nil
			}
			journal.afterEvent = func() { close(event); <-finish }
			worker := make(chan error, 1)
			go func() { _, err := m.Submit(t.Context(), req); worker <- err }()
			select {
			case <-admission:
			case <-time.After(30 * time.Second):
				t.Fatal("common admission boundary not reached")
			}
			if !journal.held {
				<-worker
				t.Fatal("common cache admission did not own actual descriptor")
			}
			waiting := &issue171AdmissionWaitContext{Context: t.Context(), wait: make(chan struct{})}
			deleter, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: func(ctx context.Context, id string, remove func() error) (bool, error) {
				waiting.armed.Store(true)
				return m.GuardStateDeletion(waiting, id, remove)
			}})
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct {
				result deletion.DeleteResult
				err    error
			}, 1)
			go func() {
				result, found, err := deleter.DeleteState(t.Context(), source, deletion.DeleteOptions{Force: true})
				if !found && err == nil {
					err = errors.New("real source missing")
				}
				done <- struct {
					result deletion.DeleteResult
					err    error
				}{result, err}
			}()
			select {
			case <-waiting.wait:
			case <-time.After(30 * time.Second):
				t.Fatal("losing removal did not wait for actual descriptor")
			}
			releaseOnce.Do(func() { close(release) })
			select {
			case <-event:
			case <-time.After(30 * time.Second):
				t.Fatal("admitted output did not reach independent event boundary")
			}
			removed := <-done
			if removed.err != nil || removed.result.Outcome != deletion.OutcomeBlocked {
				t.Fatal("removal bypassed real unfinished output", removed.err, removed.result)
			}
			finishOnce.Do(func() { close(finish) })
			if err := <-worker; err != nil {
				t.Fatal(err)
			}
			status, found = m.Get(journal.job)
			if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.StateID != source || len(sql.runs) != 1 {
				t.Fatal("winning cache admission failed or replayed SQL", status.Error, len(sql.runs))
			}
		})
	}
}
