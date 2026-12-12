package runtime

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type s01CancellingRunner struct {
	calls  []runCall
	cancel context.CancelFunc
}

func (r *s01CancellingRunner) Run(ctx context.Context, name string, args []string, stdin *string) (string, error) {
	r.calls = append(r.calls, runCall{name: name, args: append([]string(nil), args...), stdin: stdin})
	r.cancel()
	return "", ctx.Err()
}

// S01/R02: cancellation occurs inside the reached command capability. No
// inspect/logs/remove command or positive absence/exit may follow that refusal.
func TestS01DockerCommandCancellation(t *testing.T) {
	id := strings.Repeat("a", 64)
	for _, phase := range []string{"list", "create", "start", "wait"} {
		t.Run(phase, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			runner := &s01CancellingRunner{cancel: cancel}
			r := NewDocker(Options{Binary: "docker", Runner: runner})
			var err error
			var want []string
			switch phase {
			case "list":
				got, found, e := r.InspectNamedDatabaseContainer(ctx, "sqlrs-db-owned")
				err = e
				if found || !reflect.DeepEqual(got, ContainerInspection{}) {
					t.Fatal("cancelled list granted identity")
				}
				want = []string{"container", "ls", "-a", "--no-trunc", "--filter", "name=^/sqlrs-db-owned$", "--format", "{{.ID}}"}
			case "create":
				got, e := r.CreateContainer(ctx, RunRequest{Name: "sqlrs-lb-owned", ImageID: "image"})
				err = e
				if got != "" {
					t.Fatal("cancelled create granted ID")
				}
				want = []string{"create", "--name", "sqlrs-lb-owned", "image"}
			case "start":
				err = r.StartContainer(ctx, id)
				want = []string{"start", id}
			case "wait":
				logs, exit, e := r.WaitContainer(ctx, id)
				err = e
				if logs != "" || exit != 0 {
					t.Fatal("cancelled wait granted exit proof")
				}
				want = []string{"wait", id}
			}
			if !errors.Is(err, context.Canceled) || len(runner.calls) != 1 || runner.calls[0].name != "docker" || !reflect.DeepEqual(runner.calls[0].args, want) || runner.calls[0].stdin != nil {
				t.Fatal("cancelled boundary advanced Docker", err, runner.calls)
			}
		})
	}
}

func TestS01ManagedStopPrivateRefusal(t *testing.T) {
	id := strings.Repeat("a", 64)
	runner := &fakeRunner{responses: []runResponse{{output: "private-command-canary", err: errors.New("private-command-canary")}}}
	r := NewDocker(Options{Binary: "docker", Runner: runner})
	r.managedContainers.Store(id, struct{}{})
	err := r.Stop(t.Context(), id)
	if !errors.Is(err, ErrManagedRuntime) || strings.Contains(err.Error(), "private-command-canary") || len(runner.calls) != 1 {
		t.Fatal("private stop refusal leaked or force-removed database", err, len(runner.calls))
	}
	call := runner.calls[0]
	if len(call.args) != 5 || !reflect.DeepEqual(call.args[:4], []string{"exec", id, "sh", "-c"}) || !strings.Contains(call.args[4], "pg_ctl") || call.stdin != nil {
		t.Fatal("managed stop changed exact private command")
	}
	if _, found := r.managedContainers.Load(id); !found {
		t.Fatal("refused stop forgot managed ownership")
	}
}
