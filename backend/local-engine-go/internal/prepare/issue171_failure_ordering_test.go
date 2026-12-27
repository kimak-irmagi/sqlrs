package prepare

import (
	"context"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// Select an application failure with the real guarded outcome writer after
// the chosen transaction. This is metadata/concurrency qualification: the
// original child remains genuinely zero-exit; no failed SQL is fabricated.
type issue171FailureOrder struct {
	*queue.SQLiteStore
	job, cut      string
	selectFailure func()
}

func (q *issue171FailureOrder) SelectLiquibaseCacheTarget(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target, dir, kind, at string) (queue.LiquibaseCacheSelection, error) {
	v, err := q.SQLiteStore.SelectLiquibaseCacheTarget(ctx, s, i, target, dir, kind, at)
	if err == nil && s.JobID == q.job && q.cut == "failure-before-transfer/selection" {
		q.selectFailure()
	}
	return v, err
}
func (q *issue171FailureOrder) SaveLiquibaseSessionCacheDisposal(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, at string) error {
	err := q.SQLiteStore.SaveLiquibaseSessionCacheDisposal(ctx, s, i, at)
	if err == nil && s.JobID == q.job && q.cut == "failure-before-transfer/disposal" {
		q.selectFailure()
	}
	return err
}
func (q *issue171FailureOrder) CommitLiquibaseSessionCacheSupersession(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target string, next *queue.LiquibaseSessionLaunch, dir, kind string, v queue.LiquibaseSessionAbsenceVerifier, at string) error {
	err := q.SQLiteStore.CommitLiquibaseSessionCacheSupersession(ctx, s, i, target, next, dir, kind, v, at)
	if err == nil && s.JobID == q.job && q.cut == "transfer-before-failure" {
		q.selectFailure()
	}
	return err
}

// B05 preserves an independently committed failure and original child facts
// across selected/physical/transfer boundaries. Two complete normal producers
// create all plans, outputs and runtime ownership; SQL/runtime are ordinary
// doubles and do not claim native authority or worker-death qualification.
// Requirements: issue171 delivery plan section 4B, CS07/JF03/JF04/LC13.
func TestIssue171B05FailureOrdering(t *testing.T) {
	for _, cut := range []string{"failure-before-selection", "failure-before-transfer/selection", "failure-before-transfer/disposal", "transfer-before-failure"} {
		t.Run(cut, func(t *testing.T) {
			m, p, job, db, r := newIssue174Workflow(t)
			base := m.queue.(*queue.SQLiteStore)
			if cut == "failure-before-selection" {
				r.childExitAt, r.childExitCode = 3, 7
			}
			selected := 0
			var original queue.FinalizationSnapshot
			selectFailure := func() {
				var err error
				original, err = base.SelectLiquibaseJobFailure(t.Context(), job, finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "storage_unavailable", Message: "application storage failure"}}, m.normalTimestamp())
				if err != nil {
					t.Fatal("guarded application failure not selected", err)
				}
				selected++
			}
			m.queue = &issue171FailureOrder{SQLiteStore: base, job: job, cut: cut, selectFailure: selectFailure}
			triggered := false
			r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
				if triggered || id.JobID != job || id.TaskID != "execute-2" {
					return
				}
				triggered = true
				donorJob := job + "-failure-order-donor"
				donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
				if outcome := runIssue174Workflow(t, m, donor, donorJob); outcome != preparecost.Succeeded {
					t.Fatal("real independent donor failed", outcome)
				}
			}
			outcome := runIssue174Workflow(t, m, p, job)
			status, found := m.Get(job)
			wantCode := "storage_unavailable"
			if cut == "failure-before-selection" {
				wantCode = "liquibase_failed"
			}
			if !triggered || !found || outcome != preparecost.Failed || status.Status != StatusFailed || status.Error == nil || status.Error.Code != wantCode || status.Result != nil {
				t.Fatal("selected failure lost to another route", outcome, status.Status, status.Error)
			}
			final, found, err := base.LoadFinalization(t.Context(), job)
			if err != nil || !found || final.Outcome.Kind != finalizationcodec.Failure {
				t.Fatal("terminal failure missing", err)
			}
			if cut != "failure-before-selection" && (selected != 1 || final.Digest != original.Digest || final.CanonicalJSON != original.CanonicalJSON || final.CreatedAt != original.CreatedAt) {
				t.Fatal("normal worker replaced selected failure")
			}
			choice, found, err := base.LoadLiquibaseCacheTarget(t.Context(), job, "execute-2", 1)
			if cut == "failure-before-selection" {
				if err != nil || found {
					t.Fatal("failed child fabricated a selection", err)
				}
			} else {
				if err != nil || !found {
					t.Fatal("committed selection lost", err)
				}
				if cut == "transfer-before-failure" {
					if choice.TransferredAt == nil || choice.ReleasedAt != nil {
						t.Fatal("failure rewrote transfer disposition")
					}
				} else if choice.ReleasedAt == nil || choice.TransferredAt != nil {
					t.Fatal("failure failed to release original choice")
				}
			}
			var live, completed, exit int
			if err := db.QueryRow(`SELECT (SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=?1 AND retired_at IS NULL),(SELECT count(complete_at) FROM prepare_liquibase_invocations WHERE job_id=?1 AND task_id='execute-2'),(SELECT exit_code FROM prepare_liquibase_invocations WHERE job_id=?1 AND task_id='execute-2')`, job).Scan(&live, &completed, &exit); err != nil {
				t.Fatal(err)
			}
			wantExit := 0
			if cut == "failure-before-selection" {
				wantExit = 7
			}
			if live != 0 || completed != 1 || exit != wantExit || r.invocations != 4 || len(r.containers) != 0 || len(r.databases) != 1 {
				t.Fatal("failure fabricated SQL, started work or leaked owners", live, completed, exit, r.invocations, len(r.containers), len(r.databases))
			}
		})
	}
}
