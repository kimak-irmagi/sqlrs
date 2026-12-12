// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// O03/D01: host consumers receive the private bootstrap credential separately
// from public arguments/logs. This observes the existing ManagedAccess fixture;
// it does not assert that a native PostgreSQL authentication occurred.
type issue174ManagedHostRunner struct {
	t                  *testing.T
	password, username string
	calls              int
}

func (r *issue174ManagedHostRunner) Run(ctx context.Context, request LiquibaseRunRequest) (string, error) {
	r.calls++
	if request.Credential == nil || request.Credential.Password != r.password {
		r.t.Fatal("host consumer did not receive the exact private credential")
	}
	encoded, err := json.Marshal(request)
	if err != nil || strings.Contains(string(encoded), r.password) || !strings.Contains(strings.Join(request.Args, " "), "--username="+r.username) {
		r.t.Fatal("credential escaped its protected request field or managed username was lost")
	}
	sink := engineRuntime.LogSinkFromContext(ctx)
	if sink == nil {
		r.t.Fatal("host consumer lost its public diagnostic sink")
	}
	sink("managed-host-public-line")
	return "-- Changeset change.sql::1::author\nSELECT 1;\n", nil
}

func TestIssue174ManagedHostCredentialBoundary(t *testing.T) {
	setWSLForTest(t, false)
	for _, operation := range []string{"plan", "execute"} {
		for _, missing := range []bool{false, true} {
			name := "available"
			if missing {
				name = "missing"
			}
			t.Run(operation+"/"+name, func(t *testing.T) {
				m, p, job, _, _ := newIssue174Workflow(t)
				rt, problem := (&taskExecutor{m: m}).startManagedRuntime(t.Context(), job, p, &TaskInput{Kind: "image", ID: p.managed.Key})
				if problem != nil || rt == nil {
					t.Fatal("owned runtime prerequisite failed", problem)
				}
				handle := &jobRunner{}
				handle.setRuntime(rt)
				t.Cleanup(func() {
					if err := m.cleanupRuntime(context.Background(), handle); err != nil {
						t.Error("owned runtime cleanup failed", err)
					}
				})
				connection, err := m.managedConnection(t.Context(), rt)
				if err != nil || len(connection.Password) != 64 {
					t.Fatal("private credential prerequisite failed", err)
				}
				runner := &issue174ManagedHostRunner{t: t, password: connection.Password, username: connection.Binding.Username}
				m.liquibase = runner
				binding, _, err := m.access.Bootstrap(t.Context(), rt.instance.Binding.IdentityBinding, false)
				if err != nil {
					t.Fatal(err)
				}
				privatePath := filepath.Join(m.stateStoreRoot, "secrets", binding.Ref()+".json")
				if missing {
					if err := os.Remove(privatePath); err != nil {
						t.Fatal(err)
					}
				}
				if operation == "plan" {
					changes, err := m.runLiquibaseUpdateSQL(t.Context(), job, p, rt)
					problem = err
					if !missing && len(changes) != 1 {
						t.Fatal("managed planning lost ordered changeset")
					}
					if missing && changes != nil {
						t.Fatal("missing credential returned a partial plan")
					}
				} else {
					problem = m.executeLiquibaseStep(t.Context(), job, p, rt, taskState{})
				}
				if missing {
					if problem == nil || problem.Code != "internal_error" || problem.Message != "managed recipe access unavailable" || runner.calls != 0 {
						t.Fatal("credential loss did not stop host execution", problem, runner.calls)
					}
					if _, err := os.Stat(privatePath); !os.IsNotExist(err) {
						t.Fatal("host consumer regenerated a missing private credential", err)
					}
				} else if problem != nil || runner.calls != 1 {
					t.Fatal("managed host positive control failed", problem, runner.calls)
				}
				events, err := m.queue.ListEventsSince(t.Context(), job, 0)
				if err != nil {
					t.Fatal(err)
				}
				record, found, err := m.queue.GetJob(t.Context(), job)
				if err != nil || !found {
					t.Fatal("public job disappeared", err)
				}
				public, err := json.Marshal([]any{events, record, problem})
				if err != nil || strings.Contains(string(public), connection.Password) {
					t.Fatal("private credential escaped to public job/events/error")
				}
				if !missing && !strings.Contains(string(public), "managed-host-public-line") {
					t.Fatal("host public diagnostic was lost")
				}
			})
		}
	}
}
