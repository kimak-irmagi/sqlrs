package prepare

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// B03 / CS05. Observe the actual stop and selection boundaries while leaving
// selection, disposal and task publication to the SQLite writers.
type issue171SelectionOrder struct {
	*queue.SQLiteStore
	job         string
	onStopped   func()
	onSelection func()
}

func (q *issue171SelectionOrder) ReadLiquibaseSession(ctx context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	s, found, err := q.SQLiteStore.ReadLiquibaseSession(ctx, id)
	if err == nil && found && s.JobID == q.job && s.RunnerPhase == "stopped" && q.onStopped != nil {
		observe := q.onStopped
		q.onStopped = nil
		observe()
	}
	return s, found, err
}

func (q *issue171SelectionOrder) SelectLiquibaseCacheTarget(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target, dir, kind, at string) (queue.LiquibaseCacheSelection, error) {
	if s.JobID == q.job && q.onSelection != nil {
		q.onSelection()
	}
	return q.SQLiteStore.SelectLiquibaseCacheTarget(ctx, s, i, target, dir, kind, at)
}

// Retire the donor instance before racing the final leaf. Otherwise its
// reference could hide a missing selection pin. See issue171 delivery В§4B.
func TestIssue171B03SelectionVersusDeletion(t *testing.T) {
	for _, mode := range []string{"deletion", "eviction"} {
		t.Run(mode, func(t *testing.T) {
			for _, order := range []string{"selection-first", "deletion-first"} {
				t.Run(order, func(t *testing.T) {
					m, p, job, db, r := newIssue174Workflow(t)
					journal := &issue171SelectionOrder{SQLiteStore: m.queue.(*queue.SQLiteStore), job: job}
					m.queue = journal
					waiting := &issue171AdmissionWaitContext{Context: t.Context(), wait: make(chan struct{})}
					d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: func(ctx context.Context, id string, remove func() error) (bool, error) {
						if order == "selection-first" {
							waiting.armed.Store(true)
							return m.GuardStateDeletion(waiting, id, remove)
						}
						return m.GuardStateDeletion(ctx, id, remove)
					}})
					if err != nil {
						t.Fatal(err)
					}
					var target string
					var removed, contended bool
					done := make(chan error, 1)
					attempt := func(want string) error {
						if mode == "eviction" {
							// Use the ordinary locked capacity scan. The donor is the only leaf.
							waiting.armed.Store(true)
							return withEvictLock(waiting, m.stateStoreRoot, func() error {
								summary, err := m.runEviction(waiting, capacitySettings{}, 1, 0)
								if err != nil {
									return err
								}
								_, exists, err := m.store.GetState(waiting, target)
								if err != nil {
									return err
								}
								if want == deletion.OutcomeDeleted {
									if exists || summary.EvictedCount != 1 {
										return errors.New("unselected donor not evicted")
									}
								} else if !exists || summary.EvictedCount != 0 {
									return errors.New("pinned donor evicted")
								}
								return nil
							})
						}
						result, found, err := d.DeleteState(t.Context(), target, deletion.DeleteOptions{})
						if err != nil {
							return err
						}
						if !found || result.Outcome != want {
							return errors.New("unexpected donor deletion outcome: " + result.Outcome)
						}
						return nil
					}
					r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
						if id.JobID != job || id.TaskID != "execute-2" || target != "" {
							return
						}
						donor := job + "-order"
						request := admitIssue174WorkflowAgain(t, m, p, donor, "prepare")
						if runIssue174Workflow(t, m, request, donor) != preparecost.Succeeded {
							t.Fatal("donor failed")
						}
						status, found := m.Get(donor)
						if !found || status.Result == nil {
							t.Fatal("missing donor")
						}
						target = status.Result.StateID
						if result, ok, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{}); err != nil || !ok || result.Outcome != deletion.OutcomeDeleted {
							t.Fatal("donor instance retirement", err)
						}
						if order == "deletion-first" {
							journal.onStopped = func() {
								if err := attempt(deletion.OutcomeDeleted); err != nil {
									t.Fatal(err)
								}
								removed = true
							}
						} else {
							journal.onSelection = func() {
								go func() { done <- attempt(deletion.OutcomeBlocked) }()
								select {
								case <-waiting.wait:
									contended = true
								case err := <-done:
									t.Fatal("deletion did not wait for selection", err)
								case <-time.After(10 * time.Second):
									t.Fatal("missing descriptor contention")
								}
							}
						}
					}
					outcome := runIssue174Workflow(t, m, p, job)
					status, found := m.Get(job)
					if !found || target == "" || r.invocations != 4 {
						t.Fatal("lost donor or repeated SQL", r.invocations)
					}
					var choices, hits int
					if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_cache_selections WHERE job_id=?", job).Scan(&choices); err != nil {
						t.Fatal(err)
					}
					if err := db.QueryRow("SELECT count(*) FROM prepare_tasks WHERE job_id=? AND task_id='execute-2' AND status='succeeded' AND cached=1", job).Scan(&hits); err != nil {
						t.Fatal(err)
					}
					if order == "deletion-first" {
						if !removed || choices != 0 || hits != 0 || outcome != preparecost.Failed || status.Status != "recovery_required" || status.Result != nil {
							t.Fatal("lost donor granted admission", removed, choices, hits, status.Status)
						}
						return
					}
					if !contended {
						t.Fatal("selection boundary not reached")
					}
					if err := <-done; err != nil {
						t.Fatal(err)
					}
					if choices != 1 || hits != 1 || outcome != preparecost.Succeeded || status.Result == nil || status.Result.StateID != target {
						t.Fatal("selection did not protect donor", choices, hits, status.Error)
					}
				})
			}
		})
	}
}
