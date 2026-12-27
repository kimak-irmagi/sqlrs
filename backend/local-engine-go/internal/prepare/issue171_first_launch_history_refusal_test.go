package prepare

import (
	"database/sql"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// RH02/RH04 observes the existing no-working-history reader through its actual
// first-launch consumer projection. SQL1 is genuinely published; SQL2 has an
// independent donor; cleanup/transfer retires the predecessor and admits a
// still-unmaterialized SQL3 successor. This does not isolate the retired-row
// predicate alone or invent the unavailable closed RF02 history.
// Requirements: issue171 delivery section 4B, B11/RH02-RH04/NS04.
func TestIssue171B11FirstLaunchHistoryRefusal(t *testing.T) {
	m, p, job, db, runtime := newIssue174Workflow(t)
	q := m.queue.(*queue.SQLiteStore)
	var file string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
		t.Fatal(err)
	}
	triggered, observed := false, 0
	runtime.afterInvoke = func(identity engineRuntime.StepCaptureIdentity) {
		if triggered || identity.JobID != job || identity.TaskID != "execute-1" {
			return
		}
		triggered = true
		donorJob := job + "-first-launch-history-donor"
		donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
		if outcome := runIssue174Workflow(t, m, donor, donorJob); outcome != preparecost.Succeeded {
			t.Fatal("normal independent donor failed", outcome)
		}
		status, found := m.Get(donorJob)
		if !found || status.Result == nil {
			t.Fatal("normal donor result missing")
		}
		d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
		if err != nil {
			t.Fatal(err)
		}
		removed, found, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
		if err != nil || !found || removed.Outcome != deletion.OutcomeDeleted {
			t.Fatal("lawful donor instance retirement failed", found, err)
		}
		removed, found, err = d.DeleteState(t.Context(), status.Result.StateID, deletion.DeleteOptions{})
		if err != nil || !found || removed.Outcome != deletion.OutcomeDeleted {
			t.Fatal("lawful donor SQL3 retirement failed", found, err)
		}
	}
	m.queue = &issue171RetiredHistoryObserver{SQLiteStore: q, job: job,
		before: func(queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, *queue.LiquibaseSessionLaunch, string) {
		},
		after: func(session queue.LiquibaseSessionRecord, invocation queue.LiquibaseInvocationRecord, next *queue.LiquibaseSessionLaunch, at string) {
			observed++
			history, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-1", 1)
			if err != nil || !found || history.OriginalSession.RetiredAt == nil || history.OriginalSession.CursorPosition != 2 || history.SuccessorSession == nil || history.SuccessorSession.RunnerPhase != "planned" || history.SuccessorSession.RunnerID != "" || history.SuccessorTaskID != "execute-2" || next == nil {
				t.Fatal("real retired predecessor/planned successor prerequisite absent", found, err)
			}
			before := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
			starts, calls := runtime.starts, runtime.invocations
			for reopen := 0; reopen < 3; reopen++ {
				reader := q
				var peer *sql.DB
				if reopen > 0 {
					peer, err = sql.Open("sqlite", file)
					if err != nil {
						t.Fatal(err)
					}
					reader, err = queue.New(peer)
					if err != nil {
						_ = peer.Close()
						t.Fatal(err)
					}
				}
				point, eligible, err := reader.LoadLiquibaseFirstLaunch(t.Context(), job)
				retained, present, readErr := reader.LoadLiquibaseCacheSelectionHistory(t.Context(), job, invocation.Attempt.TaskID, 1)
				if peer != nil {
					if err := peer.Close(); err != nil {
						t.Fatal(err)
					}
				}
				if err != nil || eligible || !reflect.DeepEqual(point, queue.LiquibaseFirstLaunch{}) || readErr != nil || !present || !reflect.DeepEqual(retained, history) {
					t.Fatal("working history was classified as a new first launch", eligible, err, readErr)
				}
				if !reflect.DeepEqual(before, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) || runtime.starts != starts || runtime.invocations != calls {
					t.Fatal("first-launch refusal changed journal, owners or SQL")
				}
			}
		},
	}
	if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded || !triggered || observed != 1 {
		t.Fatal("real history-refusal chain incomplete", outcome, observed)
	}
}
