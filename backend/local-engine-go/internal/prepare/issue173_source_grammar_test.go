package prepare

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// F06 qualifies malformed source graphs through real prepared coordinates and
// actual collection, rather than constructing private parser nodes. See
// issue173-completion-program-2026-12-07.md and the source-capture proposal.
func TestIssue173CapturedSourceGrammarRefusal(t *testing.T) {
	cases := []struct{ name, extension, valid, invalid string }{
		{"xml-empty", ".xml", "<databaseChangeLog/>", "<!-- no root -->"},
		{"xml-root", ".xml", "<databaseChangeLog/>", "<other/>"},
		{"xml-truncated", ".xml", "<databaseChangeLog/>", "<databaseChangeLog><changeSet>"},
		{"json-invalid", ".json", `{"databaseChangeLog":[]}`, `{"databaseChangeLog":`},
		{"json-scalar", ".json", `{"databaseChangeLog":[]}`, `17`},
		{"json-missing-root", ".json", `{"databaseChangeLog":[]}`, `{"other":[]}`},
		{"json-invalid-file-type", ".json", `{"databaseChangeLog":[]}`, `{"databaseChangeLog":[{"include":{"file":["child.sql"]}}]}`},
		{"yaml-empty", ".yaml", "databaseChangeLog: []\n", ""},
		{"yaml-truncated", ".yaml", "databaseChangeLog: []\n", "databaseChangeLog: [\n"},
		{"yaml-sequence-root", ".yaml", "databaseChangeLog: []\n", "- other\n"},
		{"yaml-missing-root", ".yaml", "databaseChangeLog: []\n", "other: []\n"},
		{"yaml-trailing-document", ".yaml", "databaseChangeLog: []\n", "databaseChangeLog: []\n---\ndatabaseChangeLog: []\n"},
		{"yaml-cycle", ".yaml", "databaseChangeLog: []\n", "databaseChangeLog: &loop\n  - *loop\n"},
		{"sql-secure-include", ".sql", "--liquibase formatted sql\n--changeset sqlrs:173\nSELECT 173;\n", "--liquibase formatted sql\n--include file:child.sql\n"},
		{"sql-secure-includeall", ".sql", "--liquibase formatted sql\n--changeset sqlrs:173\nSELECT 173;\n", "--liquibase formatted sql\n--includeAll path:parts\n"},
		{"xml-custom-change", ".xml", "<databaseChangeLog/>", `<databaseChangeLog><changeSet id="one" author="sqlrs"><customChange class="example.Loader"/></changeSet></databaseChangeLog>`},
		{"xml-custom-precondition", ".xml", "<databaseChangeLog/>", `<databaseChangeLog><preConditions><customPrecondition class="example.Loader"/></preConditions></databaseChangeLog>`},
		{"xml-comparator", ".xml", "<databaseChangeLog/>", `<databaseChangeLog><includeAll path="parts" resourceComparator="example.Order"/></databaseChangeLog>`},
		{"xml-filter", ".xml", "<databaseChangeLog/>", `<databaseChangeLog><includeAll path="parts" filter="example.Filter"/></databaseChangeLog>`},
		{"json-comparator", ".json", `{"databaseChangeLog":[]}`, `{"databaseChangeLog":[{"includeAll":{"path":"parts","resourceComparator":"example.Order"}}]}`},
		{"yaml-filter", ".yaml", "databaseChangeLog: []\n", "databaseChangeLog:\n - includeAll:\n    path: parts\n    filter: example.Filter\n"},
		{"xml-missing-file", ".xml", "<databaseChangeLog/>", `<databaseChangeLog><changeSet id="one" author="sqlrs"><sqlFile/></changeSet></databaseChangeLog>`},
		{"xml-remote-file", ".xml", "<databaseChangeLog/>", `<databaseChangeLog><include file="https://example.invalid/child.xml"/></databaseChangeLog>`},
		{"xml-placeholder-file", ".xml", "<databaseChangeLog/>", `<databaseChangeLog><include file="${source}"/></databaseChangeLog>`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			name := "master" + tc.extension
			file := filepath.Join(root, name)
			if err := os.WriteFile(file, []byte(tc.valid), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(root, "parts"), 0700); err != nil {
				t.Fatal(err)
			}
			dependencies := map[string]string{
				"child.sql":       "--liquibase formatted sql\n--changeset sqlrs:child\nSELECT 174;\n",
				"parts/child.sql": "--liquibase formatted sql\n--changeset sqlrs:part\nSELECT 175;\n",
			}
			for dependency, body := range dependencies {
				if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(dependency)), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			unrelated := filepath.Join(root, "unrelated")
			if err := os.WriteFile(unrelated, []byte("preserved"), 0600); err != nil {
				t.Fatal(err)
			}
			m, base, _, _, _ := managedExecutionFixture(t)
			cas := filepath.Join(t.TempDir(), "cas")
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: cas}}
			p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: root, LiquibaseArgs: []string{"update", "--changelog-file=" + name, "--search-path=."}})
			if err != nil {
				t.Fatal("real prepared coordinate refused", err)
			}
			control, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if err != nil {
				t.Fatal("valid source control refused", err)
			}
			files, _ := control.selected()
			want := []inputbundle.SelectedFile{{File: inputbundle.File{Path: "project/" + name, Source: file}, ExpectedDigest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(tc.valid)))}}
			if !reflect.DeepEqual(files, want) {
				t.Fatal("control lost exact coordinates/digest or captured unrelated resources", files)
			}
			if err := os.WriteFile(file, []byte(tc.invalid), 0600); err != nil {
				t.Fatal(err)
			}
			if got, err := collectLiquibaseSourceClosure(t.Context(), p, ""); err == nil || got != nil {
				t.Fatal("invalid graph returned a captured closure", err)
			}
			if got, err := os.ReadFile(file); err != nil || string(got) != tc.invalid {
				t.Fatal("refusal changed original graph", err)
			}
			if got, err := os.ReadFile(unrelated); err != nil || string(got) != "preserved" {
				t.Fatal("refusal changed unrelated data", err)
			}
			for dependency, body := range dependencies {
				if got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(dependency))); err != nil || string(got) != body {
					t.Fatal("refusal changed potential dependency", dependency, err)
				}
			}
			if _, err := os.Stat(cas); !os.IsNotExist(err) {
				t.Fatal("invalid graph created CAS authority", err)
			}
		})
	}
}

// The approved collector contract resolves typed YAML aliases/merge keys and
// JSON last-key semantics while retaining the original raw changelog bytes.
func TestIssue173CapturedSourceStructuredSelection(t *testing.T) {
	cases := []struct{ name, extension, body string }{
		{"yaml-alias", ".yaml", "edge: &edge\n  file: last.sql\ndatabaseChangeLog:\n - include: *edge\n"},
		{"yaml-merge", ".yaml", "edge: &edge\n  file: last.sql\ndatabaseChangeLog:\n - include:\n    <<: *edge\n"},
		{"json-last-key", ".json", `{"databaseChangeLog":[{"include":{"file":"first.sql","file":"last.sql"}}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			name := "master" + tc.extension
			bodies := map[string]string{name: tc.body, "first.sql": "SELECT 1701;\n", "last.sql": "SELECT 1702;\n"}
			for file, body := range bodies {
				if err := os.WriteFile(filepath.Join(root, file), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			m, base, _, _, _ := managedExecutionFixture(t)
			cas := filepath.Join(t.TempDir(), "cas")
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: cas}}
			p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: root, LiquibaseArgs: []string{"update", "--changelog-file=" + name, "--search-path=."}})
			if err != nil {
				t.Fatal(err)
			}
			closure, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if err != nil {
				t.Fatal("typed source selection refused", err)
			}
			files, _ := closure.selected()
			want := []inputbundle.SelectedFile{
				{File: inputbundle.File{Path: "project/last.sql", Source: filepath.Join(root, "last.sql")}, ExpectedDigest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("SELECT 1702;\n")))},
				{File: inputbundle.File{Path: "project/" + name, Source: filepath.Join(root, name)}, ExpectedDigest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(tc.body)))},
			}
			if !reflect.DeepEqual(files, want) {
				t.Fatal("typed selection changed names/raw digests or included the shadowed file", files)
			}
			for file, body := range bodies {
				if got, err := os.ReadFile(filepath.Join(root, file)); err != nil || string(got) != body {
					t.Fatal("collection changed original source", file, err)
				}
			}
			if _, err := os.Stat(cas); !os.IsNotExist(err) {
				t.Fatal("collection published before admission", err)
			}
		})
	}
}
