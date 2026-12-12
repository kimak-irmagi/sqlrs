package liquibase

import (
	"path/filepath"
	"testing"
)

// TestLiquibaseSearchPathOverlappingRoots checks SP06's ordered eligible-root
// choice for an absolute coordinate. With outer first, its resource name is
// db/master.xml; with inner first, master.xml is ambiguous across two files.
// Merely opening the absolute file bypasses that required ambiguity check.
func TestLiquibaseSearchPathOverlappingRoots(t *testing.T) {
	for _, tc := range []struct {
		name, roots, duplicateMode string
		wantError                  bool
	}{
		{"outer_first_default", ".,db", "", false},
		{"inner_first_default_ambiguous", "db,.", "", true},
		{"inner_first_warn_exact_file", "db,.", "WARN", false},
		{"outer_first_warn", ".,db", "WARN", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			properties := "# overlap fixture\n"
			if tc.duplicateMode != "" {
				properties += "liquibase.duplicateFileMode=" + tc.duplicateMode + "\n"
			}
			resolver, defaults, contents := searchSelectionFixture(t, []byte(properties), false)
			set, err := collectSearchContract(t, resolver, []string{"update", "--defaults-file", filepath.Join(resolver.BaseDir, "liquibase.properties"), "--changelog-file", filepath.Join(resolver.BaseDir, "db", "master.xml"), "--search-path", tc.roots})
			if tc.wantError {
				if err == nil || len(set.Entries) != 0 {
					t.Fatalf("absolute coordinate bypassed overlapping-root ambiguity: %+v %v", set, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			assertSearchContractFiles(t, set, resolver.Root, []string{defaults, "invocation/db/master.xml"}, contents)
		})
	}
}
