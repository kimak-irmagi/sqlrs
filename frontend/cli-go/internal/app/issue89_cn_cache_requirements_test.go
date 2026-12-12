// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/client"
	"github.com/sqlrs/cli/internal/config"
	"github.com/sqlrs/cli/internal/inputset"
	"github.com/sqlrs/cli/internal/refctx"
)

// CN06.1/2 add missing wrapper/alias levels. Existing top-level help, raw
// watch and empty-kind tests remain separate regression controls.
func TestIssue89CNCacheWrapperShortCircuits(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
		help bool
	}{
		{"empty", nil, "requires a wrapped prepare stage", false},
		{"wrong-action", []string{"unknown"}, "only supports explain", false},
		{"unicode", []string{"explain", "prepare:psql", "—watch"}, "", false},
		{"explain-help", []string{"explain", "--help"}, "", true},
		{"alias-help", []string{"explain", "prepare", "--help"}, "", true},
		{"raw-help", []string{"explain", "prepare:psql", "--help"}, "", true},
		{"alias-watch", []string{"explain", "prepare", "--watch", "cf"}, "does not support --watch/--no-watch", false},
		{"alias-no-watch", []string{"explain", "prepare", "--no-watch", "cf"}, "does not support --watch/--no-watch", false},
		{"alias-provenance", []string{"explain", "prepare", "--provenance-path", "owned.json", "cf"}, "does not support --provenance-path", false},
		{"raw-psql-provenance", []string{"explain", "prepare:psql", "--provenance-path", "owned.json", "--", "-c", "select 1"}, "does not support --provenance-path", false},
		{"raw-lb-provenance", []string{"explain", "prepare:lb", "--provenance-path", "owned.json", "--", "update"}, "does not support --provenance-path", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			var out, diagnostics bytes.Buffer
			oldExplain, oldPsql, oldLB := explainPrepareCacheFn, bindPreparePsqlInputsFn, bindPrepareLiquibaseInputsFn
			t.Cleanup(func() {
				explainPrepareCacheFn, bindPreparePsqlInputsFn, bindPrepareLiquibaseInputsFn = oldExplain, oldPsql, oldLB
			})
			explainPrepareCacheFn = func(context.Context, cli.PrepareOptions) (client.CacheExplainPrepareResponse, error) {
				t.Fatal("wrapper refusal submitted explain")
				return client.CacheExplainPrepareResponse{}, nil
			}
			bindPreparePsqlInputsFn = func(cli.PrepareOptions, string, string, prepareArgs, *refctx.Context, io.Reader) (prepareStageBinding, error) {
				t.Fatal("wrapper refusal bound psql")
				return prepareStageBinding{}, nil
			}
			bindPrepareLiquibaseInputsFn = func(cli.PrepareOptions, string, string, prepareArgs, *refctx.Context, bool) (prepareStageBinding, error) {
				t.Fatal("wrapper refusal bound Liquibase")
				return prepareStageBinding{}, nil
			}
			err := runCache(&out, &diagnostics, cli.PrepareOptions{}, config.LoadedConfig{}, root, root, tc.args, "human")
			if tc.help {
				if err != nil || !strings.Contains(out.String(), "sqlrs cache explain") {
					t.Fatal("lost matching cache help", err)
				}
			} else {
				var exit *ExitError
				if !errors.As(err, &exit) || exit.Code != 2 || !strings.Contains(err.Error(), tc.want) {
					t.Fatal("wrong wrapper refusal", err)
				}
			}
			if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
				t.Fatal("wrapper refusal changed workspace", entries, err)
			}
		})
	}
}

// CN06.3/4: the real binder runs first. A named source read is armed only at
// its successful return, independently proving the fault belongs to trace,
// not an earlier collector or an arbitrary read ordinal. No product seam added.
func TestIssue89CNCacheStageOrderingAndCleanup(t *testing.T) {
	for _, outcome := range []string{"trace-refused", "explain-refused", "human-control", "json-control"} {
		t.Run(outcome, func(t *testing.T) {
			root := t.TempDir()
			namespace := issue89StageTemp(t)
			source := filepath.Join(root, "query.sql")
			contents := "select 1;\n"
			if err := os.WriteFile(source, []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			fs := &issue89CNSourceFS{FileSystem: inputset.OSFileSystem{}, source: source}
			ctx := &refctx.Context{WorkspaceRoot: root, BaseDir: root, RefMode: "blob", FileSystem: fs}
			oldBind, oldExplain := bindPreparePsqlInputsFn, explainPrepareCacheFn
			t.Cleanup(func() { bindPreparePsqlInputsFn, explainPrepareCacheFn = oldBind, oldExplain })
			stage := ""
			bindCalls, explainCalls := 0, 0
			problem := errors.New("cn-stage-refused")
			bindPreparePsqlInputsFn = func(opts cli.PrepareOptions, workspace, cwd string, p prepareArgs, ref *refctx.Context, stdin io.Reader) (prepareStageBinding, error) {
				bindCalls++
				bound, err := bindPreparePsqlInputs(opts, workspace, cwd, p, ref, stdin)
				if err != nil {
					t.Fatal("real binder did not succeed before intended fault", err)
				}
				if len(bound.PsqlArgs) != 2 || bound.PsqlArgs[0] != "-f" || bound.cleanup == nil {
					t.Fatal("fixture did not create real file binding")
				}
				stage = filepath.Dir(bound.PsqlArgs[1])
				if filepath.Dir(stage) != namespace {
					t.Fatal("stage escaped owned namespace")
				}
				if data, err := os.ReadFile(bound.PsqlArgs[1]); err != nil || string(data) != contents {
					t.Fatal("bound stage not ready before trace", err)
				}
				if fs.reads == 0 {
					t.Fatal("binding did not read actual source")
				}
				fs.bound = true
				if outcome == "trace-refused" {
					fs.readErr = problem
				}
				return bound, nil
			}
			explainPrepareCacheFn = func(context.Context, cli.PrepareOptions) (client.CacheExplainPrepareResponse, error) {
				explainCalls++
				if !fs.bound || fs.traceReads == 0 {
					t.Fatal("explain preceded successful trace input collection")
				}
				if _, err := os.Stat(stage); err != nil {
					t.Fatal("owned stage vanished before explain", err)
				}
				if outcome == "explain-refused" {
					return client.CacheExplainPrepareResponse{}, problem
				}
				return client.CacheExplainPrepareResponse{Decision: "miss", ReasonCode: "no_matching_state", Signature: "cn-signature", ResolvedImageID: "image"}, nil
			}
			format := "human"
			if outcome == "json-control" {
				format = "json"
			}
			var out, diagnostics bytes.Buffer
			err := runCacheStage(&out, &diagnostics, cli.PrepareOptions{}, config.LoadedConfig{}, stageRunRequest{mode: stageModePrepare, class: "raw", kind: "psql", parsed: prepareArgs{Image: "image", PsqlArgs: []string{"-f", "query.sql"}}, workspaceRoot: root, cwd: root, invocationCwd: root, ref: ctx, output: format})
			if bindCalls != 1 || fs.traceReads == 0 {
				t.Fatal("missing independent binding/trace evidence", bindCalls, fs.traceReads)
			}
			if outcome == "trace-refused" || outcome == "explain-refused" {
				if err == nil || !strings.Contains(err.Error(), problem.Error()) || out.Len() != 0 {
					t.Fatal("lost intended stage refusal", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if format == "json" {
					var decoded map[string]any
					if json.Unmarshal(out.Bytes(), &decoded) != nil || decoded["decision"] != "miss" {
						t.Fatal("lost cache JSON")
					}
				} else if !strings.Contains(out.String(), "decision: miss") {
					t.Fatal("lost cache output")
				}
			}
			wantExplain := 1
			if outcome == "trace-refused" {
				wantExplain = 0
			}
			if explainCalls != wantExplain {
				t.Fatal("wrong next-stage execution", explainCalls, wantExplain)
			}
			if _, err := os.Stat(stage); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("owned stage leaked", err)
			}
			issue89AssertEmptyStageNamespace(t, namespace)
			if data, err := os.ReadFile(source); err != nil || string(data) != contents {
				t.Fatal("cache changed source", err)
			}
		})
	}
}

// CN05.1 is a genuine blob materialization observation, complementing existing
// rewrite/converter helpers. The complete source tree remains unchanged.
func TestIssue89CNLiquibaseBlobArtifacts(t *testing.T) {
	for _, equals := range []bool{false, true} {
		for _, searchFlag := range []string{"--searchPath", "--search-path"} {
			t.Run(searchFlag+map[bool]string{false: "/split-defaults", true: "/equals-defaults"}[equals], func(t *testing.T) {
				root := issue173CanonicalTempDir(t)
				namespace := issue89StageTemp(t)
				for name, data := range map[string]string{
					"master.xml":          "<databaseChangeLog><changeSet id=\"cn05\" author=\"sqlrs\"><loadData tableName=\"cn05\" file=\"data.csv\"/></changeSet></databaseChangeLog>\n",
					"defaults.properties": "x=y\n", "search/data.csv": "a,b\n",
					"search/unreferenced.csv": "excluded\n", "unrelated": "preserved",
				} {
					writeTestFile(t, root, name, data)
				}
				args := []string{"update", "--changelog-file", "master.xml"}
				if equals {
					args = append(args, "--defaults-file=defaults.properties")
				} else {
					args = append(args, "--defaults-file", "defaults.properties")
				}
				args = append(args, searchFlag, filepath.Join(root, "search")+", ")
				ctx := &refctx.Context{WorkspaceRoot: root, BaseDir: root, RefMode: "blob", FileSystem: inputset.OSFileSystem{}}
				bound, err := bindPrepareLiquibaseInputs(cli.PrepareOptions{}, root, root, prepareArgs{PsqlArgs: args}, ctx, false)
				if err != nil || bound.cleanup == nil {
					t.Fatal("valid blob artifact binding refused", err)
				}
				t.Cleanup(func() {
					if err := bound.cleanup(); err != nil {
						t.Error(err)
					}
				})
				entries, err := os.ReadDir(namespace)
				if err != nil || len(entries) != 1 || !entries[0].IsDir() {
					t.Fatal("missing owned stage", err)
				}
				stage := filepath.Join(namespace, entries[0].Name())
				for _, name := range []string{"master.xml", "defaults.properties", "search/data.csv"} {
					if _, err := os.Stat(filepath.Join(stage, name)); err != nil {
						t.Fatal("local artifact not staged", name, err)
					}
				}
				resource, found := searchConsumerOperand(bound.LiquibaseArgs, "--changelog-file")
				if _, err := os.Stat(filepath.Join(stage, "search", "unreferenced.csv")); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("unreferenced search-root file entered exact capture", err)
				}
				if !found || resource != "master.xml" {
					t.Fatal("relative resource name lost", bound.LiquibaseArgs)
				}
				defaults, found := searchConsumerOperand(bound.LiquibaseArgs, "--defaults-file")
				if !found || defaults != filepath.Join(stage, "defaults.properties") {
					t.Fatal("defaults stage binding lost", bound.LiquibaseArgs)
				}
				search, found := searchConsumerOperand(bound.LiquibaseArgs, "--searchPath", "--search-path")
				if !found || search != filepath.Join(stage, "search")+","+stage || filepath.Clean(bound.WorkDir) != filepath.Clean(stage) {
					t.Fatal("ordered local/cwd roots or logical base lost", bound.LiquibaseArgs, bound.WorkDir)
				}
				if err := bound.cleanup(); err != nil {
					t.Fatal(err)
				}
				issue89AssertEmptyStageNamespace(t, namespace)
				if got, err := os.ReadFile(filepath.Join(root, "unrelated")); err != nil || string(got) != "preserved" {
					t.Fatal("cleanup damaged unrelated data", err)
				}
				if got, err := os.ReadFile(filepath.Join(root, "search", "unreferenced.csv")); err != nil || string(got) != "excluded\n" {
					t.Fatal("cleanup damaged unreferenced search-root file", err)
				}
			})
		}
	}
}
