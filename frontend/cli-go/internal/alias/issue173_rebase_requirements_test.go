package alias

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// F11: aliases preserve literal resource names and selected bytes when rebased.
// Explicit split/equals and implicit file settings must produce the same
// eligible host roots. See issue173-completion-program-2026-12-07.md.
func TestIssue173AliasRebasesCapturedDefaultsAndResources(t *testing.T) {
	for _, variant := range []string{"equals", "split", "implicit"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range []string{"db", "recipes"} {
				if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
					t.Fatal(err)
				}
			}
			const sql = "--liquibase formatted sql\n--changeset sqlrs:173\nselect 173;\n"
			if err := os.WriteFile(filepath.Join(root, "db/master.sql"), []byte(sql), 0600); err != nil {
				t.Fatal(err)
			}
			const props = "liquibase.searchPath=db\n"
			if err := os.WriteFile(filepath.Join(root, "liquibase.properties"), []byte(props), 0600); err != nil {
				t.Fatal(err)
			}
			args := []string{"update", "--changelog-file=master.sql", "--searchPath=db", "--defaults-file=liquibase.properties"}
			want := []string{"update", "--changelog-file=master.sql", "--searchPath=../db", "--defaults-file=../liquibase.properties"}
			if variant == "split" {
				args = []string{"update", "--changelog-file", "master.sql", "--search-path", "db", "--defaults-file", "liquibase.properties"}
				want = []string{"update", "--changelog-file", "master.sql", "--search-path", "../db", "--defaults-file", "../liquibase.properties"}
			}
			if variant == "implicit" {
				args = []string{"update", "--changelog-file=master.sql"}
				want = []string{"--searchPath=../db", "--defaults-file=../liquibase.properties", "update", "--changelog-file=master.sql"}
			}
			got, err := relativizeLiquibaseCreateArgs(args, root, root, filepath.Join(root, "recipes"))
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("recipe=%q want=%q error=%v", got, want, err)
			}
			for name, expected := range map[string]string{"db/master.sql": sql, "liquibase.properties": props} {
				actual, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
				if err != nil || string(actual) != expected {
					t.Fatal("alias rewrite modified selected bytes", name, err)
				}
			}
		})
	}
}
