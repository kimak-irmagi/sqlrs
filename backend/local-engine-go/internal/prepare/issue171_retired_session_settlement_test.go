package prepare

import (
	"context"
	"database/sql"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

type issue171RetiredSettlementObserver struct {
	*queue.SQLiteStore
	job    string
	commit func(context.Context, queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, string, *queue.LiquibaseSessionLaunch, string, string, queue.LiquibaseSessionAbsenceVerifier, string) error
}

func (q *issue171RetiredSettlementObserver) CommitLiquibaseSessionCacheSupersession(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target string, next *queue.LiquibaseSessionLaunch, dir, kind string, verifier queue.LiquibaseSessionAbsenceVerifier, at string) error {
	if s.JobID == q.job {
		return q.commit(ctx, s, i, target, next, dir, kind, verifier, at)
	}
	return q.SQLiteStore.CommitLiquibaseSessionCacheSupersession(ctx, s, i, target, next, dir, kind, verifier, at)
}

// RH05/RH06 start after real SQL1 publication and physical SQL2-session cleanup.
// The existing real SQLite driver seam rejects COMMIT before effect or loses
// its reply after effect. Independent connections observe rollback/commit and
// retry the same literal payload. No native/process-death claim is made.
// Requirements: issue171 delivery section 4B and test programme B11.
func TestIssue171B11RetiredSessionSettlement(t *testing.T) {
	for _, variant := range []string{"cleanup-then-rejected-commit", "handoff-committed-reply-lost"} {
		t.Run(variant, func(t *testing.T) {
			m, p, job, db, runtime := newIssue174Workflow(t)
			truth := m.queue.(*queue.SQLiteStore)
			var file string
			if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
				t.Fatal(err)
			}
			fault := &publicationBoundaryFault{kind: "commit-before", afterSQL: "UPDATE prepare_liquibase_cache_selections SET transferred_at="}
			lost := variant == "handoff-committed-reply-lost"
			if lost {
				fault.kind = "commit-after"
			}
			writerDB := openPublicationBoundaryStore(file, fault)
			t.Cleanup(func() { _ = writerDB.Close() })
			writer, err := queue.New(writerDB)
			if err != nil {
				t.Fatal(err)
			}
			triggered, observed, committed := false, 0, false
			calls := map[string]int{}
			runtime.afterInvoke = func(identity engineRuntime.StepCaptureIdentity) {
				if identity.JobID != job {
					return
				}
				calls[identity.TaskID]++
				if triggered || identity.TaskID != "execute-1" {
					return
				}
				triggered = true
				donorJob := job + "-settlement-donor"
				donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
				if outcome := runIssue174Workflow(t, m, donor, donorJob); outcome != preparecost.Succeeded {
					t.Fatal("normal donor failed", outcome)
				}
				status, found := m.Get(donorJob)
				if !found || status.Result == nil {
					t.Fatal("normal donor result missing")
				}
				d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
				if err != nil {
					t.Fatal(err)
				}
				result, found, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
				if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
					t.Fatal("normal donor instance retirement failed", err)
				}
				result, found, err = d.DeleteState(t.Context(), status.Result.StateID, deletion.DeleteOptions{})
				if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
					t.Fatal("normal donor SQL3 retirement failed", err)
				}
			}
			m.queue = &issue171RetiredSettlementObserver{SQLiteStore: truth, job: job, commit: func(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target string, next *queue.LiquibaseSessionLaunch, dir, kind string, verifier queue.LiquibaseSessionAbsenceVerifier, at string) error {
				observed++
				if next == nil || i.Attempt.TaskID != "execute-1" || next.FirstTaskID != "execute-2" || s.CursorPosition != 2 {
					t.Fatal("actual SQL1/SQL2/SQL3 boundary missing")
				}
				before, found, err := truth.LoadLiquibaseCacheSelectionHistory(ctx, job, i.Attempt.TaskID, 1)
				if err != nil || !found || before.Disposal == nil || before.Disposal.DBAbsentAt == nil || before.Disposal.RunnerAbsentAt == nil || before.Selection.TransferredAt != nil {
					t.Fatal("real cleanup did not precede injected COMMIT", found, err)
				}
				inventory := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
				fault.afterCommit = func() {
					actual, found, err := truth.LoadLiquibaseCacheSelectionHistory(ctx, job, i.Attempt.TaskID, 1)
					if err != nil || !found || actual.Selection.TransferredAt == nil || *actual.Selection.TransferredAt != at || actual.SuccessorSession == nil || actual.SuccessorSession.SessionID != next.Session.SessionID {
						t.Fatal("independent observation did not prove real commit", found, err)
					}
					committed = true
				}
				fault.enabled = true
				err = writer.CommitLiquibaseSessionCacheSupersession(ctx, s, i, target, next, dir, kind, verifier, at)
				fault.enabled = false
				if !fault.fired || (err == nil) != lost || committed != lost {
					t.Fatal("named COMMIT boundary was not reached or settled", err, fault.fired, committed)
				}
				actual, found, err := truth.LoadLiquibaseCacheSelectionHistory(ctx, job, i.Attempt.TaskID, 1)
				if err != nil || !found {
					t.Fatal("actual handoff outcome unreadable", found, err)
				}
				if !lost && (!reflect.DeepEqual(before, actual) || !reflect.DeepEqual(inventory, issue174ManagerInventory(t, issue174ManagerPeer(t, db)))) {
					t.Fatal("rejected COMMIT changed authority or prior cleanup evidence")
				}
				if held, err := truth.IsStatePinnedForPrepare(ctx, target); err != nil || !held {
					t.Fatal("commit boundary lost independent target protection", held, err)
				}
				invocations := runtime.invocations
				for reopen := 0; reopen < 2; reopen++ {
					peer, err := sql.Open("sqlite", file)
					if err != nil {
						t.Fatal(err)
					}
					q, err := queue.New(peer)
					if err != nil {
						_ = peer.Close()
						t.Fatal(err)
					}
					baseline := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
					err = q.CommitLiquibaseSessionCacheSupersession(ctx, s, i, target, next, dir, kind, verifier, at)
					got, found, readErr := q.LoadLiquibaseCacheSelectionHistory(ctx, job, i.Attempt.TaskID, 1)
					if closeErr := peer.Close(); closeErr != nil {
						t.Fatal(closeErr)
					}
					if err != nil || readErr != nil || !found || got.Selection.TransferredAt == nil || *got.Selection.TransferredAt != at || got.SuccessorSession == nil || got.SuccessorSession.SessionID != next.Session.SessionID || got.SuccessorSession.RunnerID != "" || got.SuccessorSession.RunnerPhase != "planned" {
						t.Fatal("fresh exact retry changed successor or first transfer", err, readErr)
					}
					if (lost || reopen > 0) && !reflect.DeepEqual(baseline, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
						t.Fatal("committed retry rewrote the journal")
					}
					if reopen == 0 {
						actual = got
					} else if !reflect.DeepEqual(actual, got) {
						t.Fatal("second reopen changed full handoff tuple")
					}
				}
				if runtime.invocations != invocations {
					t.Fatal("queue retry replayed SQL")
				}
				return nil
			}}
			if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded || !triggered || observed != 1 {
				t.Fatal("normal settlement chain did not complete", outcome, observed)
			}
			if !reflect.DeepEqual(calls, map[string]int{"execute-0": 1, "execute-1": 1, "execute-2": 1}) {
				t.Fatal("settlement replayed original SQL", calls)
			}
		})
	}
}
