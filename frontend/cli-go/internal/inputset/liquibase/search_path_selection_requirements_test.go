package liquibase

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
)

// searchSelectionFixture gives every candidate a different ID/content. SP02
// and SP03 therefore observe selected bytes, not merely a successful lookup.
// See docs/architecture/liquibase-search-path-tests.md, sections 2 and 6.
func searchSelectionFixture(t *testing.T, defaults []byte, explicit bool) (inputset.Resolver, string, map[string]string) {
	t.Helper()
	root := t.TempDir()
	cwd := filepath.Join(root, "invocation")
	contents := make(map[string]string)
	for i, directory := range []string{"", "db", "shared", "caf\u00e9", "caf\u00c3\u00a9"} {
		name := filepath.ToSlash(filepath.Join("invocation", directory, "master.xml"))
		contents[name] = fmt.Sprintf(`<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="candidate-%d" author="sqlrs"><sql>select %d;</sql></changeSet></databaseChangeLog>`, i, 101+i)
	}
	defaultsName := "invocation/liquibase.properties"
	if explicit {
		defaultsName = "invocation/config/lb.properties"
	}
	contents[defaultsName] = string(defaults)
	for name, content := range contents {
		writeFile(t, filepath.Join(root, filepath.FromSlash(name)), content)
	}
	return inputset.NewWorkspaceResolver(root, cwd, nil), defaultsName, contents
}

// assertSearchSelection runs the actual normalize/bind/collect sequence. Its
// expected directory is a literal oracle cell, never inferred from product args.
func assertSearchSelection(t *testing.T, defaults []byte, explicit bool, search *string, selected string) {
	t.Helper()
	resolver, defaultsName, contents := searchSelectionFixture(t, defaults, explicit)
	args := []string{"update", "--changelog-file", "master.xml"}
	if explicit {
		args = append(args, "--defaults-file", "config/lb.properties")
	}
	if search != nil {
		args = append(args, "--search-path", *search)
	}
	normalized, err := NormalizeArgs(args, resolver, true)
	if err != nil {
		t.Fatalf("syntactically valid invocation refused before selection: %v", err)
	}
	set, err := CollectInvocationInputs(normalized, resolver, inputset.OSFileSystem{})
	if selected == "none" {
		if err == nil || len(set.Entries) != 0 {
			t.Fatalf("explicit zero roots must fail lookup without partial input set: %+v %v", set, err)
		}
		var userErr *inputset.UserError
		if errors.As(err, &userErr) && (userErr.Code == "empty_search_path" || userErr.Code == "empty_search_path_item") {
			t.Fatalf("valid zero-root selection misreported as invalid syntax: %v", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	mainName := filepath.ToSlash(filepath.Join("invocation", selected, "master.xml"))
	want := map[string]string{defaultsName: contents[defaultsName], mainName: contents[mainName]}
	if len(set.Entries) != len(want) {
		t.Fatalf("wrong closure: %+v, expected paths %+v", set.Entries, want)
	}
	for _, entry := range set.Entries {
		content, exists := want[entry.Path]
		if !exists {
			t.Fatalf("wrong candidate captured: %+v; wanted main %q", entry, mainName)
		}
		sum := sha256.Sum256([]byte(content))
		if entry.Hash != hex.EncodeToString(sum[:]) || entry.AbsPath != filepath.Join(resolver.Root, filepath.FromSlash(entry.Path)) {
			t.Fatalf("captured bytes/coordinate differ from literal oracle: %+v", entry)
		}
		delete(want, entry.Path)
	}
	if len(want) != 0 {
		t.Fatalf("required captured input missing: %+v", want)
	}
}

func TestLiquibaseSearchPathSelectionPrecedence(t *testing.T) {
	cli := []struct {
		name    string
		present bool
		value   string
	}{{"absent", false, ""}, {"empty", true, ""}, {"db", true, "db"}, {"spaces", true, " "}, {"none", true, ","}}
	properties := []struct {
		name string
		text string
	}{{"absent", "# no search setting\n"}, {"empty", "liquibase.searchPath=\n"}, {"shared", "liquibase.searchPath=shared\n"}, {"none", "liquibase.searchPath=,\n"}}
	// Literal 5x4 oracle: empty string means cwd, not an unresolved selection.
	selected := [5][4]string{{"", "", "shared", "none"}, {"", "", "shared", "none"}, {"db", "db", "db", "db"}, {"", "", "", ""}, {"none", "none", "none", "none"}}
	for _, explicit := range []bool{false, true} {
		for i, c := range cli {
			for j, p := range properties {
				t.Run(fmt.Sprintf("explicit_%t/%s/%s", explicit, c.name, p.name), func(t *testing.T) {
					var search *string
					if c.present {
						value := c.value
						search = &value
					}
					assertSearchSelection(t, []byte(p.text), explicit, search, selected[i][j])
				})
			}
		}
	}
}

func TestLiquibaseSearchPathPropertyAliases(t *testing.T) {
	for _, tc := range []struct {
		name, properties, selected string
	}{
		{"prefixed_first", "liquibase.searchPath=db\nsearchPath=shared\n", "db"},
		{"prefixed_last", "searchPath=shared\nliquibase.searchPath=db\n", "db"},
		{"empty_prefixed_first", "liquibase.searchPath=\nsearchPath=db\n", "db"},
		{"empty_prefixed_last", "searchPath=db\nliquibase.searchPath=\n", "db"},
		{"spaces_prefixed", "searchPath=db\nliquibase.searchPath=\\ \n", "db"},
		{"unprefixed_only", "searchPath=db\n", "db"},
		{"both_empty", "searchPath=\nliquibase.searchPath=\n", ""},
		{"same_key_last_empty", "liquibase.searchPath=db\nliquibase.searchPath=\nsearchPath=shared\n", "shared"},
		{"same_key_last_nonempty", "liquibase.searchPath=\nliquibase.searchPath=db\n", "db"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertSearchSelection(t, []byte(tc.properties), true, nil, tc.selected)
		})
	}
}

func TestLiquibaseSearchPathPropertiesSourceDecoding(t *testing.T) {
	for _, tc := range []struct {
		name, properties, selected string
	}{
		{"trim_whole_value_before_split", "liquibase.searchPath=db, \n", "db"},
		{"escaped_space_is_inherited", "liquibase.searchPath=\\ \n", ""},
		{"unicode_escape", "liquibase.searchPath=\\u0064b\n", "db"},
		{"continuation", "liquibase.searchPath=d\\\nb\n", "db"},
		{"separator_whitespace", "liquibase.searchPath : \tdb\n", "db"},
		{"comment", " \t# comment\nliquibase.searchPath=db\n", "db"},
		{"native_byte_mapping", "liquibase.searchPath=caf\u00e9\n", "caf\u00c3\u00a9"},
		{"escaped_non_ascii", "liquibase.searchPath=caf\\u00e9\n", "caf\u00e9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertSearchSelection(t, []byte(tc.properties), true, nil, tc.selected)
		})
	}
}

func TestLiquibaseSearchPathPropertiesRejectInvalidInputs(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"invalid_utf8_comment", []byte("# \xff\nliquibase.searchPath=db\n")},
		{"unknown_escape", []byte("liquibase.searchPath=\\q\n")},
		{"invalid_unicode", []byte("liquibase.searchPath=\\u00G0\n")},
		{"unfinished_continuation", []byte("liquibase.searchPath=db\\")},
		{"protected_url", []byte("liquibase.searchPath=db\nliquibase.command.url=jdbc:postgresql://example.invalid/no\n")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolver, _, _ := searchSelectionFixture(t, tc.data, true)
			set, err := CollectInvocationInputs([]string{"update", "--changelog-file", "master.xml", "--defaults-file", "config/lb.properties"}, resolver, inputset.OSFileSystem{})
			if err == nil || len(set.Entries) != 0 {
				t.Fatalf("invalid settings must refuse without a partial closure: %+v %v", set, err)
			}
		})
	}
}
