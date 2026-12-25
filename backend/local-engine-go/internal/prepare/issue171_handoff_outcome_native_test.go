package prepare

import (
	"context"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/store"
)

// B12 / JF12. The second job retains its live instance throughout retirement.
// Interrupt only after real commits. No SQL or runtime result is synthesized.
func TestIssue171B12HandoffOutcomeNative(t *testing.T) {
	for _, cut := range []string{"failure-before-transfer/disposal", "transfer-before-failure", "cancellation-before-transfer/selection"} {
		t.Run(cut, func(t *testing.T) {
			f := newMainPathNativeFixture(t)
			r := &issue171HandoffNativeRuntime{mainPathNativeRuntime: f.rt}
			f.m.runtime = r
			var job, donor, first string
			var result *Result
			var saved queue.FinalizationSnapshot
			observed := 0
			failure := &issue171FailureOrder{SQLiteStore: f.q, cut: cut, selectFailure: func() {
				var err error
				saved, err = f.q.SelectLiquibaseJobFailure(f.ctx, job, finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "storage_unavailable", Message: "application storage failure"}}, f.m.normalTimestamp())
				if err != nil {
					t.Fatal(err)
				}
				observed++
			}}
			cancel := &issue171CancellationOrder{SQLiteStore: f.q, cut: cut, arrive: func() {
				_, found, accepted, err := f.m.Cancel(job)
				if err != nil || !found || !accepted {
					t.Fatal("cancellation refused", err)
				}
				observed++
			}}
			code := "storage_unavailable"
			f.m.queue = failure
			if cut == "cancellation-before-transfer/selection" {
				f.m.queue = cancel
				code = "cancelled"
			}
			r.after = func(ctx context.Context, id engineRuntime.StepCaptureIdentity) {
				if job != "" {
					return
				}
				job = id.JobID
				failure.job, cancel.job = job, job
				owned := f.m.getRunner(job).getRuntime()
				connection, err := f.m.managedConnection(ctx, owned)
				if err != nil {
					t.Fatal(err)
				}
				mainPathAssertRows(t, ctx, managedDSN(owned.instance, connection.Password), 1, 0)
				other, err := f.m.Submit(ctx, f.req)
				if err != nil {
					t.Fatal(err)
				}
				donor = other.JobID
				status, ok := f.m.Get(donor)
				if !ok || status.Result == nil || status.Status != StatusSucceeded {
					t.Fatal("donor", status.Error)
				}
				result = status.Result
				mainPathAssertRows(t, ctx, result.DSN, 3, 2)
				tasks, err := f.q.ListTasks(ctx, donor)
				if err != nil {
					t.Fatal(err)
				}
				for _, task := range tasks {
					if task.Type == "state_execute" {
						first = *task.OutputStateID
						break
					}
				}
			}
			accepted, err := f.m.Submit(f.ctx, f.req)
			if err != nil {
				t.Fatal(err)
			}
			status, ok := f.m.Get(job)
			if !ok || job != accepted.JobID || observed != 1 || status.Status != StatusFailed || status.Result != nil || status.Error == nil || status.Error.Code != code {
				t.Fatal("terminal outcome", observed, status.Status, status.Error)
			}
			final, found, err := f.q.LoadFinalization(f.ctx, job)
			if err != nil || !found || code != "cancelled" && (final.Digest != saved.Digest || final.CreatedAt != saved.CreatedAt || final.CanonicalJSON != saved.CanonicalJSON) {
				t.Fatal("lost original outcome", err)
			}
			if len(r.trace) != 4 || r.trace[0].identity.JobID != job {
				t.Fatal("unexpected SQL count", len(r.trace))
			}
			for _, call := range r.trace[1:] {
				if call.identity.JobID != donor || call.database == r.trace[0].database {
					t.Fatal("replayed SQL or shared DB")
				}
			}
			id := r.trace[0].identity
			h, found, err := f.q.LoadLiquibaseCacheSelectionHistory(f.ctx, job, id.TaskID, 1)
			if err != nil || !found || first == "" || h.Selection.TargetStateID != first || h.OriginalSession.SessionID != id.SessionID || h.OriginalInvocation.Completion == nil || h.OriginalInvocation.Completion.ExitCode != 0 {
				t.Fatal("lost actual child or target", err)
			}
			transferred := cut == "transfer-before-failure"
			if (h.Selection.TransferredAt != nil) != transferred || (h.Selection.ReleasedAt != nil) == transferred || (h.SuccessorSession != nil) != transferred {
				t.Fatal("incorrect disposition")
			}
			if transferred && (h.SuccessorSession.StartID != first || h.SuccessorSession.RetiredAt == nil || h.SuccessorClone == nil || h.SuccessorClone.Phase != "released") {
				t.Fatal("planned successor still owned")
			}
			mainPathAssertRows(t, f.ctx, result.DSN, 3, 2)
			instances, err := f.st.ListInstances(f.ctx, store.InstanceFilters{})
			if err != nil || len(instances) != 1 || instances[0].InstanceID != result.InstanceID || instances[0].RuntimeID == nil {
				t.Fatal("donor ownership changed", err)
			}
			for _, runtimeID := range f.rt.allocated {
				if runtimeID != *instances[0].RuntimeID {
					if err := r.VerifyContainerAbsent(f.ctx, runtimeID); err != nil {
						t.Fatal("temporary container survived", err)
					}
				}
			}
			var retained int
			if err := r.db.QueryRow("SELECT (SELECT count(*) FROM prepare_clones WHERE phase<>'released')+(SELECT count(*) FROM prepare_liquibase_sessions WHERE retired_at IS NULL)+(SELECT count(*) FROM prepare_liquibase_capture_slots)").Scan(&retained); err != nil || retained != 0 {
				t.Fatal("temporary owners", retained, err)
			}
			d, err := deletion.NewManager(deletion.Options{Store: f.st, Runtime: r, StateFS: f.fs, Access: f.access, StateStoreRoot: f.root, StateDeletionFence: f.m.GuardStateDeletion})
			if err != nil {
				t.Fatal(err)
			}
			if res, found, err := d.DeleteInstance(f.ctx, result.InstanceID, deletion.DeleteOptions{}); err != nil || !found || res.Outcome != deletion.OutcomeDeleted {
				t.Fatal("donor cleanup", err)
			}
		})
	}
}
