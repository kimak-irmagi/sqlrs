package prepare

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// B06 keeps the selected failure and every independent owner intact across
// unavailable absence, real directory presence and actual SQLite commit cuts.
// Each prerequisite is produced by normal SQL1/SQL2 handoff, not inserted rows.
// Requirements: issue171 delivery section 4B, B06/JF05/LC10.
func TestIssue171B06UnmaterializedSettlement(t *testing.T) {
	for _, variant := range []string{"absence-unavailable", "directory-present", "write-refused", "commit-refused", "committed-reply-lost", "committed-readback-unavailable"} {
		t.Run(variant, func(t *testing.T) {
			m, p, job, db, runtime := newIssue174Workflow(t)
			truth := m.queue.(*queue.SQLiteStore)
			var file string
			if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
				t.Fatal(err)
			}
			fault := &publicationBoundaryFault{}
			writeSQL := "UPDATE prepare_liquibase_sessions SET runner_phase='retired',db_phase='stopped'"
			switch variant {
			case "write-refused":
				fault.kind = "exec"
				fault.match = func(q string, _ []driver.NamedValue) bool { return strings.Contains(q, writeSQL) }
			case "commit-refused":
				fault.kind, fault.afterSQL = "commit-before", writeSQL
			case "committed-reply-lost", "committed-readback-unavailable":
				fault.kind, fault.afterSQL = "commit-after", writeSQL
				if variant == "committed-readback-unavailable" {
					fault.next = &publicationBoundaryFault{enabled: true, kind: "query", match: func(q string, _ []driver.NamedValue) bool {
						return strings.Contains(q, "FROM prepare_liquibase_session_disposals WHERE session_id=")
					}}
				}
			}
			writerDB := openPublicationBoundaryStore(file, fault)
			t.Cleanup(func() { _ = writerDB.Close() })
			writer, err := queue.New(writerDB)
			if err != nil {
				t.Fatal(err)
			}
			triggered, observed := false, 0
			runtime.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
				if triggered || id.JobID != job || id.TaskID != "execute-1" {
					return
				}
				triggered = true
				donorJob := job + "-nonstart-settlement-donor"
				donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
				if runIssue174Workflow(t, m, donor, donorJob) != preparecost.Succeeded {
					t.Fatal("normal donor failed")
				}
				status, found := m.Get(donorJob)
				if !found || status.Result == nil {
					t.Fatal("donor missing")
				}
				d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
				if err != nil {
					t.Fatal(err)
				}
				result, found, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
				if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
					t.Fatal("donor instance removal", err)
				}
				result, found, err = d.DeleteState(t.Context(), status.Result.StateID, deletion.DeleteOptions{})
				if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
					t.Fatal("donor SQL3 removal", err)
				}
			}
			m.queue = &issue171RetiredHistoryObserver{SQLiteStore: truth, job: job, before: func(queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, *queue.LiquibaseSessionLaunch, string) {
			}, after: func(s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, next *queue.LiquibaseSessionLaunch, at string) {
				observed++
				if next == nil || next.FirstTaskID != "execute-2" || i.Attempt.TaskID != "execute-1" {
					t.Fatal("actual planned successor missing")
				}
				intent, err := truth.SelectLiquibaseJobFailure(t.Context(), job, finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "storage_unavailable", Message: "application storage failure"}}, at)
				if err != nil {
					t.Fatal(err)
				}
				before, err := truth.LoadLiquibaseFailureOwners(t.Context(), intent)
				if err != nil {
					t.Fatal(err)
				}
				var session queue.LiquibaseSessionRecord
				for _, row := range before.Sessions {
					if row.SessionID == next.Session.SessionID {
						session = row
					}
				}
				if session.SessionID == "" || session.RunnerID != "" || session.RetiredAt != nil {
					t.Fatal("real unmaterialized owner absent")
				}
				calls := 0
				verify := func(ctx context.Context, s queue.LiquibaseSessionRecord, c queue.ClonePlan) error {
					calls++
					if !reflect.DeepEqual(s, session) || c != next.Clone {
						t.Fatal("absence scope changed")
					}
					for _, name := range []string{s.PlannedRunnerName, c.PlannedRuntimeName} {
						_, found, err := runtime.InspectNamedContainer(ctx, name)
						if err != nil {
							return err
						}
						if found {
							return queue.ErrLiquibaseFinalization
						}
					}
					return absentUnmaterializedCloneDirectory(m.stateStoreRoot, job, c.Ref)
				}
				probe := verify
				if variant == "absence-unavailable" {
					probe = func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error {
						calls++
						return errors.New("inspection unavailable")
					}
				}
				directory := filepath.Join(m.stateStoreRoot, filepath.FromSlash(next.Clone.Ref))
				if variant == "directory-present" {
					if err := os.Mkdir(directory, 0700); err != nil {
						t.Fatal(err)
					}
				}
				inventory := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
				starts, sqlCalls := runtime.starts, runtime.invocations
				fault.enabled = fault.kind != ""
				err = writer.RetireUnmaterializedLiquibaseFailureSession(t.Context(), intent, session, probe, at)
				fault.enabled = false
				accept := variant == "committed-reply-lost"
				if (err == nil) != accept || calls != 1 || fault.kind != "" && !fault.fired || fault.next != nil && !fault.next.fired {
					t.Fatal("named nonstart cut was not reached/settled", variant, err, calls, fault.fired)
				}
				committed := accept || variant == "committed-readback-unavailable"
				actual, err := truth.LoadLiquibaseFailureOwners(t.Context(), intent)
				if err != nil {
					t.Fatal(err)
				}
				wanted := before
				if committed {
					wanted.Sessions = append([]queue.LiquibaseSessionRecord(nil), before.Sessions...)
					wanted.Clones = append([]queue.LiquibaseFailureClone(nil), before.Clones...)
					for index := range wanted.Sessions {
						if wanted.Sessions[index].SessionID == session.SessionID {
							r := &wanted.Sessions[index]
							r.RunnerPhase, r.DBPhase, r.CursorKind, r.CursorID = "retired", "stopped", "", ""
							r.RetiredAt = &at
						}
					}
					for index := range wanted.Clones {
						if wanted.Clones[index].Plan.ID == session.CloneID {
							wanted.Clones[index].Phase = "released"
						}
					}
				}
				if !reflect.DeepEqual(actual, wanted) || !committed && !reflect.DeepEqual(inventory, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
					t.Fatal("nonstart cut changed unexpected owner/history/outcome rows")
				}
				if runtime.starts != starts || runtime.invocations != sqlCalls {
					t.Fatal("retirement launched work")
				}
				if variant == "directory-present" {
					if err := os.Remove(directory); err != nil {
						t.Fatal(err)
					}
				}
				// Repair uses actual native absence. Subsequent fresh reads must not turn
				// the retired row into repeated physical observation or mutation authority.
				if err := truth.RetireUnmaterializedLiquibaseFailureSession(t.Context(), intent, session, verify, at); err != nil {
					t.Fatal("repair failed", err)
				}
				repaired := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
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
					err = q.RetireUnmaterializedLiquibaseFailureSession(t.Context(), intent, session, func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error {
						t.Fatal("retired history invoked native absence again")
						return nil
					}, at)
					_ = peer.Close()
					if err != nil || !reflect.DeepEqual(repaired, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
						t.Fatal("fresh exact retirement changed saved authority", reopen, err)
					}
				}
			}}
			if runIssue174Workflow(t, m, p, job) != preparecost.Failed || !triggered || observed != 1 {
				t.Fatal("real failure ordering missing", observed)
			}
			status, found := m.Get(job)
			if !found || status.Status != StatusFailed || status.Error == nil || status.Error.Code != "storage_unavailable" || status.Result != nil {
				t.Fatal("original selected failure did not finish", status.Status, status.Error)
			}
		})
	}
}
