package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/inputset"
	inputliquibase "github.com/sqlrs/cli/internal/inputset/liquibase"
	"github.com/sqlrs/cli/internal/refctx"
)

// TestLiquibaseSearchPathBlobStagesOnlyBoundClosure implements approved SP12:
// required files/parents share one logical view, while unrelated workspace
// bytes are absent. Significant Unicode roots and a retained cwd root preserve
// their coordinates; see the search-path amendment §§2–4.
func TestLiquibaseSearchPathBlobStagesOnlyBoundClosure(t *testing.T) {
	for _, rootName := range []string{"db", "\u2003"} {
		t.Run(rootName, func(t *testing.T) {
			root := issue173CanonicalTempDir(t)
			namespace := issue89StageTemp(t)
			files := map[string]string{
				"config/lb.properties":           "liquibase.command.contextFilter=dev\n",
				rootName + "/master.xml":         `<databaseChangeLog><include file="nested/child.xml" relativeToChangelogFile="true"/></databaseChangeLog>`,
				rootName + "/nested/child.xml":   `<databaseChangeLog><changeSet id="stage" author="sqlrs"><sqlFile path="payload.sql" relativeToChangelogFile="true"/><loadData file="seed.csv" relativeToChangelogFile="true" tableName="seed"/></changeSet></databaseChangeLog>`,
				rootName + "/nested/payload.sql": "select 17312;\n",
				rootName + "/nested/seed.csv":    "id\n17312\n",
			}
			for name, data := range files {
				writeTestFile(t, root, filepath.FromSlash(name), data)
			}
			const sentinel = "unrelated mutable bytes must stay outside the stage\n"
			writeTestFile(t, root, "unrelated/poison.txt", sentinel)
			bound, err := bindPrepareLiquibaseInputs(cli.PrepareOptions{}, root, root, prepareArgs{PsqlArgs: []string{
				"update", "--defaults-file=config/lb.properties", "--changelog-file=master.xml", "--search-path", rootName + ", ",
			}}, &refctx.Context{WorkspaceRoot: root, BaseDir: root, RefMode: "blob", FileSystem: inputset.OSFileSystem{}}, false)
			if bound.cleanup != nil {
				t.Cleanup(func() {
					if err := bound.cleanup(); err != nil {
						t.Error(err)
					}
				})
			}
			if err != nil {
				t.Fatal(err)
			}
			main, found := searchConsumerOperand(bound.LiquibaseArgs, "--changelog-file")
			if !found || main != "master.xml" {
				t.Fatalf("resource changed: args=%q", bound.LiquibaseArgs)
			}
			search, found := searchConsumerOperand(bound.LiquibaseArgs, "--searchPath", "--search-path")
			wantSearch := filepath.Join(bound.WorkDir, rootName) + "," + bound.WorkDir
			if !found || search != wantSearch {
				t.Errorf("selected coordinates changed: search=%q want=%q", search, wantSearch)
			}
			var actual, expected []string
			for name, want := range files {
				expected = append(expected, name)
				data, err := os.ReadFile(filepath.Join(bound.WorkDir, filepath.FromSlash(name)))
				if err != nil || string(data) != want {
					t.Errorf("captured %q changed/missing: %v", name, err)
				}
			}
			if err := filepath.WalkDir(bound.WorkDir, func(path string, entry fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if !entry.IsDir() {
					rel, err := filepath.Rel(bound.WorkDir, path)
					if err != nil {
						return err
					}
					actual = append(actual, filepath.ToSlash(rel))
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			sort.Strings(actual)
			sort.Strings(expected)
			if !reflect.DeepEqual(actual, expected) {
				t.Errorf("stage contains a different closure: got=%q want=%q", actual, expected)
			}
			if !strings.HasPrefix(bound.WorkDir, namespace+string(filepath.Separator)) {
				t.Fatal("stage escaped its owned namespace", bound.WorkDir)
			}
			if bound.cleanup == nil {
				t.Fatal("stage lost cleanup ownership")
			}
			if err := bound.cleanup(); err != nil {
				t.Fatal(err)
			}
			issue89AssertEmptyStageNamespace(t, namespace)
			for name, want := range files {
				if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))); err != nil || string(data) != want {
					t.Error("staging changed the source", name, err)
				}
			}
			if data, err := os.ReadFile(filepath.Join(root, "unrelated", "poison.txt")); err != nil || string(data) != sentinel {
				t.Error("staging changed unrelated source", err)
			}
		})
	}
}

// TestLiquibaseSearchPathBlobCaptureRejectsChangedInputs covers approved SP11:
// captured dependencies must still match when staged; failure after one copied
// file cleans only the disposable stage and never rewrites the source.
func TestLiquibaseSearchPathBlobCaptureRejectsChangedInputs(t *testing.T) {
	for _, mutation := range []string{"changed", "missing"} {
		t.Run(mutation, func(t *testing.T) {
			root := issue173CanonicalTempDir(t)
			namespace := issue89StageTemp(t)
			const main = `<databaseChangeLog><include file="child.xml" relativeToChangelogFile="true"/></databaseChangeLog>`
			writeTestFile(t, root, "master.xml", main)
			writeTestFile(t, root, "child.xml", "<databaseChangeLog/>")
			writeTestFile(t, root, "sentinel", "keep unrelated source")
			binding, err := inputliquibase.BindInvocationInputs([]string{"update", "--changelog-file=master.xml"}, inputset.NewWorkspaceResolver(root, root, nil), inputset.OSFileSystem{})
			if err != nil {
				t.Fatal(err)
			}
			const poison = "<databaseChangeLog><!-- changed after capture --></databaseChangeLog>"
			child := filepath.Join(root, "child.xml")
			if mutation == "changed" {
				writeTestFile(t, root, "child.xml", poison)
			} else if err := os.Remove(child); err != nil {
				t.Fatal(err)
			}
			stage, err := materializeLiquibaseRefInputs(root, root, binding, inputset.OSFileSystem{})
			if stage != "" {
				if !strings.HasPrefix(stage, namespace+string(filepath.Separator)) {
					t.Fatal("unexpected stage outside owned namespace", stage)
				}
				t.Cleanup(func() { _ = os.RemoveAll(stage) })
				t.Error("failed capture returned a stage", stage)
			}
			if mutation == "changed" {
				var inputErr *inputset.UserError
				if !errors.As(err, &inputErr) || inputErr.Code != "input_changed" {
					t.Error("changed captured bytes were accepted", err)
				}
				if data, readErr := os.ReadFile(child); readErr != nil || string(data) != poison {
					t.Error("refusal changed the source", readErr)
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				t.Error("missing dependency did not retain its error", err)
			}
			issue89AssertEmptyStageNamespace(t, namespace)
			if data, err := os.ReadFile(filepath.Join(root, "master.xml")); err != nil || string(data) != main {
				t.Error("refusal changed the root resource", err)
			}
			if data, err := os.ReadFile(filepath.Join(root, "sentinel")); err != nil || string(data) != "keep unrelated source" {
				t.Error("refusal changed unrelated source", err)
			}
		})
	}
}

// TestLiquibaseSearchPathBlobStagesEmptySelectedView covers SP09/SP12's absence
// boundary: an empty selected input closure cannot borrow dirty live defaults.
// It tests source projection, without claiming a valid native migration.
func TestLiquibaseSearchPathBlobStagesEmptySelectedView(t *testing.T) {
	root := issue173CanonicalTempDir(t)
	namespace := issue89StageTemp(t)
	searchRevisionGit(t, root, "init", "-q")
	searchRevisionGit(t, root, "config", "user.name", "sqlrs test")
	searchRevisionGit(t, root, "config", "user.email", "test@example.invalid")
	writeTestFile(t, root, "README", "selected revision has no Liquibase inputs\n")
	searchRevisionGit(t, root, "add", "README")
	searchRevisionGit(t, root, "commit", "-q", "-m", "empty selected input view")
	const poison = "liquibase.command.contextFilter=dirty-live-defaults\n"
	writeTestFile(t, root, "liquibase.properties", poison)
	bound, err := bindPrepareLiquibaseInputs(cli.PrepareOptions{}, root, root, prepareArgs{Ref: "HEAD", RefMode: "blob", PsqlArgs: []string{"update"}}, nil, false)
	if bound.cleanup != nil {
		t.Cleanup(func() {
			if err := bound.cleanup(); err != nil {
				t.Error(err)
			}
		})
	}
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(bound.WorkDir, namespace+string(filepath.Separator)) || bound.cleanup == nil {
		t.Fatal("empty selected view reused a live directory", bound.WorkDir)
	}
	if entries, err := os.ReadDir(bound.WorkDir); err != nil || len(entries) != 0 {
		t.Fatalf("empty selected closure gained inputs: entries=%v err=%v", entries, err)
	}
	if err := bound.cleanup(); err != nil {
		t.Fatal(err)
	}
	issue89AssertEmptyStageNamespace(t, namespace)
	if data, err := os.ReadFile(filepath.Join(root, "liquibase.properties")); err != nil || string(data) != poison {
		t.Error("staging changed the dirty live file", err)
	}
}
