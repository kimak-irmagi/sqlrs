package queue_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// BQ6. The original invocation was requested before failure selection.
// An authorized late completion records its own result, never a new outcome.
func TestIssue171BQ6LateCompletion(t *testing.T) {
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

	ctx := t.Context()
	intent, err := q.SelectLiquibaseJobFailure(ctx, s.JobID, handoffFailure(), mainPathJournalUTC)
	handoffCheck(t, err)
	owners, err := q.LoadLiquibaseFailureOwners(ctx, intent)
	handoffCheck(t, err)
	if len(owners.Invocations) != 1 || owners.Invocations[0].Completion != nil {
		t.Fatal("failure fabricated child completion")
	}
	late := queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: pgDigest("e"), ManifestBytes: 500}
	first, err := q.CompleteLiquibaseSessionInvocation(ctx, s, i, late, issue174Later)
	handoffCheck(t, err)
	again, err := q.CompleteLiquibaseSessionInvocation(ctx, s, i, late, "2026-12-25T00:00:00Z")
	if err != nil || first <= 0 || first != again {
		t.Fatal("late evidence replaced", err)
	}
	late.ExitCode = 7
	if _, err := q.CompleteLiquibaseSessionInvocation(ctx, s, i, late, issue174Later); err == nil {
		t.Fatal("contradictory result accepted")
	}
	saved, found, err := q.LoadFinalization(ctx, s.JobID)
	if err != nil || !found || !reflect.DeepEqual(saved, intent) {
		t.Fatal("outcome replaced", err)
	}
	owners, err = q.LoadLiquibaseFailureOwners(ctx, intent)
	handoffCheck(t, err)
	if len(owners.Invocations) != 1 || owners.Invocations[0].Completion == nil || owners.Invocations[0].Completion.ExitCode != 0 || owners.Invocations[0].CompleteAt == nil || *owners.Invocations[0].CompleteAt != issue174Later {
		t.Fatal("first completion changed")
	}
}
