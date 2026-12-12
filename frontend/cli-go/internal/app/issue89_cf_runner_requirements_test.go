// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/client"
)

// CF05.1 drives real command parsing, not an injected parsed-command sequence.
// Existing token and dispatch boundaries must preserve refusal and non-dispatch.
func TestIssue89CFRunnerTokenRefusalStopsDispatch(t *testing.T) {
	root := t.TempDir()
	problem := errors.New("cf-effective-token-refused")
	var out, diagnostics bytes.Buffer
	resolverCalls, handlerCalls := 0, 0
	r := newTestRunner(t, func(deps *runnerDeps) {
		deps.stdout = &out
		deps.stderr = &diagnostics
		deps.getwd = func() (string, error) { return root, nil }
		deps.resolveCommandContext = func(string, cli.GlobalOptions) (commandContext, error) {
			return issue89CFRemoteContext("https://example.invalid"), nil
		}
		deps.resolveEffectiveAuthToken = func(context.Context, commandContext) (commandContext, error) {
			resolverCalls++
			return commandContext{}, problem
		}
		deps.runUser = func(io.Writer, commandContext, []string, string) error { handlerCalls++; return nil }
	})
	err := r.run([]string{"user", "me"})
	if !errors.Is(err, problem) || resolverCalls != 1 || handlerCalls != 0 || out.Len() != 0 {
		t.Fatal("token refusal did not stop dispatch", err, resolverCalls, handlerCalls, out.String())
	}
	issue89CFNoToken(t, out.String()+diagnostics.String(), err)
}

// CF05.2/3 use the real alias/binding pipeline; only the existing engine-submit
// boundary is doubled. Failed, detached and completed results remain distinct.
func TestIssue89CFRunnerAliasPrepareOutcomes(t *testing.T) {
	for _, kind := range []string{"psql", "lb"} {
		for _, composite := range []bool{false, true} {
			for _, outcome := range []string{"refused", "success", "detached"} {
				t.Run(kind+"/"+map[bool]string{false: "standalone", true: "composite"}[composite]+"/"+outcome, func(t *testing.T) {
					root := t.TempDir()
					setTestDirs(t, root)
					workspace := writeAliasWorkspace(t, root, "https://example.invalid")
					argsYAML := "  - -f\n  - input.sql\n"
					source := "input.sql"
					contents := "select 1;\n"
					if kind == "lb" {
						argsYAML = "  - update\n  - --changelog-file\n  - changes.xml\n"
						source = "changes.xml"
						contents = "<databaseChangeLog/>\n"
					}
					writePrepareAliasFile(t, workspace, "cf.prep.s9s.yaml", "kind: "+kind+"\nimage: image\nargs:\n"+argsYAML)
					if err := os.WriteFile(filepath.Join(workspace, source), []byte(contents), 0600); err != nil {
						t.Fatal(err)
					}
					problem := errors.New("cf-engine-submit-refused")
					prepareCalls, runCalls := 0, 0
					old := runPrepareFn
					t.Cleanup(func() { runPrepareFn = old })
					runPrepareFn = func(_ context.Context, opts cli.PrepareOptions) (client.PrepareJobResult, error) {
						prepareCalls++
						if opts.PrepareKind != kind || opts.CompositeRun != composite {
							t.Fatal("lost stage identity", opts.PrepareKind, opts.CompositeRun)
						}
						switch outcome {
						case "refused":
							return client.PrepareJobResult{}, problem
						case "detached":
							return client.PrepareJobResult{}, &cli.PrepareDetachedError{JobID: "cf-job"}
						}
						return client.PrepareJobResult{DSN: "cf-dsn", InstanceID: "cf-instance"}, nil
					}
					var out, diagnostics bytes.Buffer
					r := newTestRunner(t, func(deps *runnerDeps) {
						deps.stdout = &out
						deps.stderr = &diagnostics
						deps.getwd = func() (string, error) { return workspace, nil }
						deps.runRun = func(_ io.Writer, _ io.Writer, opts cli.RunOptions, _ string, _ []string, _ string, _ string) error {
							runCalls++
							if opts.InstanceRef != "cf-instance" {
								t.Fatal("run lost prepared instance", opts)
							}
							return nil
						}
						deps.cleanupPreparedInstance = func(context.Context, io.Writer, cli.RunOptions, string, bool) {}
					})
					args := []string{"--workspace", workspace, "prepare", "cf"}
					if composite {
						args = append(args, "run:psql", "--", "-c", "select 2")
					}
					err := r.run(args)
					if prepareCalls != 1 {
						t.Fatal("preparation did not use real stage exactly once", prepareCalls, err)
					}
					wantRun := 0
					if composite && outcome == "success" {
						wantRun = 1
					}
					if runCalls != wantRun {
						t.Fatal("wrong execution after preparation", runCalls, wantRun, err)
					}
					switch outcome {
					case "refused":
						if !errors.Is(err, problem) || strings.Contains(out.String(), "DSN=") {
							t.Fatal("lost original refusal or printed DSN", err, out.String())
						}
					case "detached":
						if err != nil || !strings.Contains(out.String(), "JOB_ID=cf-job") {
							t.Fatal("detached preparation was not handled", err, out.String())
						}
						if composite && !strings.Contains(out.String(), "RUN_SKIPPED=prepare_detached") {
							t.Fatal("missing skipped-run result", out.String())
						}
					case "success":
						if err != nil {
							t.Fatal(err)
						}
						if !composite && !strings.Contains(out.String(), "DSN=cf-dsn") {
							t.Fatal("missing prepared DSN", out.String())
						}
					}
					if got, err := os.ReadFile(filepath.Join(workspace, source)); err != nil || string(got) != contents {
						t.Fatal("stage changed source", err)
					}
				})
			}
		}
	}
}

// CF05.4 keeps malformed public run invocations on their real parse path.
// No helper-only command is credited as a public dispatch observation.
func TestIssue89CFRunnerMalformedRunRefArguments(t *testing.T) {
	for _, kind := range []string{"run", "run:psql"} {
		for _, withRef := range []bool{false, true} {
			t.Run(kind+map[bool]string{false: "/without-ref", true: "/with-ref"}[withRef], func(t *testing.T) {
				root := t.TempDir()
				calls := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					t.Error("malformed run contacted engine")
					w.WriteHeader(500)
				}))
				defer server.Close()
				var out, diagnostics bytes.Buffer
				r := newTestRunner(t, func(deps *runnerDeps) {
					deps.stdout = &out
					deps.stderr = &diagnostics
					deps.getwd = func() (string, error) { return root, nil }
					deps.resolveCommandContext = func(string, cli.GlobalOptions) (commandContext, error) {
						ctx := issue89CFRemoteContext(server.URL)
						ctx.cwd, ctx.workspaceRoot = root, root
						return ctx, nil
					}
				})
				args := []string{kind}
				if kind == "run" {
					args = append(args, "cf")
				}
				args = append(args, "--ref-mode=invalid-cf-mode")
				if withRef {
					args = append(args, "--ref", "HEAD")
				}
				err := r.run(args)
				if err == nil || !strings.Contains(err.Error(), "ref-mode") || calls != 0 {
					t.Fatal("lost original parser failure or ran SQL", err, calls)
				}
				entries, readErr := os.ReadDir(root)
				if readErr != nil || len(entries) != 0 {
					t.Fatal("parse error created ref worktree", entries, readErr)
				}
			})
		}
	}
}
