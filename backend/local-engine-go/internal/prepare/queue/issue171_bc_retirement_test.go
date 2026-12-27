package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// BC3. A real suffix transfer allocates the successor. Cancellation accepted
// before its first effect is the only authority used here.
func TestIssue171BC3PlannedRetirement(t *testing.T) {
	ctx := t.Context()
	f, dir := issue171CacheOwnerFixture(t)
	next := issue171SuffixLaunch(t, f)
	f.retireOperation(t)
	probe := &issue174Absence{f: f.issue174DisposalFixture}
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, f.session, probe, mainPathJournalUTC))
	handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(ctx, f.session, probe, mainPathJournalUTC))
	handoffCheck(t, f.q.CommitLiquibaseSessionCacheSupersession(ctx, f.session, f.invocation, next.Session.StartID, &next, dir, "copy", probe, issue174Later))
	intent, err := f.q.RequestJobCancellation(ctx, f.session.JobID, issue174Later)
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
		return q.RetireCancelledCacheSuccessor(ctx, intent, f.invocation, next.Clone, s, verify, issue174Later)
	}
	before := mainPathJournalRows(t, f.peer)
	bad := s
	bad.WorkerGeneration++
	if f.q.RetireCancelledCacheSuccessor(ctx, intent, f.invocation, next.Clone, bad, verify, issue174Later) == nil || f.q.RetireCancelledCacheSuccessor(ctx, intent, f.invocation, next.Clone, s, nil, issue174Later) == nil || calls != 0 || !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
		t.Fatal("wrong owner admitted")
	}
	stale := intent
	stale.RequestedAt = mainPathJournalUTC
	wrong := next.Clone
	wrong.Ref += "-other"
	if f.q.RetireCancelledCacheSuccessor(ctx, stale, f.invocation, next.Clone, s, verify, issue174Later) == nil || f.q.RetireCancelledCacheSuccessor(ctx, intent, f.invocation, wrong, s, verify, issue174Later) == nil || calls != 0 {
		t.Fatal("stale request or clone")
	}
	blocked := errors.New("resource present or unavailable")
	if err := f.q.RetireCancelledCacheSuccessor(ctx, intent, f.invocation, next.Clone, s, func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error { return blocked }, issue174Later); !errors.Is(err, blocked) || !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
		t.Fatal("missing proof accepted", err)
	}
	bqRefusals(t, f.db, submit, bqContains("FROM prepare_liquibase_capture_slots WHERE session_id", "FROM prepare_liquibase_job_finalizations", "FROM prepare_liquibase_session_disposals WHERE session_id", "FROM prepare_liquibase_sessions WHERE job_id"), "query")
	bqRefusals(t, f.db, submit, bqContains("INSERT INTO prepare_liquibase_session_disposals", "UPDATE prepare_liquibase_session_disposals", "UPDATE prepare_clones", "UPDATE prepare_liquibase_sessions"), "exec", "exec-after")
	const update = "UPDATE prepare_liquibase_sessions SET runner_phase='retired'"
	bqCheckReply(t, f.db, submit, update, "SELECT json_array(reason,authority_ref", map[int]driver.Value{0: "[]"})
	for _, cut := range []durableSQLBoundary{
		{name: "refused", kind: "commit-before", afterSQL: update},
		{name: "lost", kind: "commit-after", afterSQL: update, reconcilesCommitReply: true},
		{name: "unreadable", kind: "commit-after", afterSQL: update, next: &durableSQLBoundary{kind: "query", sql: "SELECT selection.job_id"}},
	} {
		t.Run(cut.name, func(t *testing.T) {
			checkDurableSQLBoundary(t, f.db, cut, submit, submit, func(q *queue.SQLiteStore, _ *sql.DB) {
				got, ok, err := q.ReadLiquibaseSession(ctx, s.SessionID)
				if err != nil || !ok || got.RetiredAt == nil || *got.RetiredAt != issue174Later {
					t.Fatal("lost retirement", err)
				}
			})
		})
	}
	// The first complete writer wins while the other caller is inspecting names.
	if err := f.q.RetireCancelledCacheSuccessor(ctx, intent, f.invocation, next.Clone, s, func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error { return submit(f.q) }, issue174Later); err == nil {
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
