// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"reflect"
	"testing"
)

// O01/P01: public plan/explanation admission fixes purpose before persistence.
// Get, job listing and events agree on the saved projection, while task listing
// exposes only the executed planner and never invents executable suffix work.
func TestIssue174PublicPlanningViews(t *testing.T) {
	for _, purpose := range []string{"prepare", "cache_explain"} {
		t.Run(purpose, func(t *testing.T) {
			m, p, _, db, r := newIssue174Workflow(t)
			m.async = false
			m.idGen = func() (string, error) { return "issue174-public-plan", nil }
			var a Accepted
			if purpose == "cache_explain" {
				queued, err := m.CacheExplain(t.Context(), p.request)
				if err != nil || queued.Accepted == nil || queued.Decision != "" {
					t.Fatal("explanation did not return queued reference", err)
				}
				a = *queued.Accepted
			} else {
				request := p.request
				request.PlanOnly = true
				var err error
				a, err = m.Submit(t.Context(), request)
				if err != nil {
					t.Fatal(err)
				}
			}
			status, found := m.Get(a.JobID)
			if !found || status.Status != StatusSucceeded || status.Purpose != purpose || !status.PlanOnly || status.Result != nil || status.Error != nil {
				t.Fatal("public planning status lost purpose/outcome", status.Error)
			}
			if purpose == "prepare" {
				if len(status.Tasks) != 5 || status.CacheExplainResult != nil {
					t.Fatal("plan status lost exact three-step projection", len(status.Tasks))
				}
			} else if status.CacheExplainResult == nil || status.CacheExplainResult.Decision != "miss" || status.CacheExplainResult.Signature == "" {
				t.Fatal("explanation status lost saved miss")
			}
			jobs := m.ListJobs(a.JobID)
			if len(jobs) != 1 || jobs[0].JobID != a.JobID || jobs[0].Purpose != purpose || jobs[0].Status != StatusSucceeded || !reflect.DeepEqual(jobs[0].CacheExplainResult, status.CacheExplainResult) || jobs[0].LiquibaseImageDigest != status.LiquibaseImageDigest {
				t.Fatal("job listing disagrees with status")
			}
			tasks := m.ListTasks(a.JobID)
			if len(tasks) != 1 || tasks[0].TaskID != "plan" || tasks[0].Status != StatusSucceeded {
				t.Fatal("task listing invented execution suffix", tasks)
			}
			events, found, done, err := m.EventsSince(a.JobID, 0)
			if err != nil || !found || !done {
				t.Fatal("planning event stream unavailable", err)
			}
			results := 0
			for _, event := range events {
				if event.Result != nil {
					t.Fatal("planning emitted instance result")
				}
				if event.CacheExplainResult != nil {
					results++
					if !reflect.DeepEqual(event.CacheExplainResult, status.CacheExplainResult) {
						t.Fatal("event explanation differs from saved status")
					}
				}
			}
			if (results == 1) != (purpose == "cache_explain") || results > 1 {
				t.Fatal("wrong explanation event cardinality", results)
			}
			if r.invocations != 0 || r.starts != 1 || len(r.containers) != 0 || len(r.databases) != 0 {
				t.Fatal("public planning executed SQL or retained runtime")
			}
			var instances int
			if err := db.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil || instances != 0 {
				t.Fatal("planning published an instance", err)
			}
		})
	}
}
