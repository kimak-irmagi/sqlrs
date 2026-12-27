package queue_test

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// BQ2. A real suffix transfer allocates the successor. A failure committed
// before its first effect is the only authority used here.
func TestIssue171BQ2PlannedRetirement(t *testing.T) {
	ctx := t.Context()
	f, dir := issue171CacheOwnerFixture(t)
	next := issue171SuffixLaunch(t, f)
	f.retireOperation(t)
	probe := &issue174Absence{f: f.issue174DisposalFixture}
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, f.session, probe, mainPathJournalUTC))
	handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(ctx, f.session, probe, mainPathJournalUTC))
	handoffCheck(t, f.q.CommitLiquibaseSessionCacheSupersession(ctx, f.session, f.invocation, next.Session.StartID, &next, dir, "copy", probe, issue174Later))
	intent, err := f.q.SelectLiquibaseJobFailure(ctx, f.session.JobID, handoffFailure(), issue174Later)
	handoffCheck(t, err)
	s, ok, err := f.q.ReadLiquibaseSession(ctx, next.Session.SessionID)
	if err != nil || !ok || s.RunnerPhase != "planned" {
		t.Fatal("missing planned session", err)
	}
	calls := 0
	verify := func(_ context.Context, actual queue.LiquibaseSessionRecord, c queue.ClonePlan) error {
		calls++
		if !reflect.DeepEqual(actual, s) || c != next.Clone {
			t.Fatal("wrong inspection target")
		}
		return nil
	}
	submit := func(q *queue.SQLiteStore) error {
		return q.RetireUnmaterializedLiquibaseFailureSession(ctx, intent, s, verify, issue174Later)
	}
	before := mainPathJournalRows(t, f.peer)
	bad := s
	bad.WorkerGeneration++
	if f.q.RetireUnmaterializedLiquibaseFailureSession(ctx, intent, bad, verify, issue174Later) == nil || f.q.RetireUnmaterializedLiquibaseFailureSession(ctx, intent, s, nil, issue174Later) == nil || calls != 0 || !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
		t.Fatal("wrong owner admitted")
	}
	bqRefusals(t, f.db, submit, bqContains("FROM prepare_liquibase_capture_slots WHERE session_id", "FROM prepare_liquibase_job_finalizations", "FROM prepare_liquibase_session_disposals WHERE session_id", "FROM prepare_liquibase_sessions WHERE job_id"), "query")
	bqRefusals(t, f.db, submit, bqContains("INSERT INTO prepare_liquibase_session_disposals", "UPDATE prepare_liquibase_session_disposals", "UPDATE prepare_clones", "UPDATE prepare_liquibase_sessions"), "exec", "exec-after")
	// The first complete writer wins while the other caller is inspecting names.
	if err := f.q.RetireUnmaterializedLiquibaseFailureSession(ctx, intent, s, func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error { return submit(f.q) }, issue174Later); err == nil {
		t.Fatal("stale inventory accepted")
	}
	retired := mainPathJournalRows(t, f.peer)
	originalCalls := calls
	handoffCheck(t, submit(f.q))
	if calls != originalCalls || !reflect.DeepEqual(retired, mainPathJournalRows(t, f.peer)) {
		t.Fatal("repeated physical check or mutated retirement")
	}
	bqRefusals(t, f.db, submit, bqContains("FROM prepare_liquibase_session_disposals WHERE session_id"), "query")
}

// BQ3. The retained preview is classified without transferring it.
func TestIssue171BQ3FirstLaunch(t *testing.T) {
	p := newPlanningDBFixture(t, 0)
	p.complete(t)
	p.retireCapture(t)
	launch := p.firstLaunch(t)
	job := launch.Session.JobID
	point, found, err := p.q.LoadLiquibaseFirstLaunch(t.Context(), job)
	if err != nil || !found || point.Retained == nil || point.Task.TaskID != launch.FirstTaskID || point.Job.JobID != job || point.Execution.ExecutionFingerprint != launch.Session.ExecutionFingerprint {
		t.Fatal("missing retained preview", found, err)
	}
	read := func(q *queue.SQLiteStore) error {
		got, found, err := q.LoadLiquibaseFirstLaunch(t.Context(), job)
		if err == nil && (!found || !reflect.DeepEqual(got, point)) {
			t.Fatal("first launch changed")
		}
		return err
	}
	bqRefusals(t, p.db, read, func(query string) bool { return strings.HasPrefix(query, "SELECT") || strings.HasPrefix(query, "WITH") }, "query", "rows")
	_, err = p.q.RequestJobCancellation(t.Context(), job, issue174Later)
	handoffCheck(t, err)
	got, ok, err := p.q.LoadLiquibaseFirstLaunch(t.Context(), job)
	if err != nil || ok || !reflect.DeepEqual(got, queue.LiquibaseFirstLaunch{}) {
		t.Fatal("cancellation granted first launch", err)
	}
}

// BQ5, issue171-b-coverage-2026-12-25. Save the original disposal once,
// including when SQLite committed but the client lost the response.
func TestIssue171BQ5Disposal(t *testing.T) {
	f := issue171NewSelectionFixture(t)
	ctx := t.Context()
	_, err := f.q.CompleteLiquibaseSessionInvocation(ctx, f.session, f.invocation, queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: pgDigest("e"), ManifestBytes: 500}, mainPathJournalUTC)
	handoffCheck(t, err)
	handoffCheck(t, f.q.RequestLiquibaseSessionRunnerStop(ctx, f.session))
	handoffCheck(t, f.q.AcknowledgeLiquibaseSessionRunnerStop(ctx, f.session))
	handoffCheck(t, f.q.MarkLiquibaseSessionRunnerStopped(ctx, f.session))
	f.session.RunnerPhase = "stopped"
	op := func(q *queue.SQLiteStore) error {
		return q.SaveLiquibaseSessionCacheDisposal(ctx, f.session, f.invocation, issue174Later)
	}
	if op(f.q) == nil {
		t.Fatal("no selection")
	}
	_, err = f.q.SelectLiquibaseCacheTarget(ctx, f.session, f.invocation, f.target, f.dir, "copy", mainPathJournalUTC)
	handoffCheck(t, err)
	verify := func(q *queue.SQLiteStore, db *sql.DB) {
		var reason, runner, at string
		handoffCheck(t, db.QueryRow("SELECT reason,runner_id,requested_at FROM prepare_liquibase_session_disposals WHERE session_id=?", f.session.SessionID).Scan(&reason, &runner, &at))
		if reason != "cache_selected" || runner != f.session.RunnerID || at != issue174Later {
			t.Fatal("disposal changed")
		}
	}
	for _, cut := range []durableSQLBoundary{
		{name: "control"}, {name: "refused", kind: "commit-before"}, {name: "lost", kind: "commit-after", reconcilesCommitReply: true},
		{name: "selection-unavailable", kind: "commit-after", next: &durableSQLBoundary{kind: "query", sql: "SELECT selection.job_id"}},
		{name: "disposal-unavailable", kind: "commit-after", next: &durableSQLBoundary{kind: "query", sql: "SELECT d.reason"}},
	} {
		t.Run(cut.name, func(t *testing.T) { checkDurableSQLBoundary(t, f.db, cut, op, op, verify) })
	}
	bqRefusals(t, f.db, op, bqContains("SELECT"), "query")
	bqRefusals(t, f.db, op, bqContains("INSERT INTO prepare_liquibase_session_disposals"), "exec-after")
	_, err = f.q.RequestJobCancellation(ctx, f.session.JobID, issue174Later)
	handoffCheck(t, err)
	if op(f.q) == nil {
		t.Fatal("cancellation granted new disposal")
	}
}
