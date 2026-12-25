package prepare

import (
	"context"
	"errors"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// B05 / CS07. Both writers see an already admitted selection. Their commit
// order alone decides the outcome. Repeat the losing observation after cleanup.
func TestIssue171B05CompetingOutcomes(t *testing.T) {
	m, p, job, db, r := newIssue174Workflow(t)
	base := m.queue.(*queue.SQLiteStore)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runner := m.registerRunner(job, cancel)
	defer func() { close(runner.done); m.unregisterRunner(job) }()
	failure := finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "storage_unavailable", Message: "application storage failure"}}
	var saved queue.FinalizationSnapshot
	var cancelled bool
	var winner string
	m.queue = &issue171CancellationOrder{SQLiteStore: base, job: job, cut: "cancellation-before-transfer/selection", arrive: func() {
		start := make(chan struct{})
		a, b := make(chan error, 1), make(chan error, 1)
		at := m.normalTimestamp()
		go func() {
			<-start
			var err error
			saved, err = base.SelectLiquibaseJobFailure(t.Context(), job, failure, at)
			a <- err
		}()
		go func() { <-start; var err error; _, _, cancelled, err = m.Cancel(job); b <- err }()
		close(start)
		failErr, cancelErr := <-a, <-b
		switch {
		case failErr == nil && errors.Is(cancelErr, queue.ErrJobCancellationRejected) && !cancelled:
			winner = "storage_unavailable"
		case errors.Is(failErr, queue.ErrLiquibaseFinalization) && cancelErr == nil && cancelled:
			winner = "cancelled"
		default:
			t.Fatal("expected one durable outcome", failErr, cancelErr, cancelled)
		}
	}}
	r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
		if id.JobID != job || id.TaskID != "execute-2" {
			return
		}
		donor := job + "-competing"
		request := admitIssue174WorkflowAgain(t, m, p, donor, "prepare")
		if runIssue174Workflow(t, m, request, donor) != preparecost.Succeeded {
			t.Fatal("donor failed")
		}
	}
	outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, runner, p, job)
	status, found := m.Get(job)
	if !found || winner == "" || status.Status != StatusFailed || status.Result != nil || status.Error == nil || status.Error.Code != winner || cancelled && outcome != preparecost.Cancelled || !cancelled && outcome != preparecost.Failed {
		t.Fatal("wrong winner", winner, status.Error, outcome)
	}
	if cancelled {
		if _, err := base.SelectLiquibaseJobFailure(t.Context(), job, failure, m.normalTimestamp()); !errors.Is(err, queue.ErrLiquibaseFinalization) {
			t.Fatal("late failure", err)
		}
	} else {
		if _, err := base.RequestJobCancellation(t.Context(), job, m.normalTimestamp()); !errors.Is(err, queue.ErrJobCancellationRejected) {
			t.Fatal("late cancellation", err)
		}
		got, ok, err := base.LoadFinalization(t.Context(), job)
		if err != nil || !ok || got.Digest != saved.Digest || got.CanonicalJSON != saved.CanonicalJSON || got.CreatedAt != saved.CreatedAt {
			t.Fatal("failure changed", err)
		}
	}
	h, ok, err := base.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-2", 1)
	if err != nil || !ok || h.Selection.ReleasedAt == nil || h.Selection.TransferredAt != nil || h.OriginalInvocation.Completion == nil || h.OriginalInvocation.Completion.ExitCode != 0 {
		t.Fatal("lost release or child", err)
	}
	var active int
	if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=? AND retired_at IS NULL", job).Scan(&active); err != nil || active != 0 || r.invocations != 4 {
		t.Fatal("live session or SQL replay", active, r.invocations, err)
	}
}
