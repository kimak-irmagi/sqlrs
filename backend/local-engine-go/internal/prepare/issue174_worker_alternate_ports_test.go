// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/preparecost"
)

// W02/W03/P02: alternate outcome branches have different consumers of the
// existing ports. Earlier W02 covers working/plan/explain; the added journal
// matrix covers journal:* only. Exercise the remaining hit/failure/cancellation
// consumers, plus preview disposal before the fresh suffix is admitted.
func TestIssue174AlternateWorkerReachedPortRefusals(t *testing.T) {
	for _, kind := range []string{"hit", "failure", "cancelled", "fresh"} {
		t.Run(kind, func(t *testing.T) {
			m, p, job, _, r := newIssue174PortScenario(t, kind)
			control := &issue174WorkflowTrace{}
			observeIssue174CompletePorts(m, r, control)
			outcome := runIssue174PortScenario(t, m, p, job, kind, r)
			want := preparecost.Succeeded
			if kind == "failure" {
				want = preparecost.Failed
			}
			if kind == "cancelled" {
				want = preparecost.Cancelled
			}
			if outcome != want {
				t.Fatal("alternate consumer positive control failed", outcome)
			}
			calls := append([]string(nil), control.calls...)
			maxStarts, maxInvocations := r.starts, r.invocations
			for index, boundary := range calls {
				if strings.HasPrefix(boundary, "journal:") {
					continue
				}
				// Fresh suffix failures already have their complete dedicated matrix.
				// Before that boundary, source-mismatch disposal is the distinct consumer.
				if kind == "fresh" && !strings.HasPrefix(boundary, "planning-database-disposal:") && !strings.HasPrefix(boundary, "planning-database-disposed:") && !strings.HasPrefix(boundary, "database-stop:") {
					continue
				}
				t.Run(boundary, func(t *testing.T) {
					m, p, job, db, r := newIssue174PortScenario(t, kind)
					refused := &issue174WorkflowTrace{fail: boundary}
					observeIssue174CompletePorts(m, r, refused)
					outcome := runIssue174PortScenario(t, m, p, job, kind, r)
					observed := append([]string(nil), refused.calls...)
					refused.fail = ""
					status, found := m.Get(job)
					// Accepted cancellation is independent of the interrupted child
					// completion response. Exact stop/disposal/finalization still runs.
					if kind == "cancelled" && boundary == "invocation-complete:1" {
						if outcome != preparecost.Cancelled || !found || status.Status != StatusFailed || status.FinishedAt == nil || status.Result != nil || status.CacheExplainResult != nil || status.Error == nil || status.Error.Code != "cancelled" || status.Error.Details != "" || !reflect.DeepEqual(observed, calls) || r.starts != maxStarts || r.invocations != maxInvocations || len(r.databases) != 0 || len(r.containers) != 0 {
							t.Fatal("completion refusal overrode accepted cancellation or lost cleanup", outcome, status.Error, observed)
						}
						var finalKind string
						if err := db.QueryRow("SELECT outcome_kind FROM prepare_liquibase_job_finalizations WHERE job_id=?", job).Scan(&finalKind); err != nil || finalKind != "cancelled" {
							t.Fatal("accepted cancellation lost its durable finalization", err)
						}
						return
					}
					if outcome != preparecost.Failed || !found || status.Status != "recovery_required" || status.FinishedAt != nil || status.Result != nil || status.CacheExplainResult != nil || status.Error == nil || status.Error.Details != "" || strings.Contains(status.Error.Message, errIssue174WorkflowRefused.Error()) {
						t.Fatal("alternate refusal granted terminal outcome or leaked private cause", boundary, outcome, status.Error)
					}
					if len(observed) < index+1 || !reflect.DeepEqual(observed[:index+1], calls[:index+1]) {
						t.Fatal("alternate refusal missed its exact successful prefix", boundary, observed, calls[:index+1])
					}
					extra := observed[index+1:]
					if len(extra) > 0 && !(strings.HasPrefix(boundary, "access-verify:") && len(extra) == 1 && strings.HasPrefix(extra[0], "database-stop:")) {
						t.Fatal("alternate refusal advanced another business phase", boundary, extra)
					}
					if r.starts > maxStarts || r.invocations > maxInvocations {
						t.Fatal("alternate refusal allocated a replacement or replayed SQL")
					}
					var terminal int
					if err := db.QueryRow("SELECT count(*) FROM prepare_jobs WHERE job_id=? AND (finished_at IS NOT NULL OR result_json IS NOT NULL OR cache_explain_result_json IS NOT NULL)", job).Scan(&terminal); err != nil || terminal != 0 {
						t.Fatal("alternate refusal persisted a terminal result", err)
					}
				})
			}
		})
	}
}
