package liquibase

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
)

// F11 checks admitted properties grammar through source collection, retaining
// original bytes. See issue173-completion-program-2026-12-07.md.
func TestIssue173DefaultsGrammarRetainsSelectedResource(t *testing.T) {
	for _, properties := range []string{
		"liquibase.\\u0073earchPath=.\nchangelogFile=master.sql\n",
		"searchPath=.\nchangelogFile=\\tmaster.sql\\r\\n\\f\n",
		"searchPath=.\nchangelogFile=mas\\\n  ter.sql\n",
	} {
		t.Run(strings.ReplaceAll(properties, "\n", ";"), func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "liquibase.properties"), properties)
			const sql = "--liquibase formatted sql\n--changeset sqlrs:173\nselect 173;\n"
			writeFile(t, filepath.Join(root, "master.sql"), sql)
			got, err := Collect([]string{"update"}, inputset.NewDiffResolver(root), inputset.OSFileSystem{})
			if err != nil || len(got.Entries) != 2 {
				t.Fatalf("valid properties lost exact selected closure: %+v %v", got, err)
			}
			wantBytes := map[string]string{"liquibase.properties": properties, "master.sql": sql}
			seen := map[string]bool{}
			for _, entry := range got.Entries {
				content, found := wantBytes[entry.Path]
				sum := sha256.Sum256([]byte(content))
				if !found || seen[entry.Path] || entry.Hash != hex.EncodeToString(sum[:]) || entry.AbsPath != filepath.Join(root, entry.Path) {
					t.Fatalf("selected resource identity differs: %+v", entry)
				}
				seen[entry.Path] = true
			}
			for name, want := range map[string]string{"liquibase.properties": properties, "master.sql": sql} {
				data, err := os.ReadFile(filepath.Join(root, name))
				if err != nil || string(data) != want {
					t.Fatal("collection rewrote admitted properties or SQL", name, err)
				}
			}
		})
	}
}

func TestIssue173DefaultsGrammarRefusesPartialSelection(t *testing.T) {
	for name, properties := range map[string]string{
		"empty-key":         "=value\n",
		"escaped-space-key": "bad\\ key=value\n",
		"short-unicode":     "changelogFile=master\\u12.sql\n",
		"oversized-line":    "changelogFile=" + strings.Repeat("a", 1024*1024) + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "liquibase.properties"), properties)
			writeFile(t, filepath.Join(root, "master.sql"), "select 173;\n")
			got, err := Collect([]string{"update"}, inputset.NewDiffResolver(root), inputset.OSFileSystem{})
			if err == nil || len(got.Entries) != 0 {
				t.Fatal("invalid properties returned a partial closure", err)
			}
			data, err := os.ReadFile(filepath.Join(root, "liquibase.properties"))
			if err != nil || string(data) != properties {
				t.Fatal("refusal changed original properties", err)
			}
		})
	}
}
