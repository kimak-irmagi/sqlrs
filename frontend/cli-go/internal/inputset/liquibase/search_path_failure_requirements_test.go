package liquibase

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
)

// TestLiquibaseSearchPathRequiresFileContext covers SP23's missing-context
// refusal and SP04's syntax precedence. A real host file does not authorize an
// implicit filesystem fallback when the selected-source context is absent.
func TestLiquibaseSearchPathRequiresFileContext(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "master.xml")
	const source = "<databaseChangeLog/>"
	writeFile(t, file, source)
	for _, tc := range []struct {
		name string
		args []string
		code string
	}{
		{"missing_context", []string{"update", "--changelog-file=master.xml"}, "missing_context"},
		{"duplicate_before_context", []string{"--searchPath=", "--search-path=."}, "duplicate_search_path"},
		{"missing_operand_before_context", []string{"--searchPath"}, "missing_path_arg"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			binding, err := BindInvocationInputs(tc.args, inputset.NewWorkspaceResolver(root, root, nil), nil)
			var inputErr *inputset.UserError
			if !errors.As(err, &inputErr) || inputErr.Code != tc.code {
				t.Errorf("unexpected refusal: %v, want %s", err, tc.code)
			}
			if len(binding.Inputs.Entries) != 0 || len(binding.Resources) != 0 || binding.Search.Mode != "" {
				t.Error("refusal returned a partial binding", binding)
			}
			if data, readErr := (inputset.OSFileSystem{}).ReadFile(file); readErr != nil || string(data) != source {
				t.Error("refusal changed the host file", readErr)
			}
		})
	}
}

// searchContractFaultFS injects a named resource failure, not a read ordinal.
// This keeps SP11's "unreadable is not absent" assertion independent of the
// collector's incidental traversal count and permits ordinary real FS controls.
type searchContractFaultFS struct {
	inputset.FileSystem
	path, operation string
	problem         error
	hits            int
}

func (f *searchContractFaultFS) Stat(path string) (fs.FileInfo, error) {
	if f.operation == "stat" && filepath.Clean(path) == f.path {
		f.hits++
		return nil, f.problem
	}
	return f.FileSystem.Stat(path)
}

func (f *searchContractFaultFS) ReadFile(path string) ([]byte, error) {
	if f.operation == "read" && filepath.Clean(path) == f.path {
		f.hits++
		return nil, f.problem
	}
	return f.FileSystem.ReadFile(path)
}

func (f *searchContractFaultFS) ReadDir(path string) ([]fs.DirEntry, error) {
	if f.operation == "list" && filepath.Clean(path) == f.path {
		f.hits++
		return nil, f.problem
	}
	return f.FileSystem.ReadDir(path)
}

// TestLiquibaseSearchPathLookupFailuresRemainFailures traverses public
// normalize/collection boundaries. An unreadable first-root candidate must
// neither be replaced by a second-root file nor by workspace/cwd poison.
func TestLiquibaseSearchPathLookupFailuresRemainFailures(t *testing.T) {
	for _, tc := range []struct{ name, path, operation, body string }{
		{"first_candidate_permission", "invocation/db/child.xml", "stat", `<include file="child.xml" relativeToChangelogFile="false"/>`},
		{"first_candidate_read", "invocation/db/child.xml", "read", `<include file="child.xml" relativeToChangelogFile="false"/>`},
		{"main_read", "invocation/db/master.xml", "read", ``},
		{"defaults_read", "invocation/liquibase.properties", "read", ``},
		{"include_all_listing", "invocation/db/includes", "list", `<includeAll path="includes" relativeToChangelogFile="true"/>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolver, _, contents := searchSelectionFixture(t, []byte("# failure fixture\nliquibase.duplicateFileMode=WARN\n"), false)
			contents["invocation/db/master.xml"] = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog">` + tc.body + `</databaseChangeLog>`
			for _, name := range []string{"invocation/db/child.xml", "invocation/shared/child.xml", "child.xml", "invocation/child.xml", "invocation/db/includes/one.xml"} {
				contents[name] = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"/>`
			}
			for name, content := range contents {
				writeFile(t, filepath.Join(resolver.Root, filepath.FromSlash(name)), content)
			}
			problem := errors.Join(fs.ErrPermission, errors.New("owned-search-input-unreadable"))
			faults := &searchContractFaultFS{FileSystem: inputset.OSFileSystem{}, path: filepath.Join(resolver.Root, filepath.FromSlash(tc.path)), operation: tc.operation, problem: problem}
			args, err := NormalizeArgs([]string{"update", "--changelog-file", filepath.Join(resolver.BaseDir, "db", "master.xml"), "--search-path", "db,shared"}, resolver, true)
			if err != nil {
				t.Fatal("valid argument shape refused before intended failure", err)
			}
			set, err := CollectInvocationInputs(args, resolver, faults)
			if faults.hits == 0 {
				t.Error("named failure was never observed")
			}
			if err == nil || len(set.Entries) != 0 || !strings.Contains(err.Error(), problem.Error()) {
				t.Fatalf("read refusal became absence/fallback/partial closure: %+v err=%v hits=%d", set, err, faults.hits)
			}
		})
	}
}
