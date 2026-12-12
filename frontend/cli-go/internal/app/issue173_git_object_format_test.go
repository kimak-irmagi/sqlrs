package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
	inputliquibase "github.com/sqlrs/cli/internal/inputset/liquibase"
)

// F12/SP09: verify the exact selected Git blob bytes using its repository's
// object format. Both formats retain changed-input refusal and owned cleanup;
// see issue173-completion-program-2026-12-07.md, F12.
func TestIssue173GitBlobStageObjectFormats(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		for _, changed := range []bool{false, true} {
			name := "selected"
			if changed {
				name = "changed"
			}
			t.Run(format+"/"+name, func(t *testing.T) {
				repo, template := t.TempDir(), t.TempDir()
				namespace := issue89StageTemp(t)
				searchRevisionGit(t, repo, "init", "--template", template, "--object-format="+format)
				for _, setting := range [][2]string{{"user.name", "sqlrs-test"}, {"user.email", "sqlrs-test@example.invalid"}, {"core.autocrlf", "false"}, {"core.hooksPath", template}, {"commit.gpgsign", "false"}} {
					searchRevisionGit(t, repo, "config", setting[0], setting[1])
				}
				const selected = `<databaseChangeLog><changeSet id="selected" author="sqlrs"><sql>select 173;</sql></changeSet></databaseChangeLog>`
				file := filepath.Join(repo, "master.xml")
				if err := os.WriteFile(file, []byte(selected), 0600); err != nil {
					t.Fatal(err)
				}
				searchRevisionGit(t, repo, "add", "master.xml")
				searchRevisionGit(t, repo, "commit", "-m", "selected blob")
				commit := searchRevisionGit(t, repo, "rev-parse", "HEAD")
				original := inputset.NewGitRevFileSystem(repo, commit)
				binding, err := inputliquibase.BindInvocationInputs([]string{"--changelog-file", "master.xml", "--search-path", "."}, inputset.NewWorkspaceResolver(repo, repo, nil), original)
				if err != nil || len(binding.Inputs.Entries) != 1 {
					t.Fatal("selected Git binding unavailable", err)
				}
				oid := searchRevisionGit(t, repo, "rev-parse", commit+":master.xml")
				width := 40
				if format == "sha256" {
					width = 64
				}
				if len(oid) != width || binding.Inputs.Entries[0].Hash != oid {
					t.Fatal("collector lost the real Git object identity")
				}
				const live = "conflicting live bytes remain"
				if err := os.WriteFile(file, []byte(live), 0600); err != nil {
					t.Fatal(err)
				}
				var source inputset.FileSystem = original
				if changed {
					source = &issue173ChangedGitBlob{GitRevFileSystem: original}
				}
				stage, err := materializeLiquibaseRefInputs(repo, repo, binding, source)
				if changed {
					var problem *inputset.UserError
					if stage != "" || !errors.As(err, &problem) || problem.Code != "input_changed" {
						t.Fatalf("changed Git blob was not refused: stage=%q error=%v", stage, err)
					}
				} else {
					if err != nil || stage == "" {
						t.Fatal("unchanged selected Git blob was refused", err)
					}
					relative, pathErr := filepath.Rel(namespace, stage)
					if pathErr != nil || relative == "." || filepath.Dir(relative) != "." {
						t.Fatal("stage escaped owned namespace", pathErr)
					}
					t.Cleanup(func() { _ = os.RemoveAll(stage) })
					data, readErr := os.ReadFile(filepath.Join(stage, "master.xml"))
					if readErr != nil || string(data) != selected {
						t.Fatal("stage borrowed live bytes", readErr)
					}
					if err := os.RemoveAll(stage); err != nil {
						t.Fatal(err)
					}
				}
				issue89AssertEmptyStageNamespace(t, namespace)
				data, readErr := os.ReadFile(file)
				if readErr != nil || string(data) != live {
					t.Fatal("stage changed original live source", readErr)
				}
				if got := searchRevisionGit(t, repo, "rev-parse", commit+":master.xml"); got != oid {
					t.Fatal("stage changed the original Git object")
				}
			})
		}
	}
}

// issue173ChangedGitBlob retains the real object's OID while representing a
// source-read mismatch at staging; it never changes the repository or globals.
type issue173ChangedGitBlob struct{ *inputset.GitRevFileSystem }

func (s *issue173ChangedGitBlob) ReadFile(name string) ([]byte, error) {
	data, err := s.GitRevFileSystem.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
