// Audited reuse: issue173-completion-program-2026-12-07.md F05 shared orchestration.
package prepare

import (
	"context"
	"strings"
	"testing"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

type issue174PsqlObserved struct {
	trace  *issue174WorkflowTrace
	runner *fakePsqlRunner
}

func (p *issue174PsqlObserved) Run(ctx context.Context, i engineRuntime.Instance, request PsqlRunRequest) (string, error) {
	if err := p.trace.hit("sql"); err != nil {
		return "", err
	}
	return p.runner.Run(ctx, i, request)
}

// O03: reach the existing managed psql boundaries through public submission.
// A refusal may retain published cache history, but cannot publish an instance,
// report terminal success, or leave its worker/runtime live.
func TestIssue174ManagedPsqlRefusals(t *testing.T) {
	for _, boundary := range []string{"control", "sql:1", "access-verify:1", "snapshot:1", "database-prepare:1", "database-resume:1", "access-password:1"} {
		t.Run(boundary, func(t *testing.T) {
			m, p, _, db, r := newIssue174Workflow(t)
			m.async = false
			m.idGen = func() (string, error) { return "issue174-psql-refusal", nil }
			trace := &issue174WorkflowTrace{}
			if boundary != "control" {
				trace.fail = boundary
			}
			observeIssue174Workflow(m, r, trace)
			m.psql = &issue174PsqlObserved{trace: trace, runner: &fakePsqlRunner{output: "SELECT 1\n"}}
			a, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
			if err != nil {
				t.Fatal("boundary refusal bypassed durable admission", err)
			}
			status, found := m.Get(a.JobID)
			if boundary == "control" {
				if !found || status.Status != StatusSucceeded || status.Result == nil {
					t.Fatal("complete psql control did not reach publication", status.Error)
				}
				for _, key := range []string{"sql", "access-verify", "snapshot", "database-prepare", "database-resume", "access-password"} {
					if trace.counts[key] < 1 {
						t.Fatal("positive control missed required boundary", key)
					}
				}
				return
			}
			reached := false
			for _, call := range trace.calls {
				reached = reached || call == boundary
			}
			if !reached || !found || status.Status != StatusFailed || status.Result != nil || status.Error == nil {
				t.Fatal("reached psql refusal became success or lost terminal error", boundary, status.Error)
			}
			if strings.Contains(status.Error.Message+status.Error.Details, "postgres://") {
				t.Fatal("psql refusal disclosed connection credentials")
			}
			if m.getRunner(a.JobID) != nil || len(r.databases) != 0 {
				t.Fatal("psql refusal retained live runtime/worker", boundary)
			}
			var instances int
			if err := db.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil || instances != 0 {
				t.Fatal("psql refusal published an instance", boundary, instances, err)
			}
		})
	}
}
