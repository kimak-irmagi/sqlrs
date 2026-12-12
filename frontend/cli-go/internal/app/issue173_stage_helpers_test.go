package app

import (
	"os"
	"testing"
)

// Unchanged existing staging helpers required by approved SP09/SP21 tests.
// Extracted from issue89_ref_requirements_test.go; no assertions changed.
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
