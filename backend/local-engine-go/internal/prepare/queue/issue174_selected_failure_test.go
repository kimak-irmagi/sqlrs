// Audited reuse for approved issue173-completion-program-2026-12-07.md F01.
// Historical identifiers preserve original assertions and provenance.
package queue_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// QF01–QF04: issue174-selected-failure-iteration-2026-11-15.md.
// This fixture uses normal admission/exec/completion/stop writers, not recovery
// migrations or disabled guards. Verifier doubles qualify metadata only.
type issue174FailureFixture struct {
	*issue174DisposalFixture
	intent          queue.FinalizationSnapshot
	invocation      queue.LiquibaseInvocationRecord
	retireOperation func(*testing.T)
}

func newIssue174Failure(t *testing.T, stop string) *issue174FailureFixture {
	t.Helper()
	// Selected failure requires the completed planning authority as well as
	// the child. Reuse the genuine retained-plan/first-session transfer path.
	planned := newPlanningDBFixture(t, 0)
	planned.complete(t)
	planned.retireCapture(t)
	launch := planned.firstLaunch(t)
	db, q := planned.db, planned.q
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
	i := mainPathNextInvocation(t, q, s, launch.ExecutionDigest, "one", "failure-child")
	handoffCheck(t, q.RequestLiquibaseSessionExec(t.Context(), s, i, mainPathJournalUTC))
	_, err = q.CompleteLiquibaseSessionInvocation(t.Context(), s, i, queue.LiquibaseInvocationCompletion{ExitCode: 7, ManifestDigest: "sha256:" + strings.Repeat("e", 64), ManifestBytes: 500}, mainPathJournalUTC)
	handoffCheck(t, err)
	intent, err := q.SelectLiquibaseJobFailure(t.Context(), s.JobID, handoffFailure(), mainPathJournalUTC)
	handoffCheck(t, err)
	if stop != "none" {
		handoffCheck(t, q.RequestLiquibaseSessionRunnerStop(t.Context(), s))
	}
	if stop == "ack" || stop == "stopped" {
		handoffCheck(t, q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), s))
	}
	if stop == "stopped" {
		handoffCheck(t, q.MarkLiquibaseSessionRunnerStopped(t.Context(), s))
	}
	s, found, err := q.ReadLiquibaseSession(t.Context(), s.SessionID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("lost session")
	}
	clone, _, database, err := q.ReadLiquibaseSessionClone(t.Context(), s)
	handoffCheck(t, err)
	var file string
	handoffCheck(t, db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	return &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: db, peer: peer, q: q, session: s, clone: clone, database: database}, intent: intent, invocation: i, retireOperation: func(t *testing.T) {
		t.Helper()
		handoffCheck(t, planned.access.RetireOperation(t.Context(), planned.op))
	}}
}

func (f *issue174FailureFixture) save(t *testing.T) {
	t.Helper()
	handoffCheck(t, f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, mainPathJournalUTC))
}
func (f *issue174FailureFixture) physical(t *testing.T) {
	t.Helper()
	f.save(t)
	f.retireOperation(t)
	v := &issue174Absence{f: f.issue174DisposalFixture}
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, v, mainPathJournalUTC))
	handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, v, mainPathJournalUTC))
}

// issue174FailureReadConnector forwards actual SQLite operations and can refuse
// one authority read. A stream fault occurs after the real driver's Next, even
// for an empty owner collection; no synthetic successful row is manufactured.
type issue174FailureReadConnector struct {
	handoffReplyConnector
	fault, query string
	hits         int
}

var errIssue174FailureRead = errors.New("QF private fixture read refused")

func (c *issue174FailureReadConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174FailureReadConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174FailureReadConn struct {
	*handoffReplyConn
	control *issue174FailureReadConnector
}

func (c *issue174FailureReadConn) BeginTx(ctx context.Context, o driver.TxOptions) (driver.Tx, error) {
	if c.control.fault == "begin" {
		c.control.hits++
		return nil, errIssue174FailureRead
	}
	tx, err := c.handoffReplyConn.BeginTx(ctx, o)
	if err != nil {
		return nil, err
	}
	return &issue174FailureReadTx{Tx: tx, control: c.control}, nil
}
func (c *issue174FailureReadConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.handoffReplyConn.QueryContext(ctx, q, args)
	if err != nil {
		return nil, err
	}
	if c.control.query != "" && strings.Contains(q, c.control.query) {
		if c.control.fault == "query" {
			c.control.hits++
			_ = rows.Close()
			return nil, errIssue174FailureRead
		}
		if c.control.fault == "stream" {
			return &issue174FailureReadRows{Rows: rows, control: c.control}, nil
		}
	}
	return rows, nil
}

type issue174FailureReadTx struct {
	driver.Tx
	control *issue174FailureReadConnector
}

func (t *issue174FailureReadTx) Commit() error {
	err := t.Tx.Commit()
	if err == nil && t.control.fault == "commit" {
		t.control.hits++
		return errIssue174FailureRead
	}
	return err
}

type issue174FailureReadRows struct {
	driver.Rows
	control *issue174FailureReadConnector
}

func (r *issue174FailureReadRows) Next(values []driver.Value) error {
	err := r.Rows.Next(values)
	if r.control.hits == 0 {
		r.control.hits++
		return errIssue174FailureRead
	}
	return err
}

func (f *issue174FailureFixture) readFault(t *testing.T) (*queue.SQLiteStore, *issue174FailureReadConnector) {
	t.Helper()
	var file string
	handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
	c := &issue174FailureReadConnector{handoffReplyConnector: handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	return q, c
}

func TestIssue174SelectedFailureOwnerAuthority(t *testing.T) {
	for _, variant := range []string{"valid", "job", "digest", "canonical", "cancelled", "begin", "commit"} {
		t.Run(variant, func(t *testing.T) {
			f := newIssue174Failure(t, "stopped")
			before := mainPathJournalRows(t, f.peer)
			intent := f.intent
			q := f.q
			ctx := t.Context()
			var control *issue174FailureReadConnector
			switch variant {
			case "job":
				intent.JobID = "foreign"
			case "digest":
				intent.Digest = "sha256:" + strings.Repeat("f", 64)
			case "canonical":
				intent.CanonicalJSON = "{}"
			case "cancelled":
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			case "begin", "commit":
				q, control = f.readFault(t)
				control.fault = variant
			}
			owners, err := q.LoadLiquibaseFailureOwners(ctx, intent)
			if variant == "valid" {
				handoffCheck(t, err)
				if !reflect.DeepEqual(owners.Intent, f.intent) || len(owners.Clones) != 1 || owners.Clones[0].Plan != f.clone || len(owners.Sessions) != 1 || owners.Sessions[0] != f.session || len(owners.Invocations) != 1 || owners.Invocations[0].Completion == nil || owners.Invocations[0].Completion.ExitCode != 7 {
					t.Fatalf("incomplete owners: %+v", owners)
				}
			} else {
				if err == nil || !reflect.DeepEqual(owners, queue.LiquibaseFailureOwners{}) {
					t.Fatal("partial authority on refusal", err, owners)
				}
				if variant == "cancelled" {
					if !errors.Is(err, context.Canceled) {
						t.Fatal(err)
					}
				} else if !errors.Is(err, queue.ErrLiquibaseFinalization) {
					t.Fatal("unsafe read classification", err)
				}
				if strings.Contains(err.Error(), errIssue174FailureRead.Error()) {
					t.Fatal("private driver detail disclosed", err)
				}
			}
			if control != nil && control.hits != 1 {
				t.Fatal("fault not reached", control.hits)
			}
			f.unchanged(t, before)
		})
	}
	queries := []string{"FROM prepare_liquibase_job_finalizations", "FROM prepare_liquibase_finalization_store_format", "FROM prepare_jobs WHERE job_id=", "FROM prepare_clones WHERE job_id=", "FROM prepare_liquibase_sessions WHERE job_id=", "FROM prepare_step_attempts a LEFT JOIN", "FROM prepare_liquibase_invocations WHERE job_id=", "FROM managed_runtime_operations WHERE", "FROM prepare_liquibase_cache_restores WHERE"}
	for index, query := range queries {
		for _, mode := range []string{"query", "stream"} {
			t.Run(fmt.Sprintf("read_%d/%s", index, mode), func(t *testing.T) {
				f := newIssue174Failure(t, "stopped")
				before := mainPathJournalRows(t, f.peer)
				q, c := f.readFault(t)
				c.query = query
				control, err := q.LoadLiquibaseFailureOwners(t.Context(), f.intent)
				handoffCheck(t, err)
				if len(control.Sessions) != 1 {
					t.Fatal("positive read control incomplete")
				}
				c.fault = mode
				owners, err := q.LoadLiquibaseFailureOwners(t.Context(), f.intent)
				if !errors.Is(err, queue.ErrLiquibaseFinalization) || !reflect.DeepEqual(owners, queue.LiquibaseFailureOwners{}) || c.hits != 1 || strings.Contains(err.Error(), errIssue174FailureRead.Error()) {
					t.Fatal("read failure granted authority or leaked detail", err, c.hits, owners)
				}
				f.unchanged(t, before)
			})
		}
	}
}

func TestIssue174SelectedFailureDisposalAuthority(t *testing.T) {
	for _, variant := range []string{"valid", "none", "request", "ack", "generation", "runner", "clone", "intent", "contradictory-stop"} {
		t.Run(variant, func(t *testing.T) {
			stop := "stopped"
			if variant == "none" || variant == "request" || variant == "ack" {
				stop = variant
			}
			f := newIssue174Failure(t, stop)
			s, intent := f.session, f.intent
			q := f.q
			switch variant {
			case "generation":
				s.WorkerGeneration++
			case "runner":
				s.RunnerID = strings.Repeat("b", 64)
			case "clone":
				s.CloneID = "foreign"
			case "intent":
				intent.Digest = "sha256:" + strings.Repeat("f", 64)
			case "contradictory-stop":
				fault, c := f.readFault(t)
				q = fault
				c.lost = true
				c.field = "facts_digest"
			}
			before := mainPathJournalRows(t, f.peer)
			err := q.SaveLiquibaseSessionFailureDisposal(t.Context(), intent, s, mainPathJournalUTC)
			if variant == "valid" {
				handoffCheck(t, err)
				f.assertSaved(t, before)
				after := mainPathJournalRows(t, f.peer)
				handoffCheck(t, f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later))
				f.unchanged(t, after)
			} else {
				if err == nil {
					t.Fatal("invalid stopped owner saved disposal")
				}
				f.unchanged(t, before)
			}
		})
	}
}

// assertSaved checks every old table and the complete newly inserted rows.
// The retirement reference is server-generated: validate its format, then pin
// the opaque identity for all subsequent idempotence/settlement comparisons.
func (f *issue174FailureFixture) assertSaved(t *testing.T, before map[string]string) {
	t.Helper()
	after := mainPathJournalRows(t, f.peer)
	for table, rows := range before {
		if table != "prepare_liquibase_session_disposals" && table != "prepare_liquibase_capture_retirements" && after[table] != rows {
			t.Fatalf("save changed %s", table)
		}
	}
	for table, fields := range map[string]map[string]any{
		"prepare_liquibase_session_disposals":   {"session_id": f.session.SessionID, "reason": "selected_failure", "authority_ref": f.intent.Digest, "requested_at": mainPathJournalUTC, "runner_id": f.session.RunnerID, "db_runtime_id": f.database},
		"prepare_liquibase_capture_retirements": {"job_id": f.session.JobID, "task_id": f.invocation.Attempt.TaskID, "attempt_no": float64(f.invocation.Attempt.AttemptNo), "session_id": f.session.SessionID, "reason": "session_disposal", "requested_at": mainPathJournalUTC},
	} {
		rows := f.namedRows(t, table, after[table])
		if len(rows) != 1 {
			t.Fatal("wrong saved row count", table, len(rows))
		}
		for name, value := range rows[0] {
			if name == "retirement_ref" {
				ref, ok := value.(string)
				if !ok || !strings.HasPrefix(ref, "capture-disposal-") || len(ref) != len("capture-disposal-")+64 {
					t.Fatal("invalid retirement reference", value)
				}
				continue
			}
			if expected, ok := fields[name]; ok {
				if value != expected {
					t.Fatalf("%s.%s=%v want=%v", table, name, value, expected)
				}
			} else if value != nil {
				t.Fatalf("unexpected saved field %s.%s=%v", table, name, value)
			}
		}
	}
}

// namedRows preserves every column for complete logical inventory assertions.
func (f *issue174FailureFixture) namedRows(t *testing.T, table, raw string) []map[string]any {
	t.Helper()
	rs, err := f.peer.Query("SELECT * FROM " + table + " LIMIT 0")
	handoffCheck(t, err)
	columns, err := rs.Columns()
	handoffCheck(t, err)
	handoffCheck(t, rs.Close())
	var result []map[string]any
	for _, line := range strings.Split(raw, "\n") {
		if line == "" {
			continue
		}
		var values []any
		handoffCheck(t, json.Unmarshal([]byte(line), &values))
		row := map[string]any{}
		for i, column := range columns {
			row[column] = values[i]
		}
		result = append(result, row)
	}
	return result
}

func (f *issue174FailureFixture) assertRetired(t *testing.T, before map[string]string, at string) {
	t.Helper()
	after := mainPathJournalRows(t, f.peer)
	changes := map[string]map[string]any{"prepare_clones": {"phase": "released"}, "prepare_liquibase_sessions": {"runner_phase": "retired", "db_phase": "stopped", "retired_at": at, "cursor_image_id": nil, "cursor_state_id": nil}, "prepare_liquibase_invocations": {"retired_at": at}, "prepare_step_attempts": {"phase": "closed", "resolution": "discarded_clone"}}
	for table, raw := range before {
		if table == "prepare_attempt_evidence" {
			continue
		}
		fields, changed := changes[table]
		if !changed {
			if after[table] != raw {
				t.Fatalf("retirement changed unrelated history %s", table)
			}
			continue
		}
		oldRows, newRows := f.namedRows(t, table, raw), f.namedRows(t, table, after[table])
		if len(oldRows) == 0 || len(newRows) != len(oldRows) {
			t.Fatal("unexpected owner row count", table)
		}
		for _, row := range oldRows {
			if row["job_id"] != f.session.JobID {
				continue
			}
			if table == "prepare_step_attempts" && row["task_id"] != f.invocation.Attempt.TaskID {
				continue
			}
			for name, value := range fields {
				row[name] = value
			}
			if table == "prepare_step_attempts" && row["finished_at"] == nil {
				row["finished_at"] = at
			}
		}
		if !reflect.DeepEqual(oldRows, newRows) {
			t.Fatalf("incomplete owner retirement %s: got=%v want=%v", table, newRows, oldRows)
		}
	}
	oldEvidence := strings.Split(before["prepare_attempt_evidence"], "\n")
	newEvidence := strings.Split(after["prepare_attempt_evidence"], "\n")
	old := map[string]bool{}
	for _, line := range oldEvidence {
		old[line] = true
	}
	var additions []string
	for _, line := range newEvidence {
		if old[line] {
			delete(old, line)
		} else {
			additions = append(additions, line)
		}
	}
	if len(old) != 0 || len(additions) != 2 {
		t.Fatal("immutable evidence changed or extra observations", len(old), len(additions))
	}
	rows := f.namedRows(t, "prepare_attempt_evidence", strings.Join(additions, "\n"))
	kinds := map[string]bool{}
	for _, row := range rows {
		kind, _ := row["kind"].(string)
		kinds[kind] = true
		facts, _ := row["facts_json"].(string)
		digest := sha256.Sum256([]byte(facts))
		if row["facts_digest"] != "sha256:"+hex.EncodeToString(digest[:]) || row["job_id"] != f.session.JobID || row["task_id"] != f.invocation.Attempt.TaskID || row["attempt_no"] != float64(f.invocation.Attempt.AttemptNo) || row["worker_generation"] != float64(f.session.WorkerGeneration) || row["observed_at"] != at {
			t.Fatal("wrong evidence checksum/owner", row)
		}
		var envelope struct {
			Clone       string         `json:"clone_id"`
			Digest      string         `json:"execution_digest"`
			Observation map[string]any `json:"observation"`
		}
		handoffCheck(t, json.Unmarshal([]byte(facts), &envelope))
		if envelope.Clone != f.clone.ID || envelope.Digest != f.invocation.Attempt.ExecutionDigest || envelope.Observation["session_id"] != f.session.SessionID || envelope.Observation["runtime_id"] != f.database {
			t.Fatal("wrong disposal evidence identity", envelope)
		}
		if kind == "selected_failure_disposal" {
			o := envelope.Observation
			if o["outcome_digest"] != f.intent.Digest || o["runner_id"] != f.session.RunnerID || o["invocation_ref"] != f.invocation.InvocationRef || o["runtime_absent"] != float64(1) || o["executor_absent"] != float64(1) {
				t.Fatal("wrong selected failure evidence", o)
			}
			for field, wantKind := range map[string]string{"request_id": "termination_requested", "ack_id": "termination_acknowledged", "stop_id": "executor_inspection", "database_id": "db_quiescence"} {
				var gotKind string
				handoffCheck(t, f.peer.QueryRow("SELECT kind FROM prepare_attempt_evidence WHERE evidence_id=? AND job_id=? AND task_id=? AND attempt_no=?", o[field], f.session.JobID, f.invocation.Attempt.TaskID, f.invocation.Attempt.AttemptNo).Scan(&gotKind))
				if gotKind != wantKind {
					t.Fatal("wrong evidence link", field, gotKind)
				}
			}
		}
	}
	if !kinds["db_quiescence"] || !kinds["selected_failure_disposal"] {
		t.Fatal("missing disposal evidence", kinds)
	}
}

func TestIssue174SelectedFailureRetirement(t *testing.T) {
	f := newIssue174Failure(t, "stopped")
	f.save(t)
	f.retireOperation(t)
	v := &issue174Absence{f: f.issue174DisposalFixture}
	denied := errors.New("QF verifier refused")
	for _, stage := range []string{"database", "capture", "logical"} {
		t.Run(stage, func(t *testing.T) {
			before := mainPathJournalRows(t, f.peer)
			call := func(ctx context.Context, s queue.LiquibaseSessionRecord) error {
				switch stage {
				case "database":
					return f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, s, v, mainPathJournalUTC)
				case "capture":
					return f.q.RetireLiquibaseSessionPrivateCapture(ctx, s, v, mainPathJournalUTC)
				default:
					return f.q.DiscardSelectedLiquibaseFailureSession(ctx, f.intent, s, v, issue174Later)
				}
			}
			bad := f.session
			bad.WorkerGeneration++
			v.calls = 0
			if err := call(t.Context(), bad); err == nil || v.calls != 0 {
				t.Fatal("stale authority reached native verifier", err, v.calls)
			}
			f.unchanged(t, before)
			v.err = denied
			if err := call(t.Context(), f.session); !errors.Is(err, denied) || v.calls != 1 {
				t.Fatal("wrong verifier refusal", err, v.calls)
			}
			f.unchanged(t, before)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			v.err = nil
			v.cancel = cancel
			if err := call(ctx, f.session); !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled observation granted retirement", err)
			}
			f.unchanged(t, before)
			v.cancel = nil
			handoffCheck(t, call(t.Context(), f.session))
			if stage == "logical" {
				f.assertRetired(t, before, issue174Later)
				after := mainPathJournalRows(t, f.peer)
				calls := v.calls
				handoffCheck(t, call(t.Context(), f.session))
				if v.calls != calls {
					t.Fatal("repeat logical retirement invoked native verifier")
				}
				f.unchanged(t, after)
			} else {
				var resolution sql.NullString
				handoffCheck(t, f.peer.QueryRow("SELECT resolution FROM prepare_step_attempts WHERE job_id=? AND task_id=?", f.session.JobID, f.invocation.Attempt.TaskID).Scan(&resolution))
				if resolution.Valid {
					t.Fatal("physical retirement resolved SQL", resolution)
				}
			}
		})
	}
}

func TestIssue174SelectedFailureSettlement(t *testing.T) {
	for _, writer := range []string{"save", "retire"} {
		for _, fault := range []string{"statement", "busy", "lost-reply", "unreadable", "contradictory"} {
			t.Run(writer+"/"+fault, func(t *testing.T) {
				f := newIssue174Failure(t, "stopped")
				if writer == "retire" {
					f.physical(t)
				}
				before := mainPathJournalRows(t, f.peer)
				v := &issue174Absence{f: f.issue174DisposalFixture}
				q := f.q
				var control *handoffReplyConnector
				var release func()
				if fault == "statement" {
					statement := `CREATE TRIGGER qf_refuse BEFORE INSERT ON prepare_liquibase_capture_retirements BEGIN SELECT RAISE(ABORT,'QF statement refusal'); END`
					if writer == "retire" {
						statement = `CREATE TRIGGER qf_refuse BEFORE UPDATE OF runner_phase ON prepare_liquibase_sessions WHEN NEW.runner_phase='retired' BEGIN SELECT RAISE(ABORT,'QF statement refusal'); END`
					}
					_, err := f.db.Exec(statement)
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
				}
				// Retire first performs two read-only commits before its write. Arm
				// the lost-reply fault only when the external verifier has completed.
				probe := &issue174FailureSettlementProbe{issue174Absence: v, arm: control}
				if writer == "save" && control != nil {
					control.armed = true
				}
				var err error
				if writer == "save" {
					err = q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, mainPathJournalUTC)
				} else {
					err = q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, probe, issue174Later)
				}
				if release != nil {
					release()
				}
				wantCalls := 0
				if writer == "retire" {
					wantCalls = 1
				}
				if v.calls != wantCalls {
					t.Fatal("verifier retried during settlement", v.calls)
				}
				switch fault {
				case "statement":
					if err == nil {
						t.Fatal("statement refusal became success")
					}
					if writer == "save" && !strings.Contains(err.Error(), "QF statement refusal") {
						t.Fatal("wrong refusal boundary", err)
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
						t.Fatal("did not lose exactly one real commit response", control.commits, err)
					}
					if fault == "lost-reply" {
						handoffCheck(t, err)
					} else if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || control.reads == 0 {
						t.Fatal("unknown settlement became success", err, control.reads)
					}
					if writer == "save" {
						f.assertSaved(t, before)
					} else {
						f.assertRetired(t, before, issue174Later)
					}
				}
			})
		}
	}
}

// Arm only the effectful transaction, never the preliminary read transactions.
type issue174FailureSettlementProbe struct {
	*issue174Absence
	arm *handoffReplyConnector
}

func (p *issue174FailureSettlementProbe) VerifyReleasedLiquibaseSession(ctx context.Context, s queue.LiquibaseSessionRecord, c queue.ClonePlan, id string) error {
	err := p.issue174Absence.VerifyReleasedLiquibaseSession(ctx, s, c, id)
	if err == nil && p.arm != nil {
		p.arm.armed = true
	}
	return err
}
