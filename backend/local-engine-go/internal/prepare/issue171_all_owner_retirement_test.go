package prepare

import (
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// B06 starts with an actual retired predecessor and a normally admitted,
// not-yet-materialized successor. Selected failure must stop new effects and
// retire every known owner before terminal completion. No never-started working
// attempt, runtime absence or RF02 history is manufactured for the prerequisite.
// Other B06 owner categories remain separate programme obligations.
// Requirements: issue171 delivery section 4B, B06/JF05/LC10.
func TestIssue171B06AllOwnerRetirement(t *testing.T) {
	t.Run("transferred-planned-successor", func(t *testing.T) {
		m, p, job, _, runtime := newIssue174Workflow(t)
		q := m.queue.(*queue.SQLiteStore)
		triggered, selected := false, 0
		var original queue.FinalizationSnapshot
		var selection queue.LiquibaseCacheSelection
		var successor string
		startsAtCut, callsAtCut := 0, 0
		runtime.afterInvoke = func(identity engineRuntime.StepCaptureIdentity) {
			if triggered || identity.JobID != job || identity.TaskID != "execute-1" {
				return
			}
			triggered = true
			donorJob := job + "-all-owner-donor"
			donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
			if result := runIssue174Workflow(t, m, donor, donorJob); result != preparecost.Succeeded {
				t.Fatal("normal all-owner donor failed", result)
			}
			status, found := m.Get(donorJob)
			if !found || status.Result == nil {
				t.Fatal("normal all-owner donor result missing")
			}
			d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
			if err != nil {
				t.Fatal(err)
			}
			removed, found, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
			if err != nil || !found || removed.Outcome != deletion.OutcomeDeleted {
				t.Fatal("lawful donor instance removal failed", found, err)
			}
			removed, found, err = d.DeleteState(t.Context(), status.Result.StateID, deletion.DeleteOptions{})
			if err != nil || !found || removed.Outcome != deletion.OutcomeDeleted {
				t.Fatal("lawful donor SQL3 removal failed", found, err)
			}
		}
		m.queue = &issue171RetiredHistoryObserver{SQLiteStore: q, job: job,
			before: func(queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, *queue.LiquibaseSessionLaunch, string) {
			},
			after: func(session queue.LiquibaseSessionRecord, invocation queue.LiquibaseInvocationRecord, next *queue.LiquibaseSessionLaunch, at string) {
				if next == nil || invocation.Attempt.TaskID != "execute-1" || next.FirstTaskID != "execute-2" {
					t.Fatal("real SQL1/SQL2/planned-SQL3 boundary missing")
				}
				history, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-1", 1)
				if err != nil || !found || history.OriginalSession.RetiredAt == nil || history.SuccessorSession == nil || history.SuccessorSession.RunnerID != "" || history.SuccessorSession.RunnerPhase != "planned" {
					t.Fatal("actual all-owner prerequisite absent", found, err)
				}
				selection, successor = history.Selection, next.Session.SessionID
				original, err = q.SelectLiquibaseJobFailure(t.Context(), job, finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "storage_unavailable", Message: "application storage failure"}}, at)
				if err != nil {
					t.Fatal("real all-owner failure selection rejected", err)
				}
				owners, err := q.LoadLiquibaseFailureOwners(t.Context(), original)
				if err != nil || len(owners.Sessions) != 2 {
					t.Fatal("complete selected owner inventory missing", len(owners.Sessions), err)
				}
				selected++
				startsAtCut, callsAtCut = runtime.starts, runtime.invocations
			},
		}
		if result := runIssue174Workflow(t, m, p, job); result != preparecost.Failed || !triggered || selected != 1 {
			t.Fatal("real all-owner ordering was not reached", result, selected)
		}
		if runtime.starts != startsAtCut || runtime.invocations != callsAtCut {
			t.Fatal("selected failure allocated or executed its planned successor", runtime.starts-startsAtCut, runtime.invocations-callsAtCut)
		}
		status, found := m.Get(job)
		if !found || status.Status != StatusFailed || status.Error == nil || status.Error.Code != "storage_unavailable" || status.Result != nil {
			t.Fatal("known all-owner failure did not finish its original outcome", status.Status, status.Error)
		}
		intent, found, err := q.LoadFinalization(t.Context(), job)
		if err != nil || !found || intent.Digest != original.Digest || intent.CanonicalJSON != original.CanonicalJSON || intent.CreatedAt != original.CreatedAt {
			t.Fatal("all-owner retirement changed original selected failure", found, err)
		}
		history, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-1", 1)
		if err != nil || !found || !reflect.DeepEqual(history.Selection, selection) || history.SuccessorSession == nil || history.SuccessorSession.SessionID != successor || history.SuccessorSession.RetiredAt == nil || history.OriginalInvocation.Completion == nil || history.OriginalInvocation.Completion.ExitCode != 0 {
			t.Fatal("all-owner retirement lost transfer history or invented a child result", found, err)
		}
		if len(runtime.databases) != 0 || len(runtime.containers) != 0 {
			t.Fatal("selected all-owner failure retained temporary runtime resources")
		}
	})
}
