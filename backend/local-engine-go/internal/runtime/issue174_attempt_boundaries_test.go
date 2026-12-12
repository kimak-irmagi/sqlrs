package runtime

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// S01/R02: the existing command capability refuses malformed identities before
// Docker, and transport refusal never supplies absence or exit authority.
func TestS01DockerAttemptRefusals(t *testing.T) {
	id := strings.Repeat("a", 64)
	for _, name := range []string{"list", "list-id", "inspect", "create", "create-id", "start", "wait", "wait-text", "wait-negative", "wait-overflow", "remove"} {
		t.Run(name, func(t *testing.T) {
			denied := errors.New("owned Docker boundary refused")
			runner := &fakeRunner{}
			switch name {
			case "list", "create", "start", "wait", "remove":
				runner.responses = []runResponse{{err: denied}}
			case "list-id", "create-id":
				runner.responses = []runResponse{{output: "foreign"}}
			case "inspect":
				runner.responses = []runResponse{{output: id}, {err: denied}}
			case "wait-text":
				runner.responses = []runResponse{{output: "unknown"}}
			case "wait-negative":
				runner.responses = []runResponse{{output: "-1"}}
			case "wait-overflow":
				runner.responses = []runResponse{{output: "256"}}
			}
			r := NewDocker(Options{Binary: "docker", Runner: runner})
			var e error
			switch name {
			case "list", "list-id", "inspect":
				got, found, err := r.InspectNamedDatabaseContainer(t.Context(), "sqlrs-db-owned")
				e = err
				if found || !reflect.DeepEqual(got, ContainerInspection{}) {
					t.Fatal("failed inspection granted identity")
				}
			case "create", "create-id":
				got, err := r.CreateContainer(t.Context(), RunRequest{Name: "sqlrs-lb-owned", ImageID: "image"})
				e = err
				if got != "" {
					t.Fatal("failed create granted ID")
				}
			case "start":
				e = r.StartContainer(t.Context(), id)
			case "remove":
				e = r.RemoveStoppedContainer(t.Context(), id)
			default:
				logs, exit, err := r.WaitContainer(t.Context(), id)
				e = err
				if logs != "" || exit != 0 {
					t.Fatal("failed wait granted exit proof")
				}
			}
			if e == nil {
				t.Fatal("Docker refusal accepted")
			}
			wantCalls := 1
			if name == "inspect" {
				wantCalls = 2
			}
			if len(runner.calls) != wantCalls {
				t.Fatal("refusal retried or crossed a later Docker boundary", len(runner.calls), wantCalls)
			}
		})
	}
	for _, name := range []string{"start", "wait", "remove", "create-image", "create-name", "entrypoint"} {
		t.Run("input/"+name, func(t *testing.T) {
			runner := &fakeRunner{}
			r := NewDocker(Options{Binary: "docker", Runner: runner})
			var e error
			switch name {
			case "start":
				e = r.StartContainer(t.Context(), "bad")
			case "wait":
				_, _, e = r.WaitContainer(t.Context(), "bad")
			case "remove":
				e = r.RemoveStoppedContainer(t.Context(), "bad")
			default:
				req := RunRequest{Name: "owned", ImageID: "image"}
				switch name {
				case "create-image":
					req.ImageID = ""
				case "create-name":
					req.Name = ""
				case "entrypoint":
					req.EntryPoint = "/other"
				}
				_, e = r.CreateContainer(t.Context(), req)
			}
			if e == nil || len(runner.calls) != 0 {
				t.Fatal("invalid identity crossed Docker", e)
			}
		})
	}
}
