package app

import (
	"os"
	"path/filepath"
	"testing"
)

// issue173CanonicalTempDir gives fixtures one physical path spelling, including
// macOS /var aliases and Windows short names. Explicit symlink test inputs remain
// separate; SP08/SP09/SP21 assertions still compare literal fixture coordinates.
func issue173CanonicalTempDir(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// issue89StageTemp isolates the owned staging namespace for SP09/SP21 tests.
// A physical root keeps Git worktree cwd and expected fixture paths identical.
func issue89StageTemp(t *testing.T) string {
	t.Helper()
	root := issue173CanonicalTempDir(t)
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
