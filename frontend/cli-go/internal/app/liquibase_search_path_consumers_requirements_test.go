package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/client"
	"github.com/sqlrs/cli/internal/diff"
)

// searchConsumerOperand observes an emitted operand without applying search
// semantics. Expected roots are literal fixture coordinates, never the result
// of a product normalizer (SP08 in liquibase-search-path-tests.md).
func searchConsumerOperand(args []string, names ...string) (string, bool) {
	for i, arg := range args {
		for _, name := range names {
			if arg == name && i+1 < len(args) {
				return args[i+1], true
			}
			if strings.HasPrefix(arg, name+"=") {
				return strings.TrimPrefix(arg, name+"="), true
			}
		}
	}
	return "", false
}

// TestLiquibaseSearchPathCommandConsumers traverses Run, alias dispatch and the
// actual binder. Only the existing server-execution functions are replaced;
// cache trace collection and input reading remain production code.
func TestLiquibaseSearchPathCommandConsumers(t *testing.T) {
	for _, tc := range []struct {
		name, command, search, main string
		alias                       bool
		roots                       []string
	}{
		{"raw_prepare_empty_inherits_defaults", "prepare", "", "master.xml", false, nil},
		{"raw_prepare_middle_binds_cwd", "prepare", "db,,shared", "cwd-only.xml", false, []string{"db", ".", "shared"}},
		{"raw_plan_space_tail_binds_cwd", "plan", "db, ", "cwd-only.xml", false, []string{"db", "."}},
		{"raw_plan_empty_tail_dropped", "plan", "db,", "master.xml", false, []string{"db"}},
		{"cache_empty_inherits_defaults", "cache", "", "master.xml", false, nil},
		{"cache_middle_binds_cwd", "cache", "db,,shared", "cwd-only.xml", false, []string{"db", ".", "shared"}},
		{"alias_prepare_middle_binds_alias", "prepare", "db,,shared", "cwd-only.xml", true, []string{"db", ".", "shared"}},
		{"alias_plan_empty_inherits_alias_defaults", "plan", "", "master.xml", true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			temp := issue173CanonicalTempDir(t)
			setTestDirs(t, temp)
			workspace := writeAliasWorkspace(t, temp, "http://example.invalid")
			base := filepath.Join(workspace, "nested", "invocation")
			if tc.alias {
				base = filepath.Join(workspace, "aliases")
			}
			const defaults = "liquibase.searchPath=db\n"
			const selected = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="selected" author="sqlrs"><sql>select 701;</sql></changeSet></databaseChangeLog>`
			writeTestFile(t, base, "liquibase.properties", defaults)
			writeTestFile(t, base, "db/master.xml", selected)
			writeTestFile(t, base, "cwd-only.xml", selected)
			writeTestFile(t, base, "shared/unrelated.xml", `<databaseChangeLog/>`)
			// A conflicting main exists outside the defaults-selected root.
			writeTestFile(t, base, "master.xml", `<databaseChangeLog/>`)
			caller := base
			if tc.alias {
				caller = filepath.Join(workspace, "nested", "caller")
				writeTestFile(t, caller, "cwd-only.xml", `<databaseChangeLog/>`)
			}
			withWorkingDir(t, caller)
			lbArgs := []string{"update", "--changelog-file", tc.main, "--search-path", tc.search}
			var command []string
			if tc.alias {
				aliasText := "kind: lb\nimage: image\nargs:\n"
				for _, arg := range lbArgs {
					quoted, _ := json.Marshal(arg)
					aliasText += "  - " + string(quoted) + "\n"
				}
				writePrepareAliasFile(t, workspace, "aliases/search.prep.s9s.yaml", aliasText)
				command = []string{tc.command}
				if tc.command == "prepare" {
					command = append(command, "--no-watch")
				}
				aliasRef, relErr := filepath.Rel(caller, filepath.Join(base, "search"))
				if relErr != nil {
					t.Fatal(relErr)
				}
				command = append(command, filepath.ToSlash(aliasRef))
			} else {
				command = []string{tc.command + ":lb", "--image", "image"}
				if tc.command == "cache" {
					command = []string{"cache", "explain", "prepare:lb", "--image", "image"}
				} else if tc.command == "prepare" {
					command = append(command, "--no-watch")
				}
				command = append(command, "--")
				command = append(command, lbArgs...)
			}
			var observed []cli.PrepareOptions
			oldSubmit, oldPlan, oldExplain := submitPrepareFn, runPlanFn, explainPrepareCacheFn
			t.Cleanup(func() { submitPrepareFn, runPlanFn, explainPrepareCacheFn = oldSubmit, oldPlan, oldExplain })
			submitPrepareFn = func(_ context.Context, opts cli.PrepareOptions) (client.PrepareJobAccepted, error) {
				observed = append(observed, opts)
				return client.PrepareJobAccepted{JobID: "search-job", StatusURL: "/v1/prepare-jobs/search-job"}, nil
			}
			runPlanFn = func(_ context.Context, opts cli.PrepareOptions) (cli.PlanResult, error) {
				observed = append(observed, opts)
				return cli.PlanResult{PrepareKind: "lb", ImageID: "image", Tasks: []client.PlanTask{{TaskID: "plan", Type: "plan", PlannerKind: "lb"}, {TaskID: "step-0", Type: "state_execute", OutputStateID: "search-state"}}}, nil
			}
			explainPrepareCacheFn = func(_ context.Context, opts cli.PrepareOptions) (client.CacheExplainPrepareResponse, error) {
				observed = append(observed, opts)
				return client.CacheExplainPrepareResponse{Decision: "miss", ReasonCode: "no_matching_state"}, nil
			}
			out, err := captureRunStdout(t, func() error {
				return Run(append([]string{"--workspace", workspace, "--output=json"}, command...))
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(observed) != 1 {
				t.Fatalf("server executions=%d, want exactly one", len(observed))
			}
			opts := observed[0]
			resource, found := searchConsumerOperand(opts.LiquibaseArgs, "--changelog-file", "--changeLogFile")
			if !found || resource != tc.main {
				t.Errorf("resource operand=%q, want unchanged %q", resource, tc.main)
			}
			if filepath.Clean(opts.WorkDir) != filepath.Clean(base) {
				t.Errorf("logical work_dir=%q, want %q", opts.WorkDir, base)
			}
			if opts.SourceSync == nil || filepath.Clean(opts.SourceSync.WorkDir) != filepath.Clean(base) {
				t.Errorf("source-sync logical base differs: %+v", opts.SourceSync)
			}
			search, hasSearch := searchConsumerOperand(opts.LiquibaseArgs, "--searchPath", "--search-path")
			if tc.roots == nil {
				if hasSearch && search != "" {
					t.Errorf("empty override replaced defaults: %q", search)
				}
			} else {
				var want []string
				for _, root := range tc.roots {
					want = append(want, filepath.Join(base, root))
				}
				if !hasSearch || !reflect.DeepEqual(strings.Split(search, ","), want) {
					t.Errorf("bound roots=%q, want %q", search, want)
				}
			}
			if tc.command == "cache" {
				var result cli.CacheExplainResult
				if err := json.Unmarshal([]byte(out), &result); err != nil {
					t.Fatal(err)
				}
				selectedPath := filepath.Join(base, "db", "master.xml")
				if tc.main == "cwd-only.xml" {
					selectedPath = filepath.Join(base, tc.main)
				}
				relBase, _ := filepath.Rel(workspace, base)
				relSelected, _ := filepath.Rel(workspace, selectedPath)
				defaultHash, mainHash := sha256.Sum256([]byte(defaults)), sha256.Sum256([]byte(selected))
				want := []cli.CacheExplainInput{{Path: filepath.ToSlash(filepath.Join(relBase, "liquibase.properties")), Hash: hex.EncodeToString(defaultHash[:])}, {Path: filepath.ToSlash(relSelected), Hash: hex.EncodeToString(mainHash[:])}}
				if !reflect.DeepEqual(result.Inputs, want) {
					t.Errorf("trace selected wrong resources/bytes: %+v, want %+v", result.Inputs, want)
				}
			}
		})
	}
}

// TestLiquibaseSearchPathDiffSides checks the real diff dispatcher/collectors
// against independently written side bytes. A common absolute base would hide
// the modification; a zero-root list must not fall back to either side's cwd.
func TestLiquibaseSearchPathDiffSides(t *testing.T) {
	for _, search := range []string{"db,,shared", ","} {
		t.Run(search, func(t *testing.T) {
			left, right := issue173CanonicalTempDir(t), issue173CanonicalTempDir(t)
			for i, root := range []string{left, right} {
				writeTestFile(t, root, "db/unrelated.xml", `<databaseChangeLog/>`)
				writeTestFile(t, root, "shared/unrelated.xml", `<databaseChangeLog/>`)
				writeTestFile(t, root, "master.sql", "--liquibase formatted sql\n--changeset sqlrs:side\nselect "+[]string{"801", "802"}[i]+";\n")
			}
			var out bytes.Buffer
			err := runDiff(&out, nil, issue173CanonicalTempDir(t), []string{"--from-path", left, "--to-path", right, "plan:lb", "--", "update", "--changelog-file", "master.sql", "--search-path", search}, "json", false)
			if search == "," {
				if err == nil || out.Len() != 0 || strings.Contains(strings.ToLower(err.Error()), "searchpath is empty") {
					t.Fatalf("zero-root diff accepted or emitted partial result: %q %v", out.String(), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var result diff.JSONOutput
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if len(result.Modified) != 1 || result.Modified[0].Path != "master.sql" || len(result.Added) != 0 || len(result.Removed) != 0 {
				t.Fatalf("side-relative resource comparison lost: %+v", result)
			}
			for _, root := range []string{left, right} {
				if _, err := os.Stat(filepath.Join(root, "master.sql")); err != nil {
					t.Fatal("diff modified a source", err)
				}
			}
		})
	}
}

// TestLiquibaseSearchPathCommandRefusesInvalidShape proves SP04 before the
// server-execution boundary. The genuine binder runs for every command.
func TestLiquibaseSearchPathCommandRefusesInvalidShape(t *testing.T) {
	for _, command := range []string{"prepare", "plan", "cache"} {
		for _, shape := range []struct {
			name string
			args []string
		}{
			{"missing_operand", []string{"--search-path"}},
			{"duplicate_nonempty", []string{"--search-path=db", "--searchPath=."}},
			{"duplicate_empty_first", []string{"--search-path=", "--searchPath=db"}},
			{"duplicate_empty_last", []string{"--searchPath", "db", "--search-path="}},
		} {
			t.Run(command+"/"+shape.name, func(t *testing.T) {
				temp := issue173CanonicalTempDir(t)
				setTestDirs(t, temp)
				workspace := writeAliasWorkspace(t, temp, "http://example.invalid")
				writeTestFile(t, workspace, "db/master.xml", `<databaseChangeLog/>`)
				// Keep lookup valid even if a regressed parser accepts both
				// options, so a missing main cannot masquerade as shape refusal.
				writeTestFile(t, workspace, "master.xml", `<databaseChangeLog/>`)
				withWorkingDir(t, workspace)
				calls := 0
				oldSubmit, oldPlan, oldExplain := submitPrepareFn, runPlanFn, explainPrepareCacheFn
				t.Cleanup(func() { submitPrepareFn, runPlanFn, explainPrepareCacheFn = oldSubmit, oldPlan, oldExplain })
				submitPrepareFn = func(context.Context, cli.PrepareOptions) (client.PrepareJobAccepted, error) {
					calls++
					return client.PrepareJobAccepted{JobID: "unexpected"}, nil
				}
				runPlanFn = func(context.Context, cli.PrepareOptions) (cli.PlanResult, error) {
					calls++
					return cli.PlanResult{PrepareKind: "lb", ImageID: "image", Tasks: []client.PlanTask{{TaskID: "step-0", Type: "state_execute", OutputStateID: "unexpected-state"}}}, nil
				}
				explainPrepareCacheFn = func(context.Context, cli.PrepareOptions) (client.CacheExplainPrepareResponse, error) {
					calls++
					return client.CacheExplainPrepareResponse{}, nil
				}
				args := []string{"--workspace", workspace, command + ":lb", "--image", "image"}
				if command == "cache" {
					args = []string{"--workspace", workspace, "cache", "explain", "prepare:lb", "--image", "image"}
				} else if command == "prepare" {
					args = append(args, "--no-watch")
				}
				args = append(args, "--", "update", "--changelog-file", "master.xml")
				args = append(args, shape.args...)
				_, err := captureRunStdout(t, func() error { return Run(args) })
				if err == nil || calls != 0 {
					t.Fatalf("invalid search shape reached execution: calls=%d err=%v", calls, err)
				}
			})
		}
	}
}

// TestLiquibaseSearchPathAliasCheckAndCreate checks both public consumers at
// the alias directory, independently of the process cwd (SP08).
func TestLiquibaseSearchPathAliasCheckAndCreate(t *testing.T) {
	for _, shape := range []struct {
		name  string
		args  []string
		valid bool
	}{
		{"retained_empty", []string{"--search-path", "db,,shared"}, true},
		{"missing_operand", []string{"--search-path"}, false},
		{"duplicate", []string{"--search-path=db", "--searchPath=."}, false},
	} {
		for _, action := range []string{"check", "create"} {
			t.Run(action+"/"+shape.name, func(t *testing.T) {
				temp := issue173CanonicalTempDir(t)
				setTestDirs(t, temp)
				workspace := writeAliasWorkspace(t, temp, "http://example.invalid")
				base := filepath.Join(workspace, "aliases")
				writeTestFile(t, base, "master.xml", `<databaseChangeLog/>`)
				writeTestFile(t, base, "db/unrelated.xml", `<databaseChangeLog/>`)
				writeTestFile(t, base, "shared/unrelated.xml", `<databaseChangeLog/>`)
				const sentinel = "keep unrelated source\n"
				writeTestFile(t, base, "sentinel", sentinel)
				lbArgs := append([]string{"update", "--changelog-file", "master.xml"}, shape.args...)
				var args []string
				if action == "create" {
					withWorkingDir(t, base)
					args = append([]string{"--workspace", workspace, "alias", "create", "created", "prepare:lb", "--"}, lbArgs...)
				} else {
					text := "kind: lb\nargs:\n"
					for _, arg := range lbArgs {
						quoted, _ := json.Marshal(arg)
						text += "  - " + string(quoted) + "\n"
					}
					writePrepareAliasFile(t, workspace, "aliases/checked.prep.s9s.yaml", text)
					caller := filepath.Join(workspace, "caller")
					writeTestFile(t, caller, "master.xml", "poison: not a changelog\n")
					withWorkingDir(t, caller)
					aliasRef, relErr := filepath.Rel(caller, filepath.Join(base, "checked"))
					if relErr != nil {
						t.Fatal(relErr)
					}
					args = []string{"--workspace", workspace, "--output=json", "alias", "check", "--prepare", filepath.ToSlash(aliasRef)}
				}
				out, err := captureRunStdout(t, func() error { return Run(args) })
				if (err == nil) != shape.valid {
					t.Fatalf("alias %s valid=%v err=%v output=%s", action, shape.valid, err, out)
				}
				if action == "create" {
					created := filepath.Join(base, "created.prep.s9s.yaml")
					data, readErr := os.ReadFile(created)
					if !shape.valid {
						if !os.IsNotExist(readErr) {
							t.Fatalf("invalid alias created a file: %q %v", data, readErr)
						}
					} else {
						if readErr != nil {
							t.Fatal(readErr)
						}
						_, checkErr := captureRunStdout(t, func() error {
							return Run([]string{"--workspace", workspace, "alias", "check", "--prepare", "created"})
						})
						if checkErr != nil {
							t.Fatal("created alias lost its search semantics", checkErr)
						}
					}
				} else if shape.valid {
					var report struct{ Checked, Valid, Invalid int }
					if err := json.Unmarshal([]byte(out), &report); err != nil || report.Checked != 1 || report.Valid != 1 || report.Invalid != 0 {
						t.Fatalf("alias check did not validate exactly one alias: %s %v", out, err)
					}
				}
				if data, err := os.ReadFile(filepath.Join(base, "sentinel")); err != nil || string(data) != sentinel {
					t.Fatal("alias operation changed unrelated bytes", err)
				}
			})
		}
	}
}
