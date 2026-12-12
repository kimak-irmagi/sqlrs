package prepare

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLiquibaseSearchPathDefaultsSelection covers SP02/SP03 at the production
// preparation boundary, not merely through the standalone properties reader.
func TestLiquibaseSearchPathDefaultsSelection(t *testing.T) {
	for _, tc := range []struct {
		name, properties, cli, root string
		present, rejected           bool
	}{
		{"prefixed_empty", "liquibase.searchPath=\nsearchPath=db\n", "", "db", false, false},
		{"empty_cli_inherits_defaults", "searchPath=db\n", "", "db", true, false},
		{"cli_wins", "searchPath=db\n", ".", ".", true, false},
		{"source_trim", "searchPath=db, \n", "", "db", false, false},
		{"literal_bytes", "searchPath=café\n", "", "cafÃ©", false, false},
		{"escaped_unicode", `searchPath=caf\u00e9`, "", "café", false, false},
		{"none", "searchPath=,\n", "", "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			for _, dir := range []string{".", "db", "café", "cafÃ©"} {
				root := filepath.Join(base, dir)
				if err := os.MkdirAll(root, 0700); err != nil {
					t.Fatal(err)
				}
				writeTempFile(t, filepath.Join(root, "master.xml"), "<databaseChangeLog/>")
			}
			defaults := filepath.Join(base, "fixture.properties")
			writeTempFile(t, defaults, tc.properties)
			args := []string{"update", "--defaults-file", defaults, "--changelog-file", "master.xml"}
			if tc.present {
				args = append(args, "--search-path", tc.cli)
			}
			out, err := prepareLiquibaseArgs(args, base, false, true)
			if tc.rejected {
				if err == nil {
					t.Fatal("explicit no-roots defaults acquired cwd")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			value, present := lbSearchContractOperand(t, out.normalizedArgs)
			if !present {
				t.Fatal("selected defaults did not reach projected arguments")
			}
			if got := lbSearchContractSource(t, value, out.mounts); got != filepath.Join(base, tc.root) {
				t.Fatalf("selected %q instead of %q", got, filepath.Join(base, tc.root))
			}
		})
	}
}
