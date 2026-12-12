// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"fmt"
	"testing"

	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// W03 uses the connected W01 history and real failure/cancellation writers.
// It never infers a child result from a failed transport. Native counterparts
// remain the unchanged explicit Docker workflow tests.
func TestIssue174ConnectedFailureCancellation(t *testing.T) {
	for _, kind := range []string{"failure", "cancelled", "unknown"} {
		for _, child := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/child_%d", kind, child), func(t *testing.T) {
				m, p, job, db, r := newIssue174Workflow(t)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				switch kind {
				case "failure":
					r.childExitAt, r.childExitCode = child, 7
				case "unknown":
					r.uncertainAt = child
				case "cancelled":
					r.afterInvoke = func(engineRuntime.StepCaptureIdentity) {
						if r.invocations == child {
							_, found, accepted, err := m.Cancel(job)
							if err != nil || !found || !accepted {
								t.Fatal("exact cancellation was not accepted", err)
							}
						}
					}
				}
				runner := m.registerRunner(job, cancel)
				defer func() { close(runner.done); m.unregisterRunner(job) }()
				outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, runner, p, job)
				status, found := m.Get(job)
				if !found || status.Result != nil || status.CacheExplainResult != nil || status.Error == nil || r.invocations != child || r.passwords != 0 {
					t.Fatal("wrong connected failure boundary", kind, outcome, status.Error, r.invocations)
				}
				var published int
				if err := db.QueryRow(`SELECT count(*) FROM prepare_step_attempts WHERE job_id=? AND resolution='published'`, job).Scan(&published); err != nil {
					t.Fatal(err)
				}
				if published != child-1 {
					t.Fatal("failure rewrote already published children", published)
				}
				if kind == "unknown" {
					if outcome != preparecost.Failed || status.Status != "recovery_required" || status.FinishedAt != nil || len(r.containers) != 1 || len(r.databases) != 1 {
						t.Fatal("uncertainty granted cleanup or terminal result", outcome, status.Error)
					}
					var finals, unresolved int
					if err := db.QueryRow(`SELECT count(*) FROM prepare_liquibase_job_finalizations WHERE job_id=?`, job).Scan(&finals); err != nil {
						t.Fatal(err)
					}
					if err := db.QueryRow(`SELECT count(*) FROM prepare_liquibase_invocations WHERE job_id=? AND complete_at IS NULL`, job).Scan(&unresolved); err != nil {
						t.Fatal(err)
					}
					if finals != 0 || unresolved != 1 {
						t.Fatal("uncertain invocation lost its unique retained locator")
					}
					return
				}
				want := preparecost.Failed
				if kind == "cancelled" {
					want = preparecost.Cancelled
				}
				if outcome != want || status.Status != StatusFailed || status.FinishedAt == nil || len(r.containers) != 0 || len(r.databases) != 0 {
					t.Fatal("known outcome failed to retire/finalize", kind, outcome, status.Error)
				}
				var saved string
				if err := db.QueryRow(`SELECT f.outcome_kind FROM prepare_liquibase_job_finalizations f JOIN prepare_jobs j USING(job_id) WHERE f.job_id=? AND f.projections_removed_at IS NOT NULL AND j.finished_at IS NOT NULL`, job).Scan(&saved); err != nil {
					t.Fatal(err)
				}
				if saved != kind {
					t.Fatal("immutable outcome changed", saved, kind)
				}
				if kind == "cancelled" && status.Error.Code != "cancelled" {
					t.Fatal("accepted cancellation lost public code", status.Error)
				}
			})
		}
	}
}
