// Audited reuse for approved issue173-completion-program-2026-12-07.md F01.
// Historical identifiers preserve original assertions and provenance.
package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

const issue174Later = "2026-11-07T12:00:01Z"

// issue174DisposalFixture uses normal admission/publication/cancellation writers.
// QD01–QD04 in docs/architecture/issue174-next-iteration-2026-11-14.md
// qualify queue authority only; the verifier observations are not native proof.
type issue174DisposalFixture struct {
	db, peer *sql.DB
	q        *queue.SQLiteStore
	session  queue.LiquibaseSessionRecord
	clone    queue.ClonePlan
	database string
}

func newIssue174Disposal(t *testing.T, published, pruned, saved bool) *issue174DisposalFixture {
	t.Helper()
	db, q, session, execution := mainPathSessionJournal(t)
	i, err := q.PlanLiquibaseSessionInvocation(t.Context(), session, "execute", execution, mainPathInvocationPlan("disposal-first"))
	handoffCheck(t, err)
	if published {
		session = mainPathPublishStep(t, db, q, session, i, strings.Repeat("2", 64))
		i = mainPathNextInvocation(t, q, session, execution, "execute-next", "disposal-second")
		if pruned {
			plan, err := q.ReadLiquibaseCapturePrunePlan(t.Context(), session, i)
			handoffCheck(t, err)
			if plan == nil {
				t.Fatal("missing published predecessor")
			}
			handoffCheck(t, q.ConfirmLiquibaseCapturePruned(t.Context(), session, i, &mainPathPruneProbe{db: db, want: *plan}, mainPathJournalUTC))
		}
	}
	_, err = q.RequestJobCancellation(t.Context(), session.JobID, mainPathJournalUTC)
	handoffCheck(t, err)
	handoffCheck(t, q.RequestLiquibaseSessionCancellation(t.Context(), session, i, mainPathJournalUTC))
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStop(t.Context(), session))
	handoffCheck(t, q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), session))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerStopped(t.Context(), session))
	session.RunnerPhase = "stopped"
	if saved {
		handoffCheck(t, q.SaveLiquibaseSessionCancellationDisposal(t.Context(), session, i, mainPathJournalUTC))
	}
	clone, _, database, err := q.ReadLiquibaseSessionClone(t.Context(), session)
	handoffCheck(t, err)
	var path string
	handoffCheck(t, db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
	peer, err := sql.Open("sqlite", path)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	return &issue174DisposalFixture{db: db, peer: peer, q: q, session: session, clone: clone, database: database}
}

// issue174Absence verifies the complete persisted tuple and can refuse or
// cancel after observation. It never performs physical container operations.
type issue174Absence struct {
	f      *issue174DisposalFixture
	calls  int
	err    error
	cancel context.CancelFunc
}

func (v *issue174Absence) VerifyReleasedClone(_ context.Context, clone queue.ClonePlan, database string) error {
	v.calls++
	if clone != v.f.clone || database != v.f.database {
		return queue.ErrCommonAttempt
	}
	if v.cancel != nil {
		v.cancel()
	}
	return v.err
}

func (v *issue174Absence) VerifyReleasedLiquibaseSession(ctx context.Context, session queue.LiquibaseSessionRecord, clone queue.ClonePlan, database string) error {
	if session != v.f.session {
		v.calls++
		return queue.ErrCommonAttempt
	}
	return v.VerifyReleasedClone(ctx, clone, database)
}

func (f *issue174DisposalFixture) unchanged(t *testing.T, before map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(before, mainPathJournalRows(t, f.db)) || !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
		t.Fatal("refusal exposed partial or unrelated changes")
	}
}

// expectedPhase applies only the contract's allowed timestamp/slot changes to
// the full old inventory. All immutable identities and unrelated rows survive.
func (f *issue174DisposalFixture) expectedPhase(t *testing.T, before map[string]string, capture bool, at string) map[string]string {
	t.Helper()
	expected := make(map[string]string, len(before))
	for table, value := range before {
		expected[table] = value
	}
	changes := map[string]map[string]any{"prepare_liquibase_session_disposals": {"db_absent_at": at}}
	if capture {
		changes["prepare_liquibase_session_disposals"] = map[string]any{"runner_absent_at": at}
		changes["prepare_liquibase_capture_retirements"] = map[string]any{"verified_at": at, "absence_kind": "container_absent"}
		expected["prepare_liquibase_capture_slots"] = ""
	}
	for table, fields := range changes {
		rows, err := f.peer.Query("SELECT * FROM " + table + " LIMIT 0")
		handoffCheck(t, err)
		columns, err := rows.Columns()
		handoffCheck(t, err)
		handoffCheck(t, rows.Close())
		var rewritten []string
		for _, line := range strings.Split(before[table], "\n") {
			if line == "" {
				continue
			}
			var values []any
			handoffCheck(t, json.Unmarshal([]byte(line), &values))
			// Already verified published-prune rows retain both their fields.
			preserve := false
			for i, column := range columns {
				if column == "verified_at" && values[i] != nil {
					preserve = true
				}
			}
			if !preserve {
				for i, column := range columns {
					if value, ok := fields[column]; ok {
						values[i] = value
					}
				}
			}
			data, err := json.Marshal(values)
			handoffCheck(t, err)
			rewritten = append(rewritten, string(data))
		}
		sort.Strings(rewritten)
		expected[table] = strings.Join(rewritten, "\n")
	}
	return expected
}

func TestIssue174DisposalDBAbsenceAuthority(t *testing.T) {
	for _, variant := range []string{"valid", "missing_intent", "session", "runner", "database", "generation", "stop", "owner"} {
		t.Run(variant, func(t *testing.T) {
			f := newIssue174Disposal(t, false, false, variant != "missing_intent")
			session := f.session
			switch variant {
			case "session":
				session.SessionID = "foreign"
			case "runner":
				session.RunnerID = strings.Repeat("b", 64)
			case "generation":
				session.WorkerGeneration++
			case "owner":
				session.JobID = "foreign"
			case "stop":
				// Read a contradictory stopped-owner observation through the
				// transparent test driver; no SQLite guard is disabled.
				var path string
				handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
				db := sql.OpenDB(&issue174StopConnector{handoffReplyConnector: handoffReplyConnector{path: path, native: &sqlitedriver.Driver{}}})
				defer db.Close()
				var err error
				f.q, err = queue.New(db)
				handoffCheck(t, err)
			case "database":
				session.CloneID = "foreign"
			}
			before := mainPathJournalRows(t, f.peer)
			probe := &issue174Absence{f: f}
			err := f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), session, probe, mainPathJournalUTC)
			if variant == "valid" {
				handoffCheck(t, err)
				if probe.calls != 1 {
					t.Fatalf("verifier calls=%d", probe.calls)
				}
			} else {
				if err == nil || probe.calls != 0 {
					t.Fatalf("invalid authority reached verifier: %d %v", probe.calls, err)
				}
				f.unchanged(t, before)
			}
		})
	}
}

func TestIssue174DisposalDBAbsenceIdempotence(t *testing.T) {
	f := newIssue174Disposal(t, false, false, true)
	before := mainPathJournalRows(t, f.peer)
	denied := errors.New("QD02 observation refused")
	probe := &issue174Absence{f: f, err: denied}
	if err := f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC); !errors.Is(err, denied) || probe.calls != 1 {
		t.Fatal("wrong verifier refusal", err)
	}
	f.unchanged(t, before)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	probe.err, probe.cancel = nil, cancel
	if err := f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, f.session, probe, mainPathJournalUTC); !errors.Is(err, context.Canceled) || probe.calls != 2 {
		t.Fatal("wrong cancellation boundary", err)
	}
	f.unchanged(t, before)
	probe.cancel = nil
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC))
	after := mainPathJournalRows(t, f.peer)
	for table, rows := range before {
		if table != "prepare_liquibase_session_disposals" && after[table] != rows {
			t.Fatalf("absence changed %s", table)
		}
	}
	var at string
	handoffCheck(t, f.peer.QueryRow("SELECT db_absent_at FROM prepare_liquibase_session_disposals WHERE session_id=?", f.session.SessionID).Scan(&at))
	if at != mainPathJournalUTC {
		t.Fatalf("first absence time=%q", at)
	}
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, issue174Later))
	if probe.calls != 4 {
		t.Fatalf("repeat observation calls=%d", probe.calls)
	}
	f.unchanged(t, after)
}

func TestIssue174PrivateCaptureRetirementProtocol(t *testing.T) {
	for _, pruned := range []bool{false, true} {
		t.Run(map[bool]string{false: "multiple_slots", true: "published_prune_history"}[pruned], func(t *testing.T) {
			f := newIssue174Disposal(t, true, pruned, true)
			before := mainPathJournalRows(t, f.peer)
			probe := &issue174Absence{f: f}
			if err := f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, issue174Later); err == nil || probe.calls != 0 {
				t.Fatal("runner observed before DB absence", err)
			}
			f.unchanged(t, before)
			handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC))
			before = mainPathJournalRows(t, f.peer)
			bad := f.session
			bad.WorkerGeneration++
			probe.calls = 0
			if err := f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), bad, probe, issue174Later); err == nil || probe.calls != 0 {
				t.Fatal("stale owner reached runner", err)
			}
			f.unchanged(t, before)
			// An unreadable saved disposal cannot authorize native observation.
			var path string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
			control := &handoffReplyConnector{path: path, native: &sqlitedriver.Driver{}}
			faultDB := sql.OpenDB(control)
			defer faultDB.Close()
			faultQueue, err := queue.New(faultDB)
			handoffCheck(t, err)
			control.lost, control.field = true, "requested_at"
			if err := faultQueue.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, issue174Later); err == nil || probe.calls != 0 || control.reads == 0 {
				t.Fatal("malformed disposal reached runner", err)
			}
			f.unchanged(t, before)
			denied := errors.New("QD03 runner observation refused")
			probe.err = denied
			if err := f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, issue174Later); !errors.Is(err, denied) || probe.calls != 1 {
				t.Fatal("wrong runner refusal", err)
			}
			f.unchanged(t, before)
			probe.err = nil
			expected := f.expectedPhase(t, before, true, issue174Later)
			handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, issue174Later))
			after := mainPathJournalRows(t, f.peer)
			if !reflect.DeepEqual(expected, after) {
				t.Fatal("retirement differs from complete expected inventory")
			}
			for table, rows := range before {
				if table != "prepare_liquibase_session_disposals" && table != "prepare_liquibase_capture_slots" && table != "prepare_liquibase_capture_retirements" && rows != after[table] {
					t.Fatalf("retirement changed history/outcome in %s", table)
				}
			}
			var slots, confirmed int
			handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_liquibase_capture_slots").Scan(&slots))
			handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_liquibase_capture_retirements WHERE verified_at IS NOT NULL").Scan(&confirmed))
			if slots != 0 || confirmed != 2 {
				t.Fatalf("incomplete atomic retirement: slots=%d confirmed=%d", slots, confirmed)
			}
			var runnerAt string
			handoffCheck(t, f.peer.QueryRow("SELECT runner_absent_at FROM prepare_liquibase_session_disposals").Scan(&runnerAt))
			if runnerAt != issue174Later {
				t.Fatalf("runner confirmation=%q", runnerAt)
			}
			if pruned {
				var at, kind string
				handoffCheck(t, f.peer.QueryRow("SELECT verified_at,absence_kind FROM prepare_liquibase_capture_retirements WHERE reason='published_prune'").Scan(&at, &kind))
				if at != mainPathJournalUTC || kind != "path_absent" {
					t.Fatalf("changed published confirmation: %q %q", at, kind)
				}
			}
			handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, "2026-11-07T12:00:02Z"))
			if probe.calls != 3 {
				t.Fatalf("runner observation calls=%d", probe.calls)
			}
			f.unchanged(t, after)
		})
	}
}

// QD04 forwards real SQLite COMMIT/read operations through the existing
// lost-response driver. The clean peer observes the complete durable inventory.
func TestIssue174DisposalTransactionSettlement(t *testing.T) {
	for _, operation := range []string{"database", "capture"} {
		for _, fault := range []string{"statement", "busy", "lost_reply", "unreadable", "contradictory"} {
			t.Run(operation+"/"+fault, func(t *testing.T) {
				f := newIssue174Disposal(t, false, false, true)
				probe := &issue174Absence{f: f}
				if operation == "capture" {
					handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC))
				}
				probe.calls = 0
				before := mainPathJournalRows(t, f.peer)
				expected := f.expectedPhase(t, before, operation == "capture", issue174Later)
				q := f.q
				var control *handoffReplyConnector
				var release func()
				if fault == "statement" {
					statement := `CREATE TRIGGER issue174_refuse BEFORE UPDATE OF db_absent_at ON prepare_liquibase_session_disposals BEGIN SELECT RAISE(ABORT,'QD04 statement refusal'); END`
					if operation == "capture" {
						statement = `CREATE TRIGGER issue174_refuse BEFORE DELETE ON prepare_liquibase_capture_slots BEGIN SELECT RAISE(ABORT,'QD04 statement refusal'); END`
					}
					_, err := f.db.Exec(statement)
					handoffCheck(t, err)
				} else if fault == "busy" {
					tx, err := f.peer.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
					handoffCheck(t, err)
					defer tx.Rollback()
					var n int
					handoffCheck(t, tx.QueryRow("SELECT count(*) FROM prepare_liquibase_capture_slots").Scan(&n))
					release = func() { handoffCheck(t, tx.Rollback()) }
				} else {
					var path string
					handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
					control = &handoffReplyConnector{path: path, native: &sqlitedriver.Driver{}}
					if fault == "unreadable" {
						control.field = "unavailable"
					}
					if fault == "contradictory" {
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
				var err error
				if operation == "database" {
					err = q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, issue174Later)
				} else {
					err = q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, issue174Later)
				}
				if release != nil {
					release()
				}
				if probe.calls != 1 {
					t.Fatalf("destructive observation retried: %d", probe.calls)
				}
				switch fault {
				case "statement":
					if err == nil || !strings.Contains(err.Error(), "QD04 statement refusal") {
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
						t.Fatalf("real commits=%d", control.commits)
					}
					if fault == "lost_reply" {
						handoffCheck(t, err)
					} else if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || control.reads == 0 {
						t.Fatal("unknown settlement became success", err)
					}
					after := mainPathJournalRows(t, f.peer)
					if !reflect.DeepEqual(expected, after) {
						t.Fatal("independent reader sees incomplete or contradictory committed inventory")
					}
					for table, rows := range before {
						allowed := table == "prepare_liquibase_session_disposals" || operation == "capture" && (table == "prepare_liquibase_capture_slots" || table == "prepare_liquibase_capture_retirements")
						if !allowed && after[table] != rows {
							t.Fatalf("settlement changed unrelated table %s", table)
						}
					}
					var dbAt string
					var runnerAt sql.NullString
					handoffCheck(t, f.peer.QueryRow("SELECT db_absent_at,runner_absent_at FROM prepare_liquibase_session_disposals").Scan(&dbAt, &runnerAt))
					wantDB := issue174Later
					if operation == "capture" {
						wantDB = mainPathJournalUTC
					}
					if dbAt != wantDB || runnerAt.Valid != (operation == "capture") || runnerAt.Valid && runnerAt.String != issue174Later {
						t.Fatal("incomplete durable absence tuple", dbAt, runnerAt)
					}
					var slots, retired int
					handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_liquibase_capture_slots").Scan(&slots))
					handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_liquibase_capture_retirements WHERE verified_at=? AND absence_kind='container_absent'", issue174Later).Scan(&retired))
					if operation == "capture" && (slots != 0 || retired != 1) || operation == "database" && (slots != 1 || retired != 0) {
						t.Fatalf("partial capture settlement: slots=%d retired=%d", slots, retired)
					}
				}
			})
		}
	}
}

// issue174StopConnector forwards every SQLite operation, then contradicts only
// the exact stopped-owner count. This tests refusal on unreadable authority,
// without editing append-only stop evidence or manufacturing native success.
type issue174StopConnector struct{ handoffReplyConnector }

func (c *issue174StopConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174StopConn{handoffReplyConn: conn.(*handoffReplyConn)}, nil
}

type issue174StopConn struct{ *handoffReplyConn }

func (c *issue174StopConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.handoffReplyConn.QueryContext(ctx, query, args)
	if err == nil && strings.Contains(query, "SELECT count(*) FROM prepare_liquibase_sessions WHERE") && strings.Contains(query, "runner_phase='stopped'") {
		return &issue174StopRows{Rows: rows}, nil
	}
	return rows, err
}

type issue174StopRows struct{ driver.Rows }

func (r *issue174StopRows) Next(values []driver.Value) error {
	err := r.Rows.Next(values)
	if err == nil {
		values[0] = int64(0)
	}
	return err
}
