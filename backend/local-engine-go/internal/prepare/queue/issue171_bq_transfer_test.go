package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// BQ1–BQ6, issue171-b-coverage-2026-12-25. Observe a successful transaction
// on a private copy. Refuse each selected read (including repeated validation
// after a physical check) on another copy. Never record argument values.
func bqRefusals(t *testing.T, source *sql.DB, op func(*queue.SQLiteStore) error, filter func(string) bool, kinds ...string) {
	t.Helper()
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			trace := &sqliteBoundaryFault{kind: kind}
			var queries []string
			trace.match = func(s string, _ []driver.NamedValue) bool {
				if filter(s) {
					queries = append(queries, s)
				}
				return false
			}
			control, _, _ := copySQLiteFixtureWithFault(t, source, trace)
			trace.enabled = true
			handoffCheck(t, op(control))
			trace.enabled = false
			if len(queries) == 0 {
				t.Fatal("no authority checks reached")
			}
			fault := &sqliteBoundaryFault{kind: kind}
			writer, _, path := copySQLiteFixtureWithFault(t, source, fault)
			peer, err := sql.Open("sqlite", path)
			handoffCheck(t, err)
			defer peer.Close()
			before := mainPathJournalRows(t, peer)
			for i, query := range queries {
				t.Run(fmt.Sprintf("%03d", i+1), func(t *testing.T) {
					cursor := 0
					fault.match = func(s string, _ []driver.NamedValue) bool {
						if !filter(s) {
							return false
						}
						cursor++
						return cursor == i+1 && s == query
					}
					fault.fired = false
					fault.enabled = true
					err := op(writer)
					fault.enabled = false
					if !fault.fired || err == nil {
						t.Fatalf("boundary %.75s fired=%v err=%v", query, fault.fired, err)
					}
					if !reflect.DeepEqual(before, mainPathJournalRows(t, peer)) {
						t.Fatal("uncommitted change visible to peer")
					}
				})
			}
			handoffCheck(t, op(writer))
		})
	}
}

func bqContains(parts ...string) func(string) bool {
	return func(s string) bool {
		for _, part := range parts {
			if strings.Contains(s, part) {
				return true
			}
		}
		return false
	}
}

type bqVerify func() error

func (v bqVerify) VerifyReleasedLiquibaseSession(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan, string) error {
	return v()
}

// BQ1. The source remains pinned until a complete matching transfer. Probe
// refusal and a concurrent winner are distinct from a missing target.
func TestIssue171BQ1Transfer(t *testing.T) {
	f, dir := issue171CacheOwnerFixture(t)
	ctx := t.Context()
	next := issue171SuffixLaunch(t, f)
	target := next.Session.StartID
	probe := &issue174Absence{f: f.issue174DisposalFixture}
	submit := func(q *queue.SQLiteStore, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, n *queue.LiquibaseSessionLaunch, path string, v queue.LiquibaseSessionAbsenceVerifier) error {
		return q.CommitLiquibaseSessionCacheSupersession(ctx, s, i, target, n, path, "copy", v, issue174Later)
	}
	run := func(q *queue.SQLiteStore) error { return submit(q, f.session, f.invocation, &next, dir, probe) }
	if run(f.q) == nil {
		t.Fatal("transferred before cleanup")
	}
	f.retireOperation(t)
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, f.session, probe, mainPathJournalUTC))
	if run(f.q) == nil {
		t.Fatal("transferred before private retirement")
	}
	handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(ctx, f.session, probe, mainPathJournalUTC))
	before := mainPathJournalRows(t, f.peer)
	for _, cut := range []string{"runner", "session", "attempt", "target-position", "source", "generation", "task", "binding", "no-successor", "missing-marker", "no-proof", "failed-proof"} {
		t.Run(cut, func(t *testing.T) {
			s, i, n, path := f.session, f.invocation, next, dir
			replacement := &n
			var v queue.LiquibaseSessionAbsenceVerifier = probe
			switch cut {
			case "runner":
				s.RunnerID = strings.Repeat("a", 64)
			case "session":
				s.SessionID += "x"
			case "attempt":
				i.Attempt.AttemptNo++
			case "target-position":
				n.Session.StartPosition++
			case "source":
				n.Clone.SourceStateID = strings.Repeat("f", 64)
			case "generation":
				n.Clone.Generation++
			case "task":
				n.FirstTaskID = "one"
			case "binding":
				n.ExecutionDigest = pgDigest("f")
			case "no-successor":
				replacement = nil
			case "missing-marker":
				path = t.TempDir()
			case "no-proof":
				v = nil
			case "failed-proof":
				v = bqVerify(func() error { return errors.New("absence unavailable") })
			}
			if submit(f.q, s, i, replacement, path, v) == nil || !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
				t.Fatal("invalid transfer changed authority")
			}
		})
	}
	bqRefusals(t, f.db, run, bqContains("FROM prepare_liquibase_invocations child", "SELECT coalesce(lineage_ref", "FROM prepare_clones WHERE job_id", "FROM managed_runtime_operations", "SELECT d.reason", "SELECT selection.job_id", "max(clone_generation)", "SELECT t.task_id,b.execution_digest", "SELECT execution_fingerprint FROM liquibase_job_bindings"), "query")
	called := 0
	handoffCheck(t, submit(f.q, f.session, f.invocation, &next, dir, bqVerify(func() error { called++; return run(f.q) })))
	if called != 1 {
		t.Fatal("concurrent transfer not reached")
	}
	after := mainPathJournalRows(t, f.peer)
	bad := next
	bad.Session.StartPosition++
	if submit(f.q, f.session, f.invocation, &bad, dir, nil) == nil {
		t.Fatal("retry accepted a different successor")
	}
	handoffCheck(t, submit(f.q, f.session, f.invocation, &next, "", nil))
	if !reflect.DeepEqual(after, mainPathJournalRows(t, f.peer)) {
		t.Fatal("repeated transfer changed history")
	}
	bqHistory(t, f, true)
}

// BQ4. Corrupt only a returned field. The independent database stays intact.
func bqHistory(t *testing.T, f *issue174FailureFixture, transferred bool) {
	t.Helper()
	read := func(q *queue.SQLiteStore) error {
		h, ok, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), f.session.JobID, "one", 1)
		if err != nil {
			if ok || !reflect.DeepEqual(h, queue.LiquibaseCacheSelectionHistory{}) {
				t.Fatal("partial authority returned")
			}
			return err
		}
		if !ok || transferred != (h.SuccessorSession != nil) || transferred == (h.Release != nil) {
			t.Fatal("history control")
		}
		return nil
	}
	handoffCheck(t, read(f.q))
	bqRefusals(t, f.db, read, bqContains("SELECT execution_fingerprint FROM liquibase_job_bindings", "SELECT d.reason", "SELECT created_at FROM prepare_clones", "SELECT t.task_id,b.execution_digest", "SELECT status,finished_at", "FROM prepare_liquibase_job_finalizations", "FROM prepare_liquibase_capture_retirements"), "query", "rows")
	fields := []struct {
		sql   string
		field int
		value driver.Value
	}{
		{"SELECT execution_fingerprint FROM liquibase_job_bindings", 0, "invalid"},
		{"SELECT d.reason", 3, strings.Repeat("0", 64)},
		{"SELECT d.reason", 0, "final_published"},
	}
	if transferred {
		fields = append(fields, struct {
			sql   string
			field int
			value driver.Value
		}{"SELECT t.task_id,b.execution_digest", 1, "invalid"})
	} else {
		fields = append(fields, struct {
			sql   string
			field int
			value driver.Value
		}{"SELECT status,finished_at", 0, "running"})
	}
	before := mainPathJournalRows(t, f.peer)
	for _, field := range fields {
		q, c := issue174ObserveFields(t, f, &sqlitedriver.Driver{}, field.sql, map[int]driver.Value{field.field: field.value})
		if read(q) == nil || c.hits == 0 {
			t.Fatal("inconsistent observation accepted", field.sql, field.field)
		}
	}
	if !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
		t.Fatal("history reader changed rows")
	}
}

func TestIssue171BQ4Released(t *testing.T) {
	f := issue171SelectedFailureFixture(t)
	f.physical(t)
	handoffCheck(t, f.q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, &issue174Absence{f: f.issue174DisposalFixture}, issue174Later))
	confirmed, err := f.q.ConfirmProjectionsRemoved(t.Context(), f.intent, &issue174MatrixProjections{f: f}, issue174Later)
	handoffCheck(t, err)
	handoffCheck(t, f.q.CommitFinalization(t.Context(), confirmed, issue174Later, "2026-12-15T00:00:00Z"))
	bqHistory(t, f, false)
}
