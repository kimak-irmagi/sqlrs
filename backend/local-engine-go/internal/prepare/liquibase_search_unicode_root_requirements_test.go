package prepare

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLiquibaseSearchPathPreservesNonASCIIOnlyRoot covers SP01's Java ASCII
// trim boundary: a non-ASCII space is a real filename, not the logical cwd.
func TestLiquibaseSearchPathPreservesNonASCIIOnlyRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "\u00a0")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	writeTempFile(t, filepath.Join(root, "master.xml"), "<databaseChangeLog/>")
	for _, spelling := range []string{"--search-path", "--searchPath", "--search-path=", "--searchPath="} {
		t.Run(spelling, func(t *testing.T) {
			args := []string{"update", "--changelog-file", "master.xml"}
			if strings.HasSuffix(spelling, "=") {
				args = append(args, spelling+"\u00a0")
			} else {
				args = append(args, spelling, "\u00a0")
			}
			out, err := prepareLiquibaseArgs(args, base, false, true)
			if err != nil {
				t.Fatal(err)
			}
			value, present := lbSearchContractOperand(t, out.normalizedArgs)
			if !present || lbSearchContractSource(t, value, out.mounts) != root {
				t.Fatal("non-ASCII root lost or replaced by cwd")
			}
		})
	}
}
