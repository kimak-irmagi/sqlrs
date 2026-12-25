package prepare

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// Native traces are partitioned by exact admitted job; the existing single-job
// runtime's third-global-invocation assumption cannot describe interleaving.
// Allocation tracking still delegates to its real Docker fallback owner.
type issue171NativeInvocation struct {
	identity engineRuntime.StepCaptureIdentity
	database string
}
type issue171HandoffNativeRuntime struct {
	*mainPathNativeRuntime
	trace []issue171NativeInvocation
	after func(context.Context, engineRuntime.StepCaptureIdentity)
}

func (r *issue171HandoffNativeRuntime) InvokeTrackedLiquibaseStep(ctx context.Context, name, dir string, id engineRuntime.StepCaptureIdentity, args []string, limit int64) (engineRuntime.CompleteStepCapture, error) {
	var database string
	if err := r.db.QueryRowContext(ctx, "SELECT db_runtime_id FROM prepare_clones WHERE clone_id=(SELECT clone_id FROM prepare_liquibase_sessions WHERE session_id=?)", id.SessionID).Scan(&database); err != nil {
		return engineRuntime.CompleteStepCapture{}, err
	}
	r.trace = append(r.trace, issue171NativeInvocation{identity: id, database: database})
	capture, err := r.DockerRuntime.InvokeTrackedLiquibaseStep(ctx, name, dir, id, args, limit)
	if err == nil && capture.ExitCode == 0 && r.after != nil {
		r.after(ctx, id)
	}
	return capture, err
}

// B12 uses actual default normal producers, stock JVM calls and PostgreSQL
// contents. Temporary inventory is inspected before the fixture fallback; an
// opt-in infrastructure failure is a failure, never a successful native skip.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func TestIssue171B12HandoffNative(t *testing.T) {
	for _, cut := range []int{1, 2, 3} {
		t.Run(fmt.Sprintf("selected-step-%d", cut), func(t *testing.T) {
			f := newMainPathNativeFixture(t)
			r := &issue171HandoffNativeRuntime{mainPathNativeRuntime: f.rt}
			f.m.runtime = r
			f.m.now = func() time.Time { return time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC) }
			var original, donorJob, selected string
			var donorResult *Result
			calls, triggered := 0, false
			deletes, err := deletion.NewManager(deletion.Options{Store: f.st, Runtime: r, StateFS: f.fs, Access: f.access, StateStoreRoot: f.root, StateDeletionFence: f.m.GuardStateDeletion})
			if err != nil {
				t.Fatal(err)
			}
			r.after = func(ctx context.Context, id engineRuntime.StepCaptureIdentity) {
				if original == "" {
					original = id.JobID
				}
				if id.JobID != original {
					return
				}
				calls++
				if triggered || calls != cut {
					return
				}
				triggered = true
				// Prove that the original child really committed its own SQL before
				// selecting a different copy. It is not a fabricated cached success.
				owned := f.m.getRunner(original).getRuntime()
				connection, err := f.m.managedConnection(ctx, owned)
				if err != nil {
					t.Fatal(err)
				}
				mainPathAssertRows(t, ctx, managedDSN(owned.instance, connection.Password), cut, cut-1)
				accepted, err := f.m.Submit(ctx, f.req)
				if err != nil {
					t.Fatal("independent native donor admission", err)
				}
				donorJob = accepted.JobID
				status, found := f.m.Get(donorJob)
				if !found || status.Status != StatusSucceeded || status.Result == nil {
					t.Fatal("independent native donor incomplete", status.Error)
				}
				donorResult = status.Result
				mainPathAssertRows(t, ctx, status.Result.DSN, 3, 2)
				tasks, err := f.q.ListTasks(ctx, donorJob)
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
					t.Fatal("native donor has no complete checkpoints")
				}
				selected = states[cut-1]
				if cut < 3 {
					result, found, err := deletes.DeleteInstance(ctx, status.Result.InstanceID, deletion.DeleteOptions{})
					if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
						t.Fatal("native donor instance retirement", err)
					}
					for i := 2; i >= cut; i-- {
						result, found, err := deletes.DeleteState(ctx, states[i], deletion.DeleteOptions{})
						if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
							t.Fatal("native donor suffix retirement", i, err)
						}
					}
				}
			}
			accepted, err := f.m.Submit(f.ctx, f.req)
			if err != nil {
				t.Fatal(err)
			}
			status, found := f.m.Get(accepted.JobID)
			if !triggered || original != accepted.JobID || !found || status.Status != StatusSucceeded || status.Result == nil {
				t.Fatal("native cache handoff incomplete", status.Status, status.Error)
			}
			mainPathAssertRows(t, f.ctx, status.Result.DSN, 3, 2)
			if cut == 3 {
				mainPathAssertRows(t, f.ctx, donorResult.DSN, 3, 2)
			}
			originalTasks, donorCalls := map[string]bool{}, 0
			originalRunners := map[string]string{}
			for _, call := range r.trace {
				if call.identity.JobID == original {
					if originalTasks[call.identity.TaskID] {
						t.Fatal("native original SQL replayed", call.identity.TaskID)
					}
					originalTasks[call.identity.TaskID] = true
					if previous, found := originalRunners[call.identity.RunnerID]; found && previous != call.database {
						t.Fatal("same native runner changed its DB")
					}
					originalRunners[call.identity.RunnerID] = call.database
				} else if call.identity.JobID == donorJob {
					donorCalls++
				} else {
					t.Fatal("unexpected native execution owner")
				}
			}
			wantRunners := 2
			if cut == 3 {
				wantRunners = 1
			}
			if len(originalTasks) != 3 || donorCalls != 4-cut || len(originalRunners) != wantRunners {
				t.Fatal("wrong native invocation/session counts", len(originalTasks), donorCalls, len(originalRunners))
			}
			var taskID string
			var attempt int
			if err := f.rt.db.QueryRow("SELECT task_id,attempt_no FROM prepare_liquibase_cache_selections WHERE job_id=?", original).Scan(&taskID, &attempt); err != nil {
				t.Fatal(err)
			}
			h, found, err := f.q.LoadLiquibaseCacheSelectionHistory(f.ctx, original, taskID, attempt)
			if err != nil || !found || h.Selection.TargetStateID != selected || h.Selection.SelectedAt != "2026-12-14T00:00:00Z" || h.Selection.TransferredAt == nil || *h.Selection.TransferredAt != "2026-12-14T00:00:00Z" || h.Selection.ReleasedAt != nil || h.OriginalCloneCreatedAt != "2026-12-14T00:00:00Z" || h.OriginalInvocation.Record.Attempt.Resolution != "discarded_clone" || h.OriginalInvocation.Completion == nil || h.OriginalInvocation.Completion.ExitCode != 0 {
				t.Fatal("native handoff lost original exact authority", err)
			}
			if (cut == 3) != (h.SuccessorSession == nil) {
				t.Fatal("native final/suffix disposition differs")
			}
			if (cut == 3 && h.SuccessorCloneCreatedAt != "") || (cut < 3 && h.SuccessorCloneCreatedAt != "2026-12-14T00:00:00Z") {
				t.Fatal("native history lost independent successor clone creation time")
			}
			if h.SuccessorSession != nil && (h.SuccessorSession.StartID != selected || h.SuccessorSession.StartPosition != h.OriginalSession.CursorPosition+1 || h.SuccessorSession.RetiredAt == nil || h.SuccessorClone == nil || h.SuccessorClone.Phase != "released") {
				t.Fatal("native successor was duplicated or remains unfinished")
			}
			// Independently restore the chosen donor, then read its actual prefix.
			job, found, err := f.q.GetJob(f.ctx, original)
			if err != nil || !found {
				t.Fatal(err)
			}
			prepared, err := f.m.prepareFromJob(job)
			if err != nil {
				t.Fatal(err)
			}
			copy, problem := (&taskExecutor{m: f.m}).startManagedRuntime(f.ctx, original+"-native-prefix-proof", prepared, &TaskInput{Kind: "state", ID: selected})
			if problem != nil {
				t.Fatal("native selected prefix unavailable", problem.Code)
			}
			connection, err := f.m.managedConnection(f.ctx, copy)
			if err != nil {
				t.Fatal(err)
			}
			mainPathAssertRows(t, f.ctx, managedDSN(copy.instance, connection.Password), cut, cut-1)
			temporary := &jobRunner{}
			temporary.setRuntime(copy)
			if err := f.m.cleanupRuntime(f.ctx, temporary); err != nil {
				t.Fatal(err)
			}
			entry, found, err := f.st.GetState(f.ctx, selected)
			if err != nil || !found {
				t.Fatal("donor metadata disappeared", err)
			}
			dir, err := f.fs.StateDir(f.root, entry.ImageID, entry.StateID)
			if err != nil {
				t.Fatal(err)
			}
			if err := statefs.VerifyPublishedMarker(dir, "copy"); err != nil {
				t.Fatal(err)
			}
			instances, err := f.st.ListInstances(f.ctx, store.InstanceFilters{})
			if err != nil {
				t.Fatal(err)
			}
			wantInstances := 1
			if cut == 3 {
				wantInstances = 2
			}
			if len(instances) != wantInstances {
				t.Fatal("published native instances differ", len(instances))
			}
			live := map[string]bool{}
			for _, instance := range instances {
				if instance.RuntimeID == nil {
					t.Fatal("published instance lacks runtime")
				}
				live[*instance.RuntimeID] = true
			}
			for _, id := range f.rt.allocated {
				if !live[id] {
					if err := r.VerifyContainerAbsent(f.ctx, id); err != nil {
						t.Fatal("owned temporary native resource survived before fallback", id, err)
					}
				}
			}
			var retained int
			if err := f.rt.db.QueryRow("SELECT (SELECT count(*) FROM prepare_clones WHERE phase<>'released')+(SELECT count(*) FROM prepare_liquibase_sessions WHERE retired_at IS NULL)+(SELECT count(*) FROM prepare_liquibase_capture_slots)").Scan(&retained); err != nil || retained != 0 {
				t.Fatal("native handoff retained temporary owners", retained, err)
			}
			for _, instance := range instances {
				result, found, err := deletes.DeleteInstance(f.ctx, instance.InstanceID, deletion.DeleteOptions{})
				if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
					t.Fatal("native published instance cleanup failed", err)
				}
			}
		})
	}
}
