// Audited reuse for approved issue173-completion-program-2026-12-07.md F01.
// Historical identifiers preserve original assertions and provenance.
package queue_test

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// QP01–QP03 implement issue174-published-disposal-iteration-2026-11-17.md.
// The existing handoff fixture publishes actual SQLite state and access seals;
// its observations qualify metadata, never native execution or Docker absence.
func newIssue174Published(t *testing.T, steps int) *issue174DisposalFixture {
	t.Helper()
	w := newWorkingHandoffFixtureSteps(t, steps)
	return issue174PublishedPeer(t, w.db, w.q, w.session)
}

// Open a clean independent connection before faulting any queue connection.
func issue174PublishedPeer(t *testing.T, db *sql.DB, q *queue.SQLiteStore, s queue.LiquibaseSessionRecord) *issue174DisposalFixture {
	t.Helper()
	clone, _, database, err := q.ReadLiquibaseSessionClone(t.Context(), s)
	handoffCheck(t, err)
	var file string
	handoffCheck(t, db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	return &issue174DisposalFixture{db: db, peer: peer, q: q, session: s, clone: clone, database: database}
}

// Keep a real published cursor followed by an actual pending child. Refusal
// must preserve both its reservation and its already published predecessor.
func issue174PublishedPendingChild(t *testing.T) *issue174DisposalFixture {
	t.Helper()
	db, q, s, execution := mainPathSessionJournal(t)
	i, err := q.PlanLiquibaseSessionInvocation(t.Context(), s, "execute", execution, mainPathInvocationPlan("qp-published"))
	handoffCheck(t, err)
	s = mainPathPublishStep(t, db, q, s, i, strings.Repeat("2", 64))
	_ = mainPathNextInvocation(t, q, s, execution, "execute-next", "qp-pending")
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStop(t.Context(), s))
	handoffCheck(t, q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), s))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerStopped(t.Context(), s))
	s, _, err = q.ReadLiquibaseSession(t.Context(), s.SessionID)
	handoffCheck(t, err)
	return issue174PublishedPeer(t, db, q, s)
}

// The cache source comes from real unrelated publication with matching
// execution provenance. The current schema admits this requested restore with
// every guard enabled; there is no restore-request Go writer to substitute.
func issue174PublishedPendingRestore(t *testing.T) *issue174DisposalFixture {
	t.Helper()
	planned := newPlanningDBFixture(t, 0)
	states := planningDBPublishCache(t, planned)
	planned.complete(t)
	planned.retireCapture(t)
	launch := planned.firstLaunchWithStates(t, states)
	q, db := planned.q, planned.db
	s, err := q.TransferPlanningDBToFirstSession(t.Context(), launch)
	handoffCheck(t, err)
	handoffCheck(t, q.RequestLiquibaseSessionRunnerCreate(t.Context(), s))
	s.RunnerID = strings.Repeat("c", 64)
	handoffCheck(t, q.AttachLiquibaseSessionRunner(t.Context(), s, s.RunnerID))
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStart(t.Context(), s))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerRunning(t.Context(), s))
	s.RunnerPhase = "running"
	_, err = q.RecordLiquibaseSessionReadiness(t.Context(), s, mainPathJournalReady{db: db, want: s}, mainPathJournalUTC)
	handoffCheck(t, err)
	_, err = db.Exec(`INSERT INTO prepare_liquibase_cache_restores(job_id,task_id,session_id,state_id,restore_phase,requested_at) VALUES(?,'one',?,?,'requested',?)`, s.JobID, s.SessionID, states[0], mainPathJournalUTC)
	handoffCheck(t, err)
	var pending int
	handoffCheck(t, db.QueryRow(`SELECT count(*) FROM prepare_liquibase_cache_restores WHERE job_id=? AND session_id=? AND state_id=? AND restore_phase='requested' AND completed_at IS NULL`, s.JobID, s.SessionID, states[0]).Scan(&pending))
	if pending != 1 {
		t.Fatal("unfinished restore fixture missing")
	}
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStop(t.Context(), s))
	handoffCheck(t, q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), s))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerStopped(t.Context(), s))
	s, _, err = q.ReadLiquibaseSession(t.Context(), s.SessionID)
	handoffCheck(t, err)
	return issue174PublishedPeer(t, db, q, s)
}

// assertIssue174PublishedSave checks every old row and all columns of the two
// newly admitted rows. Generated retirement identity is validated and pinned;
// it is not recomputed by copying the product's reference formula.
func assertIssue174PublishedSave(t *testing.T, f *issue174DisposalFixture, before map[string]string) {
	t.Helper()
	after := mainPathJournalRows(t, f.peer)
	if !reflect.DeepEqual(after, mainPathJournalRows(t, f.db)) {
		t.Fatal("save not independently visible")
	}
	reader := &issue174FailureFixture{issue174DisposalFixture: f}
	for table, raw := range before {
		if table != "prepare_liquibase_session_disposals" && table != "prepare_liquibase_capture_retirements" {
			if after[table] != raw {
				t.Fatal("published disposal changed unrelated history", table)
			}
			continue
		}
		old := map[string]bool{}
		for _, line := range strings.Split(raw, "\n") {
			if line != "" {
				old[line] = true
			}
		}
		var added []string
		for _, line := range strings.Split(after[table], "\n") {
			if old[line] {
				delete(old, line)
			} else if line != "" {
				added = append(added, line)
			}
		}
		if len(old) != 0 || len(added) != 1 {
			t.Fatal("save rewrote history or inserted the wrong number of rows", table)
		}
		rows := reader.namedRows(t, table, added[0])
		want := map[string]any{"session_id": f.session.SessionID, "reason": "final_published", "authority_ref": f.session.CursorID, "requested_at": mainPathJournalUTC, "runner_id": f.session.RunnerID, "db_runtime_id": f.database}
		if table == "prepare_liquibase_capture_retirements" {
			want = map[string]any{"job_id": f.session.JobID, "task_id": "three", "attempt_no": float64(1), "session_id": f.session.SessionID, "reason": "session_disposal", "requested_at": mainPathJournalUTC}
		}
		for name, value := range rows[0] {
			if name == "retirement_ref" {
				ref, ok := value.(string)
				if !ok || !strings.HasPrefix(ref, "capture-disposal-") || len(ref) != len("capture-disposal-")+64 || strings.TrimPrefix(ref, "capture-disposal-") == strings.Repeat("0", 64) {
					t.Fatal("invalid retirement locator", value)
				}
				if _, err := hex.DecodeString(strings.TrimPrefix(ref, "capture-disposal-")); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if value != want[name] {
				t.Fatalf("%s.%s=%v want=%v", table, name, value, want[name])
			}
		}
	}
}

func TestIssue174PublishedDisposalAuthority(t *testing.T) {
	for _, variant := range []string{"valid", "session", "generation", "runner", "fingerprint", "unfinished-task", "unfinished-invocation", "unfinished-restore", "cancellation", "failure", "repeat-cancellation", "repeat-failure", "repeat-unfinished-task"} {
		t.Run(variant, func(t *testing.T) {
			steps := 3
			if variant == "unfinished-task" {
				steps = 1
			}
			var f *issue174DisposalFixture
			if variant == "unfinished-invocation" {
				f = issue174PublishedPendingChild(t)
			} else if variant == "unfinished-restore" {
				f = issue174PublishedPendingRestore(t)
			} else {
				f = newIssue174Published(t, steps)
			}
			if strings.HasPrefix(variant, "repeat-") {
				handoffCheck(t, f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC))
			}
			s := f.session
			switch variant {
			case "session":
				s.SessionID = "foreign"
			case "generation":
				s.WorkerGeneration++
			case "runner":
				s.RunnerID = strings.Repeat("b", 64)
			case "fingerprint":
				s.ExecutionFingerprint = "sha256:" + strings.Repeat("b", 64)
			case "cancellation", "repeat-cancellation":
				_, err := f.q.RequestJobCancellation(t.Context(), s.JobID, issue174Later)
				handoffCheck(t, err)
			case "failure", "repeat-failure":
				_, err := f.q.SelectLiquibaseJobFailure(t.Context(), s.JobID, handoffFailure(), issue174Later)
				handoffCheck(t, err)
			case "repeat-unfinished-task":
				running := "running"
				handoffCheck(t, f.q.UpdateTask(t.Context(), s.JobID, "three", queue.TaskUpdate{Status: &running}))
			}
			before := mainPathJournalRows(t, f.peer)
			err := f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), s, mainPathJournalUTC)
			if variant != "valid" {
				if err == nil {
					t.Fatal("invalid publication admitted disposal", variant)
				}
				f.unchanged(t, before)
				return
			}
			handoffCheck(t, err)
			assertIssue174PublishedSave(t, f, before)
			after := mainPathJournalRows(t, f.peer)
			handoffCheck(t, f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), s, issue174Later))
			f.unchanged(t, after)
		})
	}
}

func TestIssue174PublishedDisposalSettlement(t *testing.T) {
	for _, fault := range []string{"statement", "busy", "lost-reply", "unreadable", "contradictory-target", "contradictory-inventory"} {
		t.Run(fault, func(t *testing.T) {
			f := newIssue174Published(t, 3)
			before := mainPathJournalRows(t, f.peer)
			q := f.q
			var control *handoffReplyConnector
			var release func()
			if fault == "statement" {
				_, err := f.db.Exec(`CREATE TRIGGER qp_refuse BEFORE INSERT ON prepare_liquibase_capture_retirements BEGIN SELECT RAISE(ABORT,'QP02 statement refusal'); END`)
				handoffCheck(t, err)
			} else if fault == "busy" {
				tx, err := f.peer.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
				handoffCheck(t, err)
				defer tx.Rollback()
				var n int
				handoffCheck(t, tx.QueryRow("SELECT count(*) FROM prepare_liquibase_sessions").Scan(&n))
				release = func() { handoffCheck(t, tx.Rollback()) }
			} else {
				var file string
				handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
				control = &handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}
				switch fault {
				case "unreadable":
					control.field = "unavailable"
				case "contradictory-target":
					control.field = "cursor_state_id"
				case "contradictory-inventory":
					control.field = "runner_id"
				}
				db := sql.OpenDB(control)
				db.SetMaxOpenConns(1)
				defer db.Close()
				var err error
				q, err = queue.New(db)
				handoffCheck(t, err)
				control.armed = true
			}
			err := q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC)
			if release != nil {
				release()
			}
			switch fault {
			case "statement":
				if err == nil || !strings.Contains(err.Error(), "QP02 statement refusal") {
					t.Fatal("wrong statement boundary", err)
				}
				f.unchanged(t, before)
			case "busy":
				var coded interface{ Code() int }
				if !errors.As(err, &coded) || coded.Code() != 5 {
					t.Fatal("not a real COMMIT BUSY", err)
				}
				f.unchanged(t, before)
			default:
				if control.commits != 1 {
					t.Fatal("did not lose one actual COMMIT response", control.commits, err)
				}
				if fault == "lost-reply" {
					handoffCheck(t, err)
				} else if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || control.reads == 0 {
					t.Fatal("uncertain settlement became success", err, control.reads)
				}
				assertIssue174PublishedSave(t, f, before)
			}
		})
	}
}

// Both verifiers observe the already committed owner tuple from a clean peer;
// capture additionally requires the first DB-absence acknowledgement.
type issue174PublishedAbsence struct {
	*issue174Absence
	t      *testing.T
	events []string
}

func (v *issue174PublishedAbsence) VerifyReleasedClone(ctx context.Context, c queue.ClonePlan, id string) error {
	v.events = append(v.events, "database")
	return v.issue174Absence.VerifyReleasedClone(ctx, c, id)
}
func (v *issue174PublishedAbsence) VerifyReleasedLiquibaseSession(ctx context.Context, s queue.LiquibaseSessionRecord, c queue.ClonePlan, id string) error {
	var at sql.NullString
	handoffCheck(v.t, v.f.peer.QueryRowContext(ctx, "SELECT db_absent_at FROM prepare_liquibase_session_disposals WHERE session_id=? AND reason='final_published' AND authority_ref=?", s.SessionID, s.CursorID).Scan(&at))
	if !at.Valid {
		v.t.Fatal("runner absence preceded durable DB absence")
	}
	v.events = append(v.events, "capture")
	return v.issue174Absence.VerifyReleasedLiquibaseSession(ctx, s, c, id)
}

func TestIssue174PublishedDisposalPhysicalBoundary(t *testing.T) {
	for _, phase := range []string{"database", "capture"} {
		for _, fault := range []string{"valid", "stale", "refused", "cancelled"} {
			t.Run(phase+"/"+fault, func(t *testing.T) {
				f := newIssue174Published(t, 3)
				handoffCheck(t, f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC))
				probe := &issue174PublishedAbsence{issue174Absence: &issue174Absence{f: f}, t: t}
				before := mainPathJournalRows(t, f.peer)
				if err := f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, issue174Later); err == nil || probe.calls != 0 {
					t.Fatal("capture observation preceded DB absence", err)
				}
				f.unchanged(t, before)
				if phase == "capture" {
					handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC))
				}
				probe.calls = 0
				probe.events = nil
				before = mainPathJournalRows(t, f.peer)
				s := f.session
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				denied := errors.New("QP03 native observation refused")
				switch fault {
				case "stale":
					s.WorkerGeneration++
				case "refused":
					probe.err = denied
				case "cancelled":
					probe.cancel = cancel
				}
				call := func(ctx context.Context, s queue.LiquibaseSessionRecord, at string) error {
					if phase == "database" {
						return f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, s, probe, at)
					}
					return f.q.RetireLiquibaseSessionPrivateCapture(ctx, s, probe, at)
				}
				err := call(ctx, s, issue174Later)
				if fault != "valid" {
					wantCalls := 1
					if fault == "stale" {
						wantCalls = 0
					}
					if err == nil || probe.calls != wantCalls {
						t.Fatal("wrong physical refusal boundary", err, probe.calls)
					}
					if fault == "refused" && !errors.Is(err, denied) || fault == "cancelled" && !errors.Is(err, context.Canceled) {
						t.Fatal("wrong physical error", err)
					}
					f.unchanged(t, before)
					// Each refused boundary retains a positive control on the same owner.
					probe.err = nil
					probe.cancel = nil
					probe.calls = 0
					probe.events = nil
					err = call(t.Context(), f.session, issue174Later)
				}
				handoffCheck(t, err)
				if probe.calls != 1 || !reflect.DeepEqual(probe.events, []string{phase}) {
					t.Fatal("wrong physical observation identity/order", probe.calls, probe.events)
				}
				expected := f.expectedPhase(t, before, phase == "capture", issue174Later)
				after := mainPathJournalRows(t, f.peer)
				if !reflect.DeepEqual(expected, after) {
					t.Fatal("physical phase changed complete inventory unexpectedly")
				}
				handoffCheck(t, call(t.Context(), f.session, "2026-11-07T12:00:02Z"))
				if probe.calls != 2 {
					t.Fatal("repeat did not revalidate exact absence", probe.calls)
				}
				f.unchanged(t, after)
			})
		}
	}
}
