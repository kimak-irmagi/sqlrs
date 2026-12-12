package liquibase

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
)

// collectSearchContract exercises the production normalize/collect sequence.
// Literal resource coordinates and expected file bytes come from each fixture,
// not from a product path projection; see SP05-SP07 in the approved test plan.
func collectSearchContract(t *testing.T, resolver inputset.Resolver, args []string) (inputset.InputSet, error) {
	t.Helper()
	normalized, err := NormalizeArgs(args, resolver, true)
	if err != nil {
		return inputset.InputSet{}, err
	}
	return CollectInvocationInputs(normalized, resolver, inputset.OSFileSystem{})
}

func assertSearchContractFiles(t *testing.T, set inputset.InputSet, root string, order []string, contents map[string]string) {
	t.Helper()
	actual := make([]string, 0, len(set.Entries))
	for _, entry := range set.Entries {
		actual = append(actual, entry.Path)
		content, found := contents[entry.Path]
		if !found {
			t.Fatalf("unexpected dependency: %+v", entry)
		}
		sum := sha256.Sum256([]byte(content))
		if entry.Hash != hex.EncodeToString(sum[:]) || entry.AbsPath != filepath.Join(root, filepath.FromSlash(entry.Path)) {
			t.Fatalf("dependency has wrong bytes/coordinate: %+v", entry)
		}
	}
	if !reflect.DeepEqual(actual, order) {
		t.Fatalf("ordered closure=%q, want=%q", actual, order)
	}
}

func TestLiquibaseSearchPathResourceEligibility(t *testing.T) {
	for _, tc := range []struct {
		name, roots, file, selected string
		absolute, wantError         bool
	}{
		{"relative_under_db", "db", "master.xml", "db", false, false},
		{"absolute_inside_db", "db", "db/master.xml", "db", true, false},
		{"absolute_inside_inherited_cwd", "", "master.xml", "", true, false},
		{"absolute_outside_selected_db", "db", "master.xml", "", true, true},
		{"lexical_prefix_sibling", "db", "db-other/master.xml", "", true, true},
		{"zero_roots_captured_file", ",", "master.xml", "", true, true},
		{"relative_cwd_fallback_forbidden", "db", "cwd-only.xml", "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolver, defaultsName, contents := searchSelectionFixture(t, []byte("# owned defaults\n"), false)
			for _, extra := range []string{"db-other/master.xml", "cwd-only.xml"} {
				name := "invocation/" + extra
				contents[name] = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"/>`
				writeFile(t, filepath.Join(resolver.Root, filepath.FromSlash(name)), contents[name])
			}
			file := tc.file
			if tc.absolute {
				file = filepath.Join(resolver.BaseDir, filepath.FromSlash(file))
			}
			args := []string{"update", "--changelog-file", file}
			if tc.roots != "" {
				args = append(args, "--search-path", tc.roots)
			}
			set, err := collectSearchContract(t, resolver, args)
			if tc.wantError {
				if err == nil || len(set.Entries) != 0 {
					t.Fatalf("ineligible resource accepted/partially captured: %+v %v", set, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			main := filepath.ToSlash(filepath.Join("invocation", tc.selected, "master.xml"))
			assertSearchContractFiles(t, set, resolver.Root, []string{defaultsName, main}, contents)
		})
	}
}

func TestLiquibaseSearchPathDuplicateResourcePolicy(t *testing.T) {
	for _, tc := range []struct {
		name, roots, mode, selected string
		absolute, wantError         bool
	}{
		{"default_distinct_files", "db,shared", "", "", false, true},
		{"error_distinct_files", "db,shared", "ERROR", "", false, true},
		{"warn_db_first", "db,shared", "WARN", "db", false, false},
		{"warn_shared_first", "shared,db", "WARN", "shared", false, false},
		{"repeated_same_root", "db,db", "", "db", false, false},
		{"absolute_cannot_substitute_other_file", "db,shared", "WARN", "shared", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			properties := "# fixture\n"
			if tc.mode != "" {
				properties += "liquibase.duplicateFileMode=" + tc.mode + "\n"
			}
			resolver, defaultsName, contents := searchSelectionFixture(t, []byte(properties), false)
			file := "master.xml"
			if tc.absolute {
				file = filepath.Join(resolver.BaseDir, tc.selected, file)
			}
			set, err := collectSearchContract(t, resolver, []string{"update", "--search-path", tc.roots, "--changelog-file", file})
			if tc.wantError {
				if err == nil || len(set.Entries) != 0 {
					t.Fatalf("ambiguous/substituted resource accepted: %+v %v", set, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			main := filepath.ToSlash(filepath.Join("invocation", tc.selected, "master.xml"))
			assertSearchContractFiles(t, set, resolver.Root, []string{defaultsName, main}, contents)
		})
	}
}

func TestLiquibaseSearchPathNestedResourceBases(t *testing.T) {
	for _, tc := range []struct {
		name, body, roots string
		wantError         bool
		order             []string
	}{
		{"relative_true", `<include file="child.xml" relativeToChangelogFile="true"/>`, "db", false, []string{"invocation/db/child.xml"}},
		{"relative_false", `<include file="child.xml" relativeToChangelogFile="false"/>`, "db,shared", false, []string{"invocation/shared/child.xml"}},
		{"false_no_cwd_fallback", `<include file="outside.xml" relativeToChangelogFile="false"/>`, "db", true, nil},
		{"include_all_order", `<includeAll path="includes" relativeToChangelogFile="true"/>`, "db", false, []string{"invocation/db/includes/a.xml", "invocation/db/includes/b.xml"}},
		{"sql_file_true", `<changeSet id="sql-file" author="sqlrs"><sqlFile path="queries/seed.sql" relativeToChangelogFile="true"/></changeSet>`, "db", false, []string{"invocation/db/queries/seed.sql"}},
		{"data_file_true", `<changeSet id="data-file" author="sqlrs"><loadData file="data/seed.csv" tableName="seed" relativeToChangelogFile="true"/></changeSet>`, "db", false, []string{"invocation/db/data/seed.csv"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			properties := "# graph fixture\n"
			if tc.name == "relative_false" {
				properties += "liquibase.duplicateFileMode=WARN\n"
			}
			resolver, defaultsName, contents := searchSelectionFixture(t, []byte(properties), false)
			main := "invocation/db/master.xml"
			contents[main] = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog" logicalFilePath="stable/master.xml">` + tc.body + `</databaseChangeLog>`
			if tc.name == "relative_true" {
				contents["invocation/db/child.xml"] = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"/>`
			}
			contents["invocation/shared/child.xml"] = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="shared-child" author="sqlrs"><sql>select 204;</sql></changeSet></databaseChangeLog>`
			contents["invocation/db/includes/a.xml"] = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"/>`
			contents["invocation/db/includes/b.xml"] = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"/>`
			contents["invocation/db/queries/seed.sql"] = "select 301;\n"
			contents["invocation/db/data/seed.csv"] = "id,value\n1,owned\n"
			// Both historical fallback bases contain poison. Neither is eligible
			// for a false-relative reference under the explicit db-only roots.
			contents["outside.xml"] = `<databaseChangeLog/>`
			contents["invocation/outside.xml"] = `<databaseChangeLog/>`
			for name, body := range contents {
				writeFile(t, filepath.Join(resolver.Root, filepath.FromSlash(name)), body)
			}
			set, err := collectSearchContract(t, resolver, []string{"update", "--changelog-file", filepath.Join(resolver.Root, filepath.FromSlash(main)), "--search-path", tc.roots})
			if tc.wantError {
				if err == nil || len(set.Entries) != 0 {
					t.Fatalf("nested resource escaped selected roots: %+v %v", set, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			order := append([]string{defaultsName, main}, tc.order...)
			assertSearchContractFiles(t, set, resolver.Root, order, contents)
		})
	}
}

// TestLiquibaseSearchPathStructuredResourceClosure checks SP07 through the
// invocation collector, not just the YAML/JSON parsers. Literal hashes preserve
// logicalFilePath declarations and SQL headers; runtime changeSet identity is
// qualified separately by the native-container tests in the approved plan.
func TestLiquibaseSearchPathStructuredResourceClosure(t *testing.T) {
	for _, format := range []struct {
		ext, body string
	}{
		{"yaml", "databaseChangeLog:\n  - logicalFilePath: stable/master.yaml\n  - include:\n      file: leaf.sql\n      relativeToChangelogFile: false\n  - changeSet:\n      id: assets\n      author: sqlrs\n      changes:\n        - sqlFile:\n            path: queries/seed.sql\n            relativeToChangelogFile: true\n        - loadData:\n            file: data/seed.csv\n            tableName: seed\n            relativeToChangelogFile: true\n"},
		{"json", `{"databaseChangeLog":[{"logicalFilePath":"stable/master.json"},{"include":{"file":"leaf.sql","relativeToChangelogFile":false}},{"changeSet":{"id":"assets","author":"sqlrs","changes":[{"sqlFile":{"path":"queries/seed.sql","relativeToChangelogFile":true}},{"loadData":{"file":"data/seed.csv","tableName":"seed","relativeToChangelogFile":true}}]}}]}`},
	} {
		for _, missing := range []bool{false, true} {
			name := format.ext + "/selected_root"
			if missing {
				name = format.ext + "/forbid_cwd_fallback"
			}
			t.Run(name, func(t *testing.T) {
				resolver, defaultsName, contents := searchSelectionFixture(t, []byte("# structured fixture\n"), false)
				main := "invocation/db/master." + format.ext
				contents[main] = format.body
				contents["invocation/db/queries/seed.sql"] = "select 401;\n"
				contents["invocation/db/data/seed.csv"] = "id,value\n1,structured\n"
				const leaf = "--liquibase formatted sql logicalFilePath:stable/leaf.sql\n--changeset sqlrs:selected-leaf\nselect 402;\n"
				if !missing {
					contents["invocation/shared/leaf.sql"] = leaf
				}
				// Poison exists at both historical fallback bases, never under
				// an eligible root. It must not replace the selected dependency.
				contents["leaf.sql"] = "--liquibase formatted sql\n--changeset sqlrs:poison\nselect 999;\n"
				contents["invocation/leaf.sql"] = contents["leaf.sql"]
				for path, content := range contents {
					writeFile(t, filepath.Join(resolver.Root, filepath.FromSlash(path)), content)
				}
				set, err := collectSearchContract(t, resolver, []string{"update", "--changelog-file", filepath.Join(resolver.Root, filepath.FromSlash(main)), "--search-path", "db,shared"})
				if missing {
					if err == nil || len(set.Entries) != 0 {
						t.Fatalf("ineligible formatted SQL was captured: %+v %v", set, err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				assertSearchContractFiles(t, set, resolver.Root, []string{defaultsName, main, "invocation/shared/leaf.sql", "invocation/db/queries/seed.sql", "invocation/db/data/seed.csv"}, contents)
			})
		}
	}
}
