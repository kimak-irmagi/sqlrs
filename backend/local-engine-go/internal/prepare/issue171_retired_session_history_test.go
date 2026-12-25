package prepare

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// The observer surrounds the actual handoff transaction. It neither supplies
// runtime absence nor edits owner rows. Its callback runs before the ordinary
// worker can materialize the newly admitted successor.
type issue171RetiredHistoryObserver struct {
	*queue.SQLiteStore
	job    string
	before func(queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, *queue.LiquibaseSessionLaunch, string)
	after  func(queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, *queue.LiquibaseSessionLaunch, string)
}

func (q *issue171RetiredHistoryObserver) CommitLiquibaseSessionCacheSupersession(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target string, next *queue.LiquibaseSessionLaunch, dir, kind string, verifier queue.LiquibaseSessionAbsenceVerifier, at string) error {
	if s.JobID == q.job {
		q.before(s, i, next, at)
	}
	err := q.SQLiteStore.CommitLiquibaseSessionCacheSupersession(ctx, s, i, target, next, dir, kind, verifier, at)
	if err == nil && s.JobID == q.job {
		q.after(s, i, next, at)
	}
	return err
}

// B11/RH01-RH06 uses a normal published SQL1, an independent normal SQL2 donor,
// real private cleanup and the atomic planned SQL3 successor. Read-only reopen
// observations qualify retained metadata, not process death or native SQL.
// Rejected/lost COMMIT qualification remains a separate B11 obligation.
// Requirements: issue171 delivery section 4B and test programme B11.
func TestIssue171B11RetiredSessionHistory(t *testing.T) {
	m, p, job, db, runtime := newIssue174Workflow(t)
	q := m.queue.(*queue.SQLiteStore)
	d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
	if err != nil {
		t.Fatal(err)
	}
	triggered := false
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
		donorJob := job + "-retired-history-donor"
		donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
		if outcome := runIssue174Workflow(t, m, donor, donorJob); outcome != preparecost.Succeeded {
			t.Fatal("normal donor did not complete", outcome)
		}
		status, found := m.Get(donorJob)
		if !found || status.Result == nil {
			t.Fatal("real donor result missing")
		}
		removed, found, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
		if err != nil || !found || removed.Outcome != deletion.OutcomeDeleted {
			t.Fatal("donor instance removal failed", err)
		}
		// Lawful deletion leaves exactly the independently published SQL2 target,
		// so the original worker must admit and run a real SQL3 successor.
		removed, found, err = d.DeleteState(t.Context(), status.Result.StateID, deletion.DeleteOptions{})
		if err != nil || !found || removed.Outcome != deletion.OutcomeDeleted {
			t.Fatal("donor SQL3 removal failed", err)
		}
	}
	var file, prefixBefore string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
		t.Fatal(err)
	}
	readPrefix := func(reader *sql.DB) string {
		t.Helper()
		var value string
		// The complete SQL1 attempt, invocation, task and publication binding are
		// independently observed before retirement; no expected value comes from
		// the historical reader whose result is being checked.
		err := reader.QueryRow(`SELECT json_array(
		 a.clone_id,a.execution_digest,a.worker_generation,a.phase,a.resolution,a.started_at,a.finished_at,
		 i.session_id,i.invocation_ref,i.start_requested_at,i.complete_at,i.exit_code,i.completion_digest,i.completion_bytes,
		 t.status,t.cached,t.output_state_id,t.started_at,t.finished_at,
		 b.execution_digest)
		 FROM prepare_step_attempts a JOIN prepare_liquibase_invocations i
		 ON i.job_id=a.job_id AND i.task_id=a.task_id AND i.attempt_no=a.attempt_no
		 JOIN prepare_tasks t ON t.job_id=a.job_id AND t.task_id=a.task_id
		 JOIN prepare_state_bindings b ON b.state_id=t.output_state_id
		 WHERE a.job_id=? AND a.task_id='execute-0' AND a.attempt_no=1`, job).Scan(&value)
		if err != nil {
			t.Fatal("original published SQL1 evidence unavailable", err)
		}
		return value
	}
	var before queue.LiquibaseCacheSelectionHistory
	var history queue.LiquibaseCacheSelectionHistory
	observed := 0
	m.queue = &issue171RetiredHistoryObserver{SQLiteStore: q, job: job,
		before: func(s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, next *queue.LiquibaseSessionLaunch, at string) {
			if i.Attempt.TaskID != "execute-1" || s.CursorKind != "state" || s.CursorPosition != 2 || next == nil || next.FirstTaskID != "execute-2" || next.Session.StartPosition != 3 {
				t.Fatal("required published-prefix/SQL2/planned-SQL3 boundary missing", s.CursorPosition)
			}
			prefixBefore = readPrefix(db)
			var found bool
			var err error
			before, found, err = q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-1", 1)
			if err != nil || !found || before.Selection.TransferredAt != nil || before.Disposal == nil || before.Disposal.DBAbsentAt == nil || before.Disposal.RunnerAbsentAt == nil {
				t.Fatal("physical retirement did not precede handoff", found, err)
			}
		},
		after: func(s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, next *queue.LiquibaseSessionLaunch, at string) {
			observed++
			var found bool
			var err error
			history, found, err = q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-1", 1)
			if err != nil || !found {
				t.Fatal("retired predecessor history missing", found, err)
			}
			want := before
			want.Selection.TransferredAt, want.Selection.SuccessorSessionID = &at, &next.Session.SessionID
			want.OriginalSession.RunnerPhase, want.OriginalSession.DBPhase, want.OriginalSession.RetiredAt = "retired", "stopped", &at
			// Retirement releases the live cursor reference; immutable SQL1
			// publication/child facts remain in their original journal rows.
			want.OriginalSession.CursorKind, want.OriginalSession.CursorID = "", ""
			want.OriginalClone.Phase = "released"
			want.OriginalInvocation.Record.Attempt.Phase = "closed"
			want.OriginalInvocation.Record.Attempt.Resolution = "discarded_clone"
			want.OriginalInvocation.Record.Attempt.FinishedAt = at
			want.OriginalInvocation.RetiredAt = &at
			successor := next.Session
			successor.RunnerPhase, successor.DBPhase = "planned", "running"
			successor.CursorKind, successor.CursorID, successor.CursorPosition = "state", next.Session.StartID, next.Session.StartPosition
			clone := queue.LiquibaseFailureClone{Plan: next.Clone, Phase: "allocated"}
			want.SuccessorSession, want.SuccessorClone = &successor, &clone
			want.SuccessorTaskID, want.SuccessorExecutionDigest = next.FirstTaskID, next.ExecutionDigest
			want.SuccessorCloneCreatedAt = at
			if !reflect.DeepEqual(history, want) {
				actualFields, expectedFields := reflect.ValueOf(history), reflect.ValueOf(want)
				for index := 0; index < actualFields.NumField(); index++ {
					actual, expected := actualFields.Field(index).Interface(), expectedFields.Field(index).Interface()
					if !reflect.DeepEqual(actual, expected) {
						actualJSON, _ := json.Marshal(actual)
						expectedJSON, _ := json.Marshal(expected)
						t.Errorf("handoff %s differs: got %s want %s", actualFields.Type().Field(index).Name, actualJSON, expectedJSON)
					}
				}
				t.FailNow()
			}
			var allocated int
			if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=? AND retired_at IS NULL AND runner_phase='planned' AND runner_id IS NULL", job).Scan(&allocated); err != nil || allocated != 1 {
				t.Fatal("successor is not the sole planned session", allocated, err)
			}
			inventory := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
			for reopen := 0; reopen < 2; reopen++ {
				peer, err := sql.Open("sqlite", file)
				if err != nil {
					t.Fatal(err)
				}
				opened, err := queue.New(peer)
				if err != nil {
					_ = peer.Close()
					t.Fatal(err)
				}
				got, found, err := opened.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-1", 1)
				prefix := readPrefix(peer)
				if err := peer.Close(); err != nil {
					t.Fatal(err)
				}
				if err != nil || !found || !reflect.DeepEqual(got, want) || prefix != prefixBefore || !reflect.DeepEqual(inventory, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
					t.Fatal("two independent reads changed SQL1 or the handoff tuple", found, err)
				}
			}
		},
	}
	if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded || !triggered || observed != 1 {
		t.Fatal("real retired-session chain incomplete", outcome, observed)
	}
	if !reflect.DeepEqual(calls, map[string]int{"execute-0": 1, "execute-1": 1, "execute-2": 1}) || prefixBefore != readPrefix(db) {
		t.Fatal("handoff rewrote SQL1 or repeated an original SQL", calls)
	}
	progressed, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-1", 1)
	if err != nil || !found || progressed.SuccessorSession == nil || progressed.SuccessorSession.RetiredAt == nil || progressed.SuccessorSession.CursorPosition != 4 {
		t.Fatal("SQL3 successor did not finish through its normal producer", found, err)
	}
	history.SuccessorSession, history.SuccessorClone = progressed.SuccessorSession, progressed.SuccessorClone
	if !reflect.DeepEqual(history, progressed) {
		t.Fatal("successor progress changed original retained facts")
	}
	entry, found, err := m.store.GetState(t.Context(), history.Selection.TargetStateID)
	if err != nil || !found {
		t.Fatal("independent SQL2 donor disappeared", err)
	}
	dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, entry.StateID)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
	if err != nil || string(data) != "owned baseline\n" {
		t.Fatal("independent donor bytes changed", err)
	}
}
