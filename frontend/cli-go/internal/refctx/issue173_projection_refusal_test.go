package refctx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// F14: projection failures must retain original sources and remove only the
// temporary checkout they created. All Git operations target a test-owned repo.
func TestIssue173WorktreeProjectionRefusals(t *testing.T) {
	for _, mode := range []string{"temp-unavailable", "metadata-blocked", "cwd-is-file-at-ref"} {
		t.Run(mode, func(t *testing.T) {
			repo, head := initRefctxTestRepo(t)
			stage := t.TempDir()
			cwd := filepath.Join(repo, "workspace", "app")
			want := "mkdir worktree"
			if mode == "cwd-is-file-at-ref" {
				cwd = filepath.Join(repo, "workspace", "file-at-ref")
				if err := os.WriteFile(cwd, []byte("selected revision contains a file\n"), 0600); err != nil {
					t.Fatal(err)
				}
				for _, args := range [][]string{{"add", "workspace/file-at-ref"}, {"commit", "-m", "file at selected revision"}} {
					if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
						t.Fatal(string(out), err)
					}
				}
				var err error
				head, err = gitCommit(repo, "HEAD")
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Remove(cwd); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(cwd, 0700); err != nil {
					t.Fatal(err)
				}
				want = "projected cwd missing at ref"
			}
			if mode == "metadata-blocked" {
				if err := os.WriteFile(filepath.Join(repo, ".git", "worktrees"), []byte("foreign metadata sentinel"), 0600); err != nil {
					t.Fatal(err)
				}
				want = "add detached worktree"
			}
			temp := stage
			if mode == "temp-unavailable" {
				temp = filepath.Join(stage, "not-a-directory")
				if err := os.WriteFile(temp, []byte("foreign temporary sentinel"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
				t.Setenv(key, temp)
			}
			view, err := Resolve(filepath.Join(repo, "workspace"), cwd, head, "worktree", false)
			if err == nil || !strings.Contains(err.Error(), want) || view.FileSystem != nil || view.RepoRoot != "" {
				t.Fatal("projection refusal returned usable authority or lost error", view, err)
			}
			entries, err := os.ReadDir(stage)
			wantCount := 0
			if mode == "temp-unavailable" {
				wantCount = 1
			}
			if err != nil || len(entries) != wantCount {
				t.Fatal("owned temporary checkout leaked or foreign entry removed", entries, err)
			}
			if mode == "temp-unavailable" {
				data, err := os.ReadFile(temp)
				if err != nil || string(data) != "foreign temporary sentinel" {
					t.Fatal("refusal changed foreign temporary sentinel", err)
				}
			}
			data, err := os.ReadFile(filepath.Join(repo, "workspace", "app", "query.sql"))
			if err != nil || string(data) != "select 1;\n" {
				t.Fatal("projection refusal changed original source", err)
			}
			if mode == "metadata-blocked" {
				data, err := os.ReadFile(filepath.Join(repo, ".git", "worktrees"))
				if err != nil || string(data) != "foreign metadata sentinel" {
					t.Fatal("cleanup removed foreign Git metadata", err)
				}
			}
		})
	}
}

func TestIssue173MissingGitCannotResolveCommit(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	commit, err := gitCommit(t.TempDir(), "HEAD")
	if err == nil || commit != "" || !strings.Contains(err.Error(), "resolve commit for HEAD") {
		t.Fatal("missing Git produced a resolved revision", commit, err)
	}
}
