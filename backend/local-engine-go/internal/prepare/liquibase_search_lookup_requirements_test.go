package prepare

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLiquibaseSearchPathMainLookup covers SP05/SP12's root boundary at the
// real argument-preparation entry, before any Docker or SQL invocation.
func TestLiquibaseSearchPathMainLookup(t *testing.T) {
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "db"), 0700); err != nil {
		t.Fatal(err)
	}
	writeTempFile(t, filepath.Join(base, "db", "master.xml"), "<databaseChangeLog/>")
	writeTempFile(t, filepath.Join(base, "outside.xml"), "<databaseChangeLog/>")
	for _, tc := range []struct {
		name, resource, roots string
		valid                 bool
	}{
		{"relative_selected", "master.xml", "db", true},
		{"absolute_selected", filepath.Join(base, "db", "master.xml"), "db", true},
		{"absolute_outside", filepath.Join(base, "outside.xml"), "db", false},
		{"no_roots", filepath.Join(base, "db", "master.xml"), ",", false},
		{"relative_outside", "../outside.xml", "db", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := prepareLiquibaseArgs([]string{"update", "--changelog-file", tc.resource, "--search-path", tc.roots}, base, false, true)
			if (err == nil) != tc.valid {
				t.Fatalf("accepted=%t want=%t err=%v", err == nil, tc.valid, err)
			}
			if !tc.valid {
				return
			}
			main := ""
			for i, arg := range out.normalizedArgs {
				if arg == "--changelog-file" && i+1 < len(out.normalizedArgs) {
					main = out.normalizedArgs[i+1]
				}
			}
			if main != "master.xml" {
				t.Fatalf("resource name changed to %q", main)
			}
			value, _ := lbSearchContractOperand(t, out.normalizedArgs)
			for _, root := range splitCommaList(value) {
				if root == "/sqlrs/mnt" {
					t.Fatal("private common root expanded the selection")
				}
			}
		})
	}
}
