package prepare

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
)

// B03 connects two real normal producers at an explicit child-observation cut.
// Runtime/access observers do not claim native SQL. Every plan, binding, seal,
// state, selection, disposal and finalization is written by production code.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func TestIssue171B03SelectionRemovalOrder(t *testing.T) {
	for _, variant := range []string{"normal-final", "normal-suffix", "normal-middle"} {
		t.Run(variant, func(t *testing.T) {
			m, p, job, db, r := newIssue174Workflow(t)
			gate := &issue171GateCheckingRuntime{issue174WorkflowRuntime: r, t: t, root: m.stateStoreRoot, checks: map[string]int{}}
			m.runtime = gate
			donorJob := job + "-independent-donor"
			originalCalls, triggered := 0, false
			r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
				if id.JobID != job {
					return
				}
				originalCalls++
				cut := 3
				if variant == "normal-suffix" {
					cut = 1
				}
				if variant == "normal-middle" {
					cut = 2
				}
				if triggered || originalCalls != cut {
					return
				}
				triggered = true
				donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
				if outcome := runIssue174Workflow(t, m, donor, donorJob); outcome != preparecost.Succeeded {
					status, _ := m.Get(donorJob)
					t.Fatal("independent normal donor failed", outcome, status.Error)
				}
				status, found := m.Get(donorJob)
				if !found || status.Result == nil {
					t.Fatal("independent donor has no committed result")
				}
				if variant != "normal-final" {
					// Retain only the first real prefix through lawful public deletion.
					// The original pending task cannot masquerade as a published pin.
					d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
					if err != nil {
						t.Fatal(err)
					}
					result, found, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
					if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
						t.Fatal("donor instance retirement failed", err)
					}
					tasks, err := m.queue.ListTasks(t.Context(), donorJob)
					if err != nil {
						t.Fatal(err)
					}
					var states []string
					for _, task := range tasks {
						if task.Type == "state_execute" {
							states = append(states, *task.OutputStateID)
						}
					}
					if len(states) != 3 {
						t.Fatal("donor lacks three real checkpoints")
					}
					lastKept := 0
					if variant == "normal-middle" {
						lastKept = 1
					}
					for i := 2; i > lastKept; i-- {
						result, found, err := d.DeleteState(t.Context(), states[i], deletion.DeleteOptions{})
						if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
							t.Fatal("donor suffix deletion failed", i, err)
						}
					}
				}
			}
			outcome := runIssue174Workflow(t, m, p, job)
			status, found := m.Get(job)
			if !triggered || outcome != preparecost.Succeeded || !found || status.Status != StatusSucceeded || status.Result == nil {
				t.Fatal("normal selected-cache handoff failed", triggered, outcome, status.Error)
			}
			var cached, sessions, discarded, live int
			for query, dest := range map[string]*int{
				"SELECT count(*) FROM prepare_tasks WHERE job_id=? AND type='state_execute' AND status='succeeded' AND cached=1": &cached,
				"SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=?":                                                 &sessions,
				"SELECT count(*) FROM prepare_step_attempts WHERE job_id=? AND resolution='discarded_clone'":                     &discarded,
				"SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=? AND retired_at IS NULL":                          &live,
			} {
				if err := db.QueryRow(query, job).Scan(dest); err != nil {
					t.Fatal(err)
				}
			}
			wantSessions, wantInvocations, wantDatabases := 1, 4, 2
			if variant == "normal-suffix" {
				wantSessions, wantInvocations, wantDatabases = 2, 6, 1
			}
			if variant == "normal-middle" {
				wantSessions, wantInvocations, wantDatabases = 2, 5, 1
			}
			if cached != 1 || sessions != wantSessions || discarded != 1 || live != 0 || r.invocations != wantInvocations || len(r.databases) != wantDatabases || len(r.containers) != 0 {
				t.Fatal("handoff replayed SQL, lost cached authority or leaked working resources", cached, sessions, discarded, live, r.invocations, len(r.databases), len(r.containers))
			}
			for _, operation := range []string{"database-stop", "parent-remove", "absence"} {
				if gate.checks[operation] == 0 {
					t.Fatal("normal cleanup did not reach independent gate probe", operation)
				}
			}
			q := m.queue.(*queue.SQLiteStore)
			var taskID string
			var attempt int
			if err := db.QueryRow("SELECT task_id,attempt_no FROM prepare_liquibase_cache_selections WHERE job_id=?", job).Scan(&taskID, &attempt); err != nil {
				t.Fatal(err)
			}
			h, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, taskID, attempt)
			if err != nil || !found || h.Selection.TransferredAt == nil || h.Selection.ReleasedAt != nil || h.OriginalInvocation.Record.Attempt.Resolution != "discarded_clone" {
				t.Fatal("normal handoff lacks legitimate retained history", err)
			}
			if variant != "normal-final" && (h.SuccessorSession == nil || h.SuccessorSession.CursorPosition <= h.SuccessorSession.StartPosition) {
				t.Fatal("normal suffix did not advance its one saved successor")
			}
			entry, found, err := m.store.GetState(t.Context(), h.Selection.TargetStateID)
			if err != nil || !found {
				t.Fatal("selected donor disappeared", err)
			}
			dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, entry.StateID)
			if err != nil {
				t.Fatal(err)
			}
			if err := statefs.VerifyPublishedMarker(dir, "copy"); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
			if err != nil || string(data) != "owned baseline\n" {
				t.Fatal("handoff changed independent donor bytes", err)
			}
		})
	}
}

// Every relevant native boundary proves the actual descriptor is available.
// The same goroutine would time out if the worker called it while owning the
// gate; no sleep or inferred flag is used as evidence of gate separation.
type issue171GateCheckingRuntime struct {
	*issue174WorkflowRuntime
	t      *testing.T
	root   string
	checks map[string]int
}

func (r *issue171GateCheckingRuntime) check(ctx context.Context, operation string) error {
	probe, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	entered := false
	err := withEvictLock(probe, r.root, func() error { entered = true; return nil })
	if err != nil || !entered {
		r.t.Fatalf("native %s ran while eviction descriptor unavailable: %v", operation, err)
	}
	r.checks[operation]++
	return nil
}

func (r *issue171GateCheckingRuntime) Stop(ctx context.Context, id string) error {
	if err := r.check(ctx, "database-stop"); err != nil {
		return err
	}
	return r.issue174WorkflowRuntime.Stop(ctx, id)
}
func (r *issue171GateCheckingRuntime) RemoveStoppedContainer(ctx context.Context, id string) error {
	if err := r.check(ctx, "parent-remove"); err != nil {
		return err
	}
	return r.issue174WorkflowRuntime.RemoveStoppedContainer(ctx, id)
}
func (r *issue171GateCheckingRuntime) VerifyContainerAbsent(ctx context.Context, id string) error {
	if err := r.check(ctx, "absence"); err != nil {
		return err
	}
	return r.issue174WorkflowRuntime.VerifyContainerAbsent(ctx, id)
}
