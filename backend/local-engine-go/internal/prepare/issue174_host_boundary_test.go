// Audited reuse: issue173-completion-program-2026-12-07.md F05.
package prepare

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// O03/J01: host recipe consumers must stop before execution when their WSL
// executable/work-directory/environment conversion fails. Explicit WSL fixtures
// are independent of the machine's ambient mode. No real native proof is used.
func TestIssue174HostLiquibaseConversionBoundary(t *testing.T) {
	for _, operation := range []string{"plan", "execute"} {
		for _, boundary := range []string{"control", "executable", "arguments", "workdir", "environment"} {
			t.Run(operation+"/"+boundary, func(t *testing.T) {
				setWSLForTest(t, true)
				old := execCommand
				t.Cleanup(func() { execCommand = old })
				conversions := 0
				execCommand = func(ctx context.Context, name string, args ...string) *exec.Cmd {
					if name != "wslpath" {
						t.Fatal("unexpected executable", name)
					}
					conversions++
					fail := boundary != "control"
					if runtime.GOOS == "windows" {
						if fail {
							return exec.CommandContext(ctx, "cmd", "/c", "exit", "1")
						}
						return exec.CommandContext(ctx, "cmd", "/c", "echo C:\\mapped")
					}
					if fail {
						return exec.CommandContext(ctx, "sh", "-c", "exit 1")
					}
					return exec.CommandContext(ctx, "sh", "-c", "printf C:/mapped")
				}
				lb := &fakeLiquibaseRunner{output: "-- Changeset change.sql::1::author\nSELECT 1;\n"}
				m := newManagerWithDeps(t, &fakeStore{}, newQueueStore(t), &testDeps{liquibase: lb})
				p := preparedRequest{request: Request{PrepareKind: "lb"}, normalizedArgs: []string{"update"}}
				message := ""
				switch boundary {
				case "control":
					p.request.LiquibaseExecMode = "windows-bat"
					p.request.WorkDir = "/project"
				case "executable":
					p.request.LiquibaseExec = `C:\Tools\liquibase.exe`
					p.request.LiquibaseExecMode = "native"
					message = "cannot resolve liquibase executable"
				case "arguments":
					p.request.LiquibaseExecMode = "windows-bat"
					p.normalizedArgs = append(p.normalizedArgs, "--changelog-file", "/project/change.sql")
					message = "cannot map liquibase arguments"
				case "workdir":
					p.request.LiquibaseExecMode = "windows-bat"
					p.request.WorkDir = "/project"
					message = "cannot map liquibase workdir"
				case "environment":
					p.request.LiquibaseEnv = map[string]string{"JAVA_HOME": `C:\Java`}
					p.request.LiquibaseExecMode = "native"
					message = "cannot map liquibase env"
				}
				rt := &jobRuntime{instance: engineRuntime.Instance{ID: "host-boundary", Host: "127.0.0.1", Port: 5432}}
				var problem *ErrorResponse
				if operation == "execute" {
					problem = m.executeLiquibaseStep(t.Context(), "host-boundary", p, rt, taskState{})
				} else {
					changes, err := m.runLiquibaseUpdateSQL(t.Context(), "host-boundary", p, rt)
					problem = err
					if boundary == "control" && len(changes) != 1 {
						t.Fatal("mapped planning control lost ordered changeset")
					}
					if boundary != "control" && changes != nil {
						t.Fatal("refused conversion returned a partial plan")
					}
				}
				if conversions == 0 {
					t.Fatal("conversion boundary was not reached")
				}
				if boundary == "control" {
					if problem != nil || len(lb.runs) != 1 || !strings.Contains(lb.runs[0].WorkDir, "mapped") {
						t.Fatal("mapped control did not execute once", problem)
					}
				} else if problem == nil || problem.Code != "internal_error" || problem.Message != message || len(lb.runs) != 0 {
					t.Fatal("conversion refusal reached recipe or lost classification", problem, len(lb.runs))
				}
			})
		}
	}
}

type issue174HostOutcomeRunner struct {
	cancel context.CancelFunc
	mode   string
	calls  int
}

func (r *issue174HostOutcomeRunner) Run(ctx context.Context, request LiquibaseRunRequest) (string, error) {
	r.calls++
	if request.Credential != nil {
		return "", errIssue174WorkflowRefused
	}
	switch r.mode {
	case "cancel-failure":
		r.cancel()
		return "private output", errIssue174WorkflowRefused
	case "cancel-success":
		r.cancel()
		return "-- Changeset change.sql::1::author\nSELECT 1;\n", nil
	case "capacity-output":
		return "No space left on device", errIssue174WorkflowRefused
	default:
		return "private output", issue174ExecutionNoSpace{}
	}
}

// Host planning/execution preserve their documented error classifications,
// including a runner that observes cancellation while returning success.
func TestIssue174HostLiquibaseOutcomeBoundary(t *testing.T) {
	setWSLForTest(t, false)
	for _, operation := range []string{"plan", "execute"} {
		for _, mode := range []string{"cancel-failure", "cancel-success", "capacity-output", "capacity-error"} {
			t.Run(operation+"/"+mode, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				lb := &issue174HostOutcomeRunner{mode: mode, cancel: cancel}
				m := newManagerWithDeps(t, &fakeStore{}, newQueueStore(t), &testDeps{liquibase: lb})
				p := preparedRequest{request: Request{PrepareKind: "lb"}, normalizedArgs: []string{"update"}}
				rt := &jobRuntime{instance: engineRuntime.Instance{ID: "host-outcome", Host: "127.0.0.1", Port: 5432}}
				var problem *ErrorResponse
				if operation == "plan" {
					changes, err := m.runLiquibaseUpdateSQL(ctx, "host-outcome", p, rt)
					problem = err
					// A successful planning runner is parsed; worker cancellation remains the
					// coordinator's responsibility. Failed runners must return no partial plan.
					if mode == "cancel-success" {
						if problem != nil || len(changes) != 1 || ctx.Err() == nil || lb.calls != 1 {
							t.Fatal("successful planning output or cancellation lost")
						}
						return
					}
					if changes != nil {
						t.Fatal("failed runner returned partial plan")
					}
				} else {
					problem = m.executeLiquibaseStep(ctx, "host-outcome", p, rt, taskState{})
				}
				code := "cache_limit_too_small"
				if operation == "plan" {
					code = "internal_error"
				}
				if strings.HasPrefix(mode, "cancel") {
					code = "cancelled"
				}
				if problem == nil || problem.Code != code || lb.calls != 1 {
					t.Fatal("host outcome classification or single execution lost", problem, lb.calls)
				}
			})
		}
	}
}
