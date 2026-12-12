package prepare

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// SP07/SP12 retain the existing YAML decoder's scalar aliases/merge keys and
// ignore unrelated nested change metadata while selecting exact file edges.
func TestLiquibaseSourceClosureYAMLReferences(t *testing.T) {
	for _, tc := range []struct{ name, edges string }{
		{"scalar_alias", "  - include:\n      file: &child parts/child.xml\n      relativeToChangelogFile: true\n  - include:\n      file: *child\n      relativeToChangelogFile: true\n"},
		{"merge_key", "  - include: &edge\n      file: parts/child.xml\n      relativeToChangelogFile: true\n  - include:\n      <<: *edge\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			if err := os.MkdirAll(filepath.Join(project, "db", "parts"), 0700); err != nil {
				t.Fatal(err)
			}
			body := "databaseChangeLog:\n" + tc.edges + "  - changeSet:\n      id: data\n      author: sqlrs\n      changes:\n        - loadData:\n            file: parts/data.csv\n            relativeToChangelogFile: true\n            columns:\n              - column:\n                  name: id\n                  type: NUMERIC\n"
			writeTempFile(t, filepath.Join(project, "db", "master.yaml"), body)
			writeTempFile(t, filepath.Join(project, "db", "parts", "child.xml"), `<databaseChangeLog/>`)
			writeTempFile(t, filepath.Join(project, "db", "parts", "data.csv"), "id\n173\n")
			m, base, _, _, _ := managedExecutionFixture(t)
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "cas")}}
			p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"--search-path", "db", "update", "--changelog-file", "master.yaml"}})
			if err != nil {
				t.Fatal(err)
			}
			c, err := collectLiquibaseSourceClosure(context.Background(), p, "")
			if err != nil {
				t.Fatal(err)
			}
			files, _ := c.selected()
			var got []string
			for _, file := range files {
				got = append(got, file.Path)
			}
			want := []string{"project/db/master.yaml", "project/db/parts/child.xml", "project/db/parts/data.csv"}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("YAML closure differs: %q, want %q", got, want)
			}
		})
	}
}
