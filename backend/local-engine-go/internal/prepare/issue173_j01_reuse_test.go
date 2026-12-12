package prepare

import (
	"context"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// J01 is reused verbatim under the prior explicit approval; see
// docs/architecture/issue173-j01-reuse-2026-12-07.md. This tests mapping,
// runner count and error classification, not a native execution.
func TestIssue174LiquibaseRunErrorWSLMapping(t *testing.T) {
	setWSLForTest(t, true)
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	conversions := 0
	execCommand = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		if name != "wslpath" || !reflect.DeepEqual(args, []string{"-u", `C:\Java`}) {
			t.Fatalf("unexpected conversion: %s %q", name, args)
		}
		conversions++
		if runtime.GOOS == "windows" {
			return exec.CommandContext(ctx, "cmd", "/c", "echo /mnt/c/Java")
		}
		return exec.CommandContext(ctx, "sh", "-c", "echo /mnt/c/Java")
	}
	lb := &fakeLiquibaseRunner{output: "boom", err: context.Canceled}
	m := newManagerWithDeps(t, &fakeStore{}, newQueueStore(t), &testDeps{liquibase: lb})
	p := preparedRequest{request: Request{PrepareKind: "lb", LiquibaseEnv: map[string]string{"JAVA_HOME": `C:\Java`}}}
	problem := m.executeLiquibaseStep(t.Context(), "job-1", p, &jobRuntime{instance: engineRuntime.Instance{ID: "container-1", Host: "127.0.0.1", Port: 5432}}, taskState{})
	if problem == nil || !strings.Contains(problem.Message, "liquibase execution failed") || conversions != 1 || len(lb.runs) != 1 || lb.runs[0].Env["JAVA_HOME"] != "/mnt/c/Java" {
		t.Fatalf("mapped run-error contract: problem=%+v conversions=%d runs=%+v", problem, conversions, lb.runs)
	}
}
