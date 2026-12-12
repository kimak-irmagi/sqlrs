package app

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/inputset"
	"github.com/sqlrs/cli/internal/refctx"
)

// issue89StageTemp isolates the actual staging namespace, making leaked stages
// observable without inspecting or deleting another test's temporary files.
func issue89StageTemp(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, root)
	}
	return root
}

func issue89AssertEmptyStageNamespace(t *testing.T, root string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("owned staging namespace leaked: %v %v", entries, err)
	}
}

// CR01/02/04: rejected binding returns no partial arguments and removes only
// its owned stage. The original input and cleanup problems remain observable.
// Requirements: sqlrs-ref.md, ref-flow.md and the approved #89 CLI follow-up.
func TestIssue89RefBindingFailureRetainsProblemsAndRemovesStage(t *testing.T) {
	for _, tool := range []string{"psql", "liquibase"} {
		for _, fault := range []string{"normalize", "stage-read"} {
			t.Run(tool+"/"+fault, func(t *testing.T) {
				root := t.TempDir()
				stage := issue89StageTemp(t)
				name, content := "query.sql", "select 1;\n"
				args := []string{"-f", name}
				if tool == "liquibase" {
					name, content = "master.xml", "<databaseChangeLog/>\n"
					args = []string{"update", "--changelog-file", name}
				}
				file := filepath.Join(root, name)
				fs := newScriptedFS(map[string][]byte{file: []byte(content)})
				reader := &issue89StageReadFS{FileSystem: fs, t: t, stage: stage}
				if fault == "normalize" {
					args = []string{"-f", ""}
					if tool == "liquibase" {
						args = []string{"update", "--changelog-file="}
					}
				}
				ctx := &refctx.Context{WorkspaceRoot: root, BaseDir: root, RefMode: "blob", FileSystem: reader}
				var binding prepareStageBinding
				var err error
				if tool == "psql" {
					binding, err = bindPreparePsqlInputs(cli.PrepareOptions{}, root, root, prepareArgs{PsqlArgs: args}, ctx, strings.NewReader(""))
				} else {
					binding, err = bindPrepareLiquibaseInputs(cli.PrepareOptions{}, root, root, prepareArgs{PsqlArgs: args}, ctx, false)
				}
				if err == nil || !reflect.DeepEqual(binding, prepareStageBinding{}) {
					t.Fatalf("binding refusal leaked a partial result: %+v %v", binding, err)
				}
				if fault == "stage-read" && (!reader.failed || !strings.Contains(err.Error(), "owned source read refused")) {
					t.Fatal("original materialization problem was replaced", err)
				}
				issue89AssertEmptyStageNamespace(t, stage)
				if string(fs.files[file]) != content {
					t.Fatal("binding refusal changed selected source")
				}
			})
		}
	}
}

// Fail only AFTER the actual stage exists, not at an earlier collection read.
// This proves the intended materialization cut rather than merely any error.
type issue89StageReadFS struct {
	inputset.FileSystem
	t      *testing.T
	stage  string
	failed bool
}

func (f *issue89StageReadFS) ReadFile(path string) ([]byte, error) {
	entries, err := os.ReadDir(f.stage)
	if err != nil {
		f.t.Fatal(err)
	}
	if len(entries) != 0 {
		if len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "sqlrs-ref-stage-") {
			f.t.Fatal("read fault does not identify one owned stage")
		}
		f.failed = true
		return nil, errors.New("owned source read refused")
	}
	return f.FileSystem.ReadFile(path)
}

// CR04's separate error-composition boundary preserves both problems. Blob
// contexts have no worktree cleanup callback; do not fabricate such a field.
// Existing ref_cleanup_test.go also retains real pipeline cleanup controls.
func TestIssue89RefCleanupCompositionKeepsPrimaryProblem(t *testing.T) {
	primary, cleanup := errors.New("primary input problem"), errors.New("owned cleanup problem")
	for _, problem := range []error{nil, primary} {
		for _, cleanupProblem := range []error{nil, cleanup} {
			got := combineBindingCleanupError(problem, cleanupProblem)
			if cleanupProblem == nil && got != problem || problem == nil && got != cleanupProblem {
				t.Fatal("single error identity changed", got)
			}
			if problem != nil && cleanupProblem != nil && (got == nil || !strings.Contains(got.Error(), primary.Error()) || !strings.Contains(got.Error(), cleanup.Error())) {
				t.Fatal("combined error lost a problem", got)
			}
		}
	}
}

// CR05's intact controls prove real staging and repeated cleanup before fault
// results are trusted. Source and unrelated caller files stay byte-for-byte.
func TestIssue89RefBlobCleanupOwnsOnlyItsStage(t *testing.T) {
	for _, tool := range []string{"psql", "liquibase"} {
		t.Run(tool, func(t *testing.T) {
			root := t.TempDir()
			stage := issue89StageTemp(t)
			name, content := "query.sql", "select 1;\n"
			args := []string{"-f", name}
			if tool == "liquibase" {
				name, content = "master.xml", "<databaseChangeLog/>\n"
				args = []string{"update", "--changelog-file", name}
			}
			source, unrelated := filepath.Join(root, name), filepath.Join(root, "unrelated")
			for path, data := range map[string]string{source: content, unrelated: "keep"} {
				if err := os.WriteFile(path, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx := &refctx.Context{WorkspaceRoot: root, BaseDir: root, RefMode: "blob", FileSystem: inputset.OSFileSystem{}}
			var binding prepareStageBinding
			var err error
			if tool == "psql" {
				binding, err = bindPreparePsqlInputs(cli.PrepareOptions{}, root, root, prepareArgs{PsqlArgs: args}, ctx, strings.NewReader(""))
			} else {
				binding, err = bindPrepareLiquibaseInputs(cli.PrepareOptions{}, root, root, prepareArgs{PsqlArgs: args}, ctx, false)
			}
			if err != nil || binding.cleanup == nil {
				t.Fatal("intact binding failed to stage its owner", err)
			}
			t.Cleanup(func() {
				if err := binding.cleanup(); err != nil {
					t.Error(err)
				}
			})
			bound := binding.PsqlArgs
			if tool == "liquibase" {
				bound = binding.LiquibaseArgs
			}
			staged := bound[len(bound)-1]
			rel, err := filepath.Rel(stage, staged)
			if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				t.Fatal("bound input is not in its owned stage", err)
			}
			if data, err := os.ReadFile(staged); err != nil || string(data) != content {
				t.Fatal("staging changed selected content", err)
			}
			for repeat := 0; repeat < 2; repeat++ {
				if err := binding.cleanup(); err != nil {
					t.Fatal("owned-stage cleanup is not repeatable", err)
				}
				issue89AssertEmptyStageNamespace(t, stage)
				for path, want := range map[string]string{source: content, unrelated: "keep"} {
					if data, err := os.ReadFile(path); err != nil || string(data) != want {
						t.Fatal("cleanup escaped its owner", err)
					}
				}
			}
		})
	}
}

// CR02: temporary-directory allocation failures happen before any output tree
// exists. A file in place of the temp directory is portable, unlike chmod faults.
func TestIssue89RefStageAllocationFailure(t *testing.T) {
	root := t.TempDir()
	blocker := filepath.Join(root, "not-a-directory")
	if err := os.WriteFile(blocker, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, blocker)
	}
	for _, tree := range []bool{false, true} {
		var path string
		var err error
		if tree {
			path, err = materializeRefTree(root, inputset.OSFileSystem{})
		} else {
			path, err = materializeRefFiles(root, nil, nil, inputset.OSFileSystem{})
		}
		if err == nil || path != "" {
			t.Fatalf("failed allocation returned a stage: %q %v", path, err)
		}
	}
	if data, err := os.ReadFile(blocker); err != nil || string(data) != "keep" {
		t.Fatal("allocation failure changed unrelated data", err)
	}
}

// The existing filesystem boundary can observe a deterministic destination
// collision after stage creation but before writing. Source shape stays valid;
// no impossible source tree or scheduler-dependent race is manufactured.
type issue89CollisionFS struct {
	inputset.FileSystem
	t        *testing.T
	stage    string
	injected bool
}

func (f *issue89CollisionFS) ReadFile(path string) ([]byte, error) {
	entries, err := os.ReadDir(f.stage)
	if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "sqlrs-ref-stage-") {
		f.t.Fatalf("collision is not bound to one owned stage: %v %v", entries, err)
	}
	if err := os.Mkdir(filepath.Join(f.stage, entries[0].Name(), filepath.Base(path)), 0700); err != nil {
		f.t.Fatal(err)
	}
	f.injected = true
	return f.FileSystem.ReadFile(path)
}

// CR02/05: a real destination write error removes its exact partial stage,
// preserving the original selected file and unrelated caller files.
func TestIssue89RefStageWriteCollisionRemovesPartialTree(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "query.sql")
	if err := os.WriteFile(source, []byte("select 1;"), 0600); err != nil {
		t.Fatal(err)
	}
	stage := issue89StageTemp(t)
	fs := &issue89CollisionFS{FileSystem: inputset.OSFileSystem{}, t: t, stage: stage}
	path, err := materializeRefFiles(root, []string{source}, nil, fs)
	if err == nil || path != "" || !fs.injected {
		t.Fatalf("write collision was not exercised: %q %v", path, err)
	}
	issue89AssertEmptyStageNamespace(t, stage)
	if data, err := os.ReadFile(source); err != nil || string(data) != "select 1;" {
		t.Fatal("stage failure changed caller input", err)
	}
}

// CR03/04: all supported spellings have the same local-path conversion failure
// contract. Conversion returns no prefix and leaves caller arguments untouched.
func TestIssue89LiquibasePathConversionRefusals(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "input")
	problem := errors.New("local path conversion refused")
	for _, flag := range []string{"--changelog-file", "--defaults-file", "--searchPath", "--search-path"} {
		for _, equals := range []bool{false, true} {
			args := []string{flag, path}
			if equals {
				args = []string{flag + "=" + path}
			}
			original := append([]string(nil), args...)
			got, err := convertLiquibaseHostPaths(args, func(string) (string, error) { return "", problem })
			if !errors.Is(err, problem) || got != nil || !reflect.DeepEqual(args, original) {
				t.Fatalf("partial conversion escaped for %v: %v %v", args, got, err)
			}
		}
	}
}

// CR03: rebasing preserves remote resources, empty search elements and argument
// order; split and equals forms must map the same exact local workspace.
func TestIssue89LiquibaseRebaseResourceKinds(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	local := filepath.Join(root, "input")
	mapped := filepath.Join(stage, "input")
	for _, flag := range []string{"--changelog-file", "--defaults-file"} {
		for _, value := range []string{local, "classpath:db/main.xml", "https://example.invalid/main.xml"} {
			wantValue := value
			if value == local {
				wantValue = mapped
			}
			for _, equals := range []bool{false, true} {
				args, want := []string{flag, value}, []string{flag, wantValue}
				if equals {
					args, want = []string{flag + "=" + value}, []string{flag + "=" + wantValue}
				}
				if got := rewriteLiquibaseArgsToRoot(args, root, stage); !reflect.DeepEqual(got, want) {
					t.Fatalf("resource kind changed: %v -> %v, want %v", args, got, want)
				}
			}
		}
	}
	for _, flag := range []string{"--searchPath", "--search-path"} {
		value := local + ", ,classpath:db,https://example.invalid/db,relative"
		wantValue := mapped + ",,classpath:db,https://example.invalid/db,relative"
		if got := rewriteLiquibaseArgsToRoot([]string{flag, value, "update"}, root, stage); !reflect.DeepEqual(got, []string{flag, wantValue, "update"}) {
			t.Fatal("split search path lost resource kinds/order", got)
		}
		if got := rewriteLiquibaseArgsToRoot([]string{flag + "=" + value, "update"}, root, stage); !reflect.DeepEqual(got, []string{flag + "=" + wantValue, "update"}) {
			t.Fatal("equals search path lost resource kinds/order", got)
		}
	}
}
