package app

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/config"
	"github.com/sqlrs/cli/internal/paths"
)

// searchRevisionGit runs Git only inside the test-owned repository. Empty
// hooks/templates and local identity avoid invoking the caller's commit hooks
// or signing configuration while creating SP09's immutable reference inputs.
func searchRevisionGit(t *testing.T, repo string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repo}, args...)...)
	data, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("fixture git %q failed: %v\n%s", args, err, data)
	}
	return strings.TrimSpace(string(data))
}

// TestLiquibaseSearchPathSelectedRevision exercises SP09 using actual Git
// worktrees/blob reads, the real stage binder and trace collector. It never
// submits SQL or substitutes live bytes for the selected revision.
func TestLiquibaseSearchPathSelectedRevision(t *testing.T) {
	for _, mode := range []string{"worktree", "blob"} {
		for _, tc := range []struct {
			name, search, flag string
			equals, none       bool
		}{
			{"ordinary_control", ".", "--search-path", false, false},
			{"retained_kebab_split", "db,,shared", "--search-path", false, false},
			{"retained_camel_split", "db,,shared", "--searchPath", false, false},
			{"retained_kebab_equals_defaults", "db,,shared", "--search-path", true, false},
			{"retained_camel_equals_defaults", "db,,shared", "--searchPath", true, false},
			{"empty_override", "", "--search-path", false, false},
			{"zero_roots", ",", "--search-path", false, true},
		} {
			// The four spellings are required in blob mode; worktree needs
			// representative semantics, not another spelling cross-product.
			if mode == "worktree" && strings.HasPrefix(tc.name, "retained_") && tc.name != "retained_kebab_split" {
				continue
			}
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				if _, err := exec.LookPath("git"); err != nil {
					t.Fatal("Git is required for SP09", err)
				}
				repo, template := issue173CanonicalTempDir(t), issue173CanonicalTempDir(t)
				searchRevisionGit(t, repo, "init", "--template", template, "--object-format=sha1")
				for _, setting := range [][2]string{{"user.name", "sqlrs-test"}, {"user.email", "sqlrs-test@example.invalid"}, {"core.autocrlf", "false"}, {"core.hooksPath", template}, {"commit.gpgsign", "false"}} {
					searchRevisionGit(t, repo, "config", setting[0], setting[1])
				}
				const baseRelative = "nested/invocation"
				const defaultsRelative = baseRelative + "/config/lb.properties"
				const defaults = "liquibase.searchPath=db\n"
				const header = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog" logicalFilePath="stable/selected.xml">`
				const tail = `<changeSet id="selected" author="sqlrs"><sqlFile path="assets/seed.sql" relativeToChangelogFile="true"/></changeSet></databaseChangeLog>`
				files := map[string]string{
					defaultsRelative:                     defaults,
					baseRelative + "/cwd-only.xml":       header + tail,
					baseRelative + "/db/master.xml":      header + tail,
					baseRelative + "/master.xml":         `<databaseChangeLog logicalFilePath="wrong-cwd.xml"/>`,
					baseRelative + "/assets/seed.sql":    "select 1101;\n",
					baseRelative + "/db/assets/seed.sql": "select 1102;\n",
					baseRelative + "/shared/keep.txt":    "owned search directory\n",
					"sentinel":                           "preserve unrelated source\n",
				}
				for name, contents := range files {
					writeTestFile(t, repo, name, contents)
				}
				searchRevisionGit(t, repo, "add", ".")
				searchRevisionGit(t, repo, "commit", "-m", "selected immutable source")
				commit := searchRevisionGit(t, repo, "rev-parse", "HEAD")
				// Poison every relevant live file, without changing the commit.
				live := make(map[string]string)
				for name := range files {
					live[name] = "live bytes must not be selected: " + name + "\n"
					writeTestFile(t, repo, name, live[name])
				}
				before := searchRevisionGit(t, repo, "status", "--porcelain")
				namespace := issue89StageTemp(t)
				t.Cleanup(func() {
					issue89AssertEmptyStageNamespace(t, namespace)
					for name, contents := range live {
						data, readErr := os.ReadFile(filepath.Join(repo, filepath.FromSlash(name)))
						if readErr != nil || string(data) != contents {
							t.Errorf("binding or cleanup modified live source: %s %v", name, readErr)
						}
					}
					if after := searchRevisionGit(t, repo, "status", "--porcelain"); before != after {
						t.Error("binding changed the caller's dirty worktree")
					}
				})
				base := filepath.Join(repo, filepath.FromSlash(baseRelative))
				main := "cwd-only.xml"
				mainRelative, assetRelative := baseRelative+"/cwd-only.xml", baseRelative+"/assets/seed.sql"
				if tc.name == "empty_override" {
					main, mainRelative, assetRelative = "master.xml", baseRelative+"/db/master.xml", baseRelative+"/db/assets/seed.sql"
				}
				// Declare defaults first so the independently expected closure
				// order follows the invocation, not an invented defaults-first
				// ordering requirement for every possible argument position.
				args := []string{"update"}
				if tc.equals {
					args = append(args, "--defaults-file=config/lb.properties")
				} else {
					args = append(args, "--defaults-file", "config/lb.properties")
				}
				args = append(args, "--changelog-file", main, tc.flag, tc.search)
				cfg := config.LoadedConfig{Paths: paths.Dirs{ConfigDir: filepath.Join(template, "isolated-config")}}
				runtime, err := buildStageRuntime(io.Discard, cli.PrepareOptions{}, cfg, stageRunRequest{mode: stageModePlan, class: "raw", kind: "lb", workspaceRoot: repo, cwd: base, invocationCwd: base, parsed: prepareArgs{Image: "image", PsqlArgs: args, Ref: commit, RefMode: mode}})
				if err != nil {
					issue89AssertEmptyStageNamespace(t, namespace)
					if tc.none && strings.Contains(strings.ToLower(err.Error()), "not found") && !strings.Contains(strings.ToLower(err.Error()), "searchpath is empty") {
						return
					}
					t.Fatal("valid search shape refused before revision binding", err)
				}
				closed := false
				if runtime.cleanup != nil {
					t.Cleanup(func() {
						if !closed {
							if err := runtime.cleanup(); err != nil {
								t.Error(err)
							}
						}
					})
				}
				traceErr := ensurePrepareTrace(&runtime)
				if tc.none {
					if traceErr == nil || !strings.Contains(strings.ToLower(traceErr.Error()), "not found") || strings.Contains(strings.ToLower(traceErr.Error()), "searchpath is empty") {
						t.Errorf("zero roots were accepted or treated as malformed syntax: %v", traceErr)
					}
				} else {
					if traceErr != nil {
						t.Fatal(traceErr)
					}
					if runtime.actualRef == nil || runtime.actualRef.ResolvedCommit != commit {
						t.Fatal("selected revision identity was not retained")
					}
					resource, found := searchConsumerOperand(runtime.opts.LiquibaseArgs, "--changelog-file")
					if !found || resource != main {
						t.Errorf("revision projection changed resource name: %q", runtime.opts.LiquibaseArgs)
					}
					entries, readErr := os.ReadDir(namespace)
					if readErr != nil || len(entries) != 1 || !entries[0].IsDir() {
						t.Fatalf("expected exactly one owned projection: %v %v", entries, readErr)
					}
					projection := filepath.Join(namespace, entries[0].Name())
					if filepath.Clean(runtime.opts.WorkDir) != filepath.Join(projection, filepath.FromSlash(baseRelative)) {
						t.Errorf("logical cwd changed: %q", runtime.opts.WorkDir)
					}
					for _, name := range []string{defaultsRelative, mainRelative, assetRelative} {
						data, readErr := os.ReadFile(filepath.Join(projection, filepath.FromSlash(name)))
						if readErr != nil || string(data) != files[name] {
							t.Errorf("projected file differs from selected commit: %s %v", name, readErr)
						}
					}
					var want []cli.CacheExplainInput
					for _, name := range []string{defaultsRelative, mainRelative, assetRelative} {
						content := []byte(files[name])
						sum := sha256.Sum256(content)
						hash := hex.EncodeToString(sum[:])
						if mode == "blob" {
							// Independent Git object identity, not a product hash helper.
							object := sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(content))), content...))
							hash = hex.EncodeToString(object[:])
						}
						want = append(want, cli.CacheExplainInput{Path: name, Hash: hash})
					}
					if !reflect.DeepEqual(runtime.trace.Inputs, want) {
						t.Errorf("trace contains live or wrong source bytes: %+v, want %+v", runtime.trace.Inputs, want)
					}
				}
				if err := runStageCleanup(runtime.cleanup); err != nil {
					t.Fatal(err)
				}
				closed = true
				issue89AssertEmptyStageNamespace(t, namespace)
			})
		}
	}
}
