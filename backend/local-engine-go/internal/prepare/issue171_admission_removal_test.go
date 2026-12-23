package prepare

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

// A04's cached LB source uses the real shared descriptor in both winner orders.
// A held final status boundary is distinct from a stale plan/preflight hit.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func TestIssue171A04AdmissionRemovalOrders(t *testing.T) {
	for _, order := range []string{"admission-first", "removal-first"} {
		t.Run("lb-source/"+order, func(t *testing.T) {
			m, p, job, db, r := newIssue174FreshWorkflow(t)
			base := m.queue.(*queue.SQLiteStore)
			cold, err := base.ListTasks(t.Context(), "issue174-workflow")
			if err != nil {
				t.Fatal(err)
			}
			var target string
			for _, task := range cold {
				if task.Type == "state_execute" {
					target = *task.OutputStateID
					break
				}
			}
			if target == "" {
				t.Fatal("normal prerequisite has no retained first source")
			}
			admission := make(chan struct{})
			release := make(chan struct{})
			journal := &issue171AdmissionJournal{SQLiteStore: base, job: job, task: "execute-0"}
			m.queue = journal
			if order == "admission-first" {
				journal.beforeSuccess = func() error {
					probe, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
					defer cancel()
					err := withEvictLock(probe, m.stateStoreRoot, func() error { return nil })
					journal.held = errors.Is(err, context.DeadlineExceeded)
					close(admission)
					if !journal.held {
						return errors.New("cached source success bypassed eviction exclusion")
					}
					<-release
					return nil
				}
			}
			deletes := func(fence func(context.Context, string, func() error) (bool, error)) *deletion.Manager {
				d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: fence})
				if err != nil {
					t.Fatal(err)
				}
				return d
			}
			if order == "removal-first" {
				journal.afterBind = func() {
					result, found, err := deletes(m.GuardStateDeletion).DeleteState(t.Context(), target, deletion.DeleteOptions{Recurse: true, Force: true})
					if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
						t.Fatal("lawful removal did not win before source admission", err, result)
					}
				}
				outcome := runIssue174Workflow(t, m, p, job)
				var succeeded int
				if err := db.QueryRow("SELECT count(*) FROM prepare_tasks WHERE job_id=? AND type='state_execute' AND status='succeeded'", job).Scan(&succeeded); err != nil {
					t.Fatal(err)
				}
				if outcome != preparecost.Failed || succeeded != 0 || r.invocations != 3 {
					t.Fatal("lost source became a succeeded hit or dispatched SQL", outcome, succeeded, r.invocations)
				}
				return
			}
			worker := make(chan preparecost.Outcome, 1)
			go func() { worker <- runIssue174Workflow(t, m, p, job) }()
			select {
			case <-admission:
			case <-time.After(30 * time.Second):
				t.Fatal("normal source admission boundary not reached")
			}
			if !journal.held {
				t.Fatal("cached source success does not own the actual eviction descriptor")
			}
			waiting := &issue171AdmissionWaitContext{Context: t.Context(), wait: make(chan struct{})}
			deletionResult := make(chan deletion.DeleteResult, 1)
			deleteError := make(chan error, 1)
			d := deletes(func(ctx context.Context, id string, remove func() error) (bool, error) {
				waiting.armed.Store(true)
				return m.GuardStateDeletion(waiting, id, remove)
			})
			go func() {
				result, found, err := d.DeleteState(t.Context(), target, deletion.DeleteOptions{Recurse: true, Force: true})
				if !found && err == nil {
					err = errors.New("retained source missing")
				}
				deletionResult <- result
				deleteError <- err
			}()
			select {
			case <-waiting.wait:
			case <-time.After(30 * time.Second):
				t.Fatal("losing removal did not reach actual descriptor wait")
			}
			close(release)
			if err := <-deleteError; err != nil {
				t.Fatal(err)
			}
			result := <-deletionResult
			if result.Outcome != deletion.OutcomeBlocked {
				t.Fatal("removal erased an admitted active output", result)
			}
			if outcome := <-worker; outcome != preparecost.Succeeded {
				status, _ := m.Get(job)
				t.Fatal("winning normal admission failed", outcome, status.Error)
			}
		})
	}
}

// Observation wraps only the exact existing final admission/step binding.
type issue171AdmissionJournal struct {
	*queue.SQLiteStore
	job, task     string
	beforeSuccess func() error
	afterBind     func()
	held          bool
}

func (q *issue171AdmissionJournal) UpdateTask(ctx context.Context, job, task string, u queue.TaskUpdate) error {
	if job == q.job && task == q.task && u.Status != nil && *u.Status == StatusSucceeded && q.beforeSuccess != nil {
		callback := q.beforeSuccess
		q.beforeSuccess = nil
		if err := callback(); err != nil {
			return err
		}
	}
	return q.SQLiteStore.UpdateTask(ctx, job, task, u)
}
func (q *issue171AdmissionJournal) BindStep(ctx context.Context, job, task string, b queue.ExecutionBinding, at string) error {
	if err := q.SQLiteStore.BindStep(ctx, job, task, b, at); err != nil {
		return err
	}
	if job == q.job && task == q.task && q.afterBind != nil {
		callback := q.afterBind
		q.afterBind = nil
		callback()
	}
	return nil
}

// Arming occurs at the actual deletion fence entry, after projection SQL. Its
// first Done observation while admission owns the descriptor proves lock wait.
type issue171AdmissionWaitContext struct {
	context.Context
	armed atomic.Bool
	once  sync.Once
	wait  chan struct{}
}

func (c *issue171AdmissionWaitContext) Done() <-chan struct{} {
	if c.armed.Load() {
		c.once.Do(func() { close(c.wait) })
	}
	return c.Context.Done()
}
