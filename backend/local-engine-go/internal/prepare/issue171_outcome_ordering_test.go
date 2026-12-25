package prepare

import (
	"context"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// The observer signals actual public cancellation only after the selected
// production transaction returns. It never writes an outcome or lifecycle row.
type issue171CancellationOrder struct {
	*queue.SQLiteStore
	job, cut string
	arrive   func()
}

func (q *issue171CancellationOrder) SelectLiquibaseCacheTarget(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target, dir, kind, at string) (queue.LiquibaseCacheSelection, error) {
	v, err := q.SQLiteStore.SelectLiquibaseCacheTarget(ctx, s, i, target, dir, kind, at)
	if err == nil && s.JobID == q.job && q.cut == "cancellation-before-transfer/selection" {
		q.arrive()
	}
	return v, err
}

func (q *issue171CancellationOrder) SaveLiquibaseSessionCacheDisposal(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, at string) error {
	err := q.SQLiteStore.SaveLiquibaseSessionCacheDisposal(ctx, s, i, at)
	if err == nil && s.JobID == q.job && q.cut == "cancellation-before-transfer/disposal" {
		q.arrive()
	}
	return err
}

func (q *issue171CancellationOrder) CommitLiquibaseSessionCacheSupersession(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, target string, next *queue.LiquibaseSessionLaunch, dir, kind string, verifier queue.LiquibaseSessionAbsenceVerifier, at string) error {
	err := q.SQLiteStore.CommitLiquibaseSessionCacheSupersession(ctx, s, i, target, next, dir, kind, verifier, at)
	if err == nil && s.JobID == q.job && q.cut == "transfer-before-cancellation" {
		q.arrive()
	}
	return err
}

// B05 connects committed transaction order with actual cancellation, original
// child observations and terminal release through a real normal worker. The
// runtime double proves control flow only, not native execution or absence.
// Requirements: issue171-delivery-plan-2026-12-13.md section 4B, CS07/LC13.
func TestIssue171B05OutcomeOrdering(t *testing.T) {
	for _, cut := range []string{"cancellation-before-selection", "cancellation-before-transfer/selection", "cancellation-before-transfer/disposal", "transfer-before-cancellation"} {
		t.Run(cut, func(t *testing.T) {
			m, p, job, db, r := newIssue174Workflow(t)
			base := m.queue.(*queue.SQLiteStore)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			runner := m.registerRunner(job, cancel)
			defer func() { close(runner.done); m.unregisterRunner(job) }()
			accepted := 0
			var originalDisposal []any
			arrive := func() {
				if cut == "cancellation-before-transfer/disposal" {
					var reason, key, at string
					if err := db.QueryRow(`SELECT d.reason,d.authority_ref,d.requested_at FROM prepare_liquibase_session_disposals d JOIN prepare_liquibase_sessions s USING(session_id) WHERE s.job_id=?`, job).Scan(&reason, &key, &at); err != nil {
						t.Fatal(err)
					}
					originalDisposal = []any{reason, key, at}
				}
				_, found, ok, err := m.Cancel(job)
				if err != nil || !found || !ok {
					t.Fatal("public cancellation was not accepted", err)
				}
				accepted++
			}
			m.queue = &issue171CancellationOrder{SQLiteStore: base, job: job, cut: cut, arrive: arrive}
			triggered := false
			r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
				if triggered || id.JobID != job || id.TaskID != "execute-2" {
					return
				}
				triggered = true
				donorJob := job + "-order-donor"
				donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
				if outcome := runIssue174Workflow(t, m, donor, donorJob); outcome != preparecost.Succeeded {
					t.Fatal("real independent donor failed", outcome)
				}
				if cut == "cancellation-before-selection" {
					arrive()
				}
			}
			outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, runner, p, job)
			status, found := m.Get(job)
			if !triggered || accepted != 1 || !found || outcome != preparecost.Cancelled || status.Status != StatusFailed || status.Error == nil || status.Error.Code != "cancelled" || status.Result != nil {
				t.Fatal("transaction ordering did not preserve accepted cancellation", outcome, accepted, status.Status, status.Error)
			}
			var live int
			if err := db.QueryRow(`SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=? AND retired_at IS NULL`, job).Scan(&live); err != nil || live != 0 {
				t.Fatal("cancelled owner not retired", live, err)
			}
			selection, found, err := base.LoadLiquibaseCacheTarget(t.Context(), job, "execute-2", 1)
			if cut == "cancellation-before-selection" {
				if err != nil || found {
					t.Fatal("cancellation fabricated cache selection", err)
				}
			} else {
				if err != nil || !found {
					t.Fatal("committed selection lost", err)
				}
				if cut == "transfer-before-cancellation" {
					if selection.TransferredAt == nil || selection.ReleasedAt != nil {
						t.Fatal("cancellation rewrote transferred disposition")
					}
				} else if selection.TransferredAt != nil || selection.ReleasedAt == nil {
					t.Fatal("terminal cancellation did not release its active selection")
				}
			}
			if originalDisposal != nil {
				var reason, key, at string
				if err := db.QueryRow(`SELECT d.reason,d.authority_ref,d.requested_at FROM prepare_liquibase_session_disposals d JOIN prepare_liquibase_sessions s USING(session_id) WHERE s.job_id=?`, job).Scan(&reason, &key, &at); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(originalDisposal, []any{reason, key, at}) {
					t.Fatal("cancellation replaced original cache disposal authority")
				}
			}
			var completed, exitZero int
			if err := db.QueryRow(`SELECT count(complete_at),count(CASE WHEN exit_code=0 THEN 1 END) FROM prepare_liquibase_invocations WHERE job_id=? AND task_id='execute-2'`, job).Scan(&completed, &exitZero); err != nil {
				t.Fatal(err)
			}
			want := 1
			if cut == "cancellation-before-selection" {
				want = 0
			}
			// The donor reuses the two already published original prefixes and
			// executes only its last child: three original calls plus one donor.
			if completed != want || exitZero != want || r.invocations != 4 || len(r.containers) != 0 || len(r.databases) != 1 {
				t.Fatal("cancellation fabricated an exit, replayed SQL or leaked a private owner", completed, exitZero, r.invocations, len(r.containers), len(r.databases))
			}
		})
	}
}
