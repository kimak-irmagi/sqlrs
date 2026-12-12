package liquibase

import (
	"encoding/json"
	"github.com/sqlrs/cli/internal/inputset"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ND01/ND02 pin the native lookup contract in
// docs/architecture/issue173-relative-default-alignment-2026-12-08.md.
// Root and adjacent fixtures deliberately contain different literal bytes.
func TestIssue173RelativeDefaultSelection(t *testing.T) {
	for _, kind := range []string{"include", "includeAll", "sqlFile", "loadData", "loadUpdateData"} {
		for _, format := range []string{"xml", "json", "yaml"} {
			for _, attr := range []string{"omitted", "false", "true"} {
				for _, presence := range []string{"both", "root_only", "adjacent_only"} {
					t.Run(kind+"/"+format+"/"+attr+"/"+presence, func(t *testing.T) {
						root := t.TempDir()
						if err := os.MkdirAll(filepath.Join(root, "db"), 0700); err != nil {
							t.Fatal(err)
						}
						name := "rows.csv"
						field := "file"
						switch kind {
						case "include":
							name = "child.sql"
						case "includeAll":
							name = "parts"
							field = "path"
						case "sqlFile":
							name = "rows.sql"
							field = "path"
						}
						attrs := map[string]any{field: name}
						if attr != "omitted" {
							attrs["relativeToChangelogFile"] = attr == "true"
						}
						var main []byte
						switch format {
						case "xml":
							a := ""
							if attr != "omitted" {
								a = ` relativeToChangelogFile="` + attr + `"`
							}
							edge := "<" + kind + " " + field + `="` + name + `"` + a + "/>"
							if kind != "include" && kind != "includeAll" {
								edge = `<changeSet id="1" author="sqlrs">` + edge + `</changeSet>`
							}
							main = []byte("<databaseChangeLog>" + edge + "</databaseChangeLog>")
						case "json":
							node := map[string]any{kind: attrs}
							if kind != "include" && kind != "includeAll" {
								node = map[string]any{"changeSet": map[string]any{"id": "1", "author": "sqlrs", "changes": []any{node}}}
							}
							var err error
							main, err = json.Marshal(map[string]any{"databaseChangeLog": []any{node}})
							if err != nil {
								t.Fatal(err)
							}
						case "yaml":
							prefix := "databaseChangeLog:\n  - "
							indent := "      "
							if kind != "include" && kind != "includeAll" {
								prefix += "changeSet:\n      id: 1\n      author: sqlrs\n      changes:\n        - "
								indent = "            "
							}
							text := prefix + kind + ":\n" + indent + field + ": " + name + "\n"
							if attr != "omitted" {
								text += indent + "relativeToChangelogFile: " + attr + "\n"
							}
							main = []byte(text)
						}
						mainPath := filepath.Join(root, "db", "master."+format)
						if err := os.WriteFile(mainPath, main, 0600); err != nil {
							t.Fatal(err)
						}
						expected := map[string]string{"db/master." + format: string(main)}
						selectedBase := ""
						if attr == "true" {
							selectedBase = "db/"
						}
						wantError := (presence == "root_only" && attr == "true") || (presence == "adjacent_only" && attr != "true")
						for _, base := range []string{"", "db/"} {
							if presence == "root_only" && base != "" || presence == "adjacent_only" && base == "" {
								continue
							}
							names := []string{name}
							if kind == "includeAll" {
								names = []string{"parts/a.sql", "parts/z.sql"}
							}
							for _, leaf := range names {
								marker := "1701"
								if base != "" {
									marker = "1702"
								}
								content := "value\n" + marker + "\n"
								if strings.HasSuffix(leaf, ".sql") {
									content = "--liquibase formatted sql\n--changeset sqlrs:" + marker + "\nselect " + marker + ";\n"
								}
								path := filepath.Join(root, filepath.FromSlash(base+leaf))
								if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
									t.Fatal(err)
								}
								if err := os.WriteFile(path, []byte(content), 0600); err != nil {
									t.Fatal(err)
								}
								if base == selectedBase {
									expected[base+leaf] = content
								}
							}
						}
						got, err := issue173RelativeCollect(t, root, "db/master."+format)
						if wantError {
							if err == nil {
								t.Fatalf("missing selected root accepted: %+v", got)
							}
							return
						}
						if err != nil {
							t.Fatal(err)
						}
						if !reflect.DeepEqual(got, expected) {
							t.Fatalf("selected bytes = %#v, want %#v", got, expected)
						}
					})
				}
			}
		}
	}
}

func issue173RelativeCollect(t *testing.T, root, main string) (map[string]string, error) {
	t.Helper()
	set, err := Collect([]string{"--search-path=.", "--changelog-file=" + main}, inputset.NewDiffResolver(root), inputset.OSFileSystem{})
	if err != nil {
		return nil, err
	}
	got := map[string]string{}
	for _, entry := range set.Entries {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(entry.Path)))
		if err != nil {
			return nil, err
		}
		got[entry.Path] = string(data)
	}
	return got, nil
}
