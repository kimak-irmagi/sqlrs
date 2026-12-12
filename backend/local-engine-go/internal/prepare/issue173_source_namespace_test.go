package prepare

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// F06/SP19: admitted cwd coordinates never grant an extra lookup root. Both
// references below identify an actual readable private sibling, so a mistaken
// cwd/root fallback would return a usable closure instead of this refusal.
// See liquibase-search-path-tests.md SP19 and the source-capture proposal.
func TestIssue173SourceNamespaceCannotGrantRootAccess(t *testing.T) {
	for _, reference := range []string{"/sqlrs/view/project/private/hidden.sql", "../private/hidden.sql"} {
		t.Run(reference, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range []string{"db", "shared", "private"} {
				if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
					t.Fatal(err)
				}
			}
			master := `<databaseChangeLog><include file="` + reference + `" relativeToChangelogFile="false"/></databaseChangeLog>`
			sentinel := []byte("--liquibase formatted sql\n--changeset sqlrs:hidden\nSELECT 999;\n")
			if err := os.WriteFile(filepath.Join(root, "db", "master.xml"), []byte(master), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "private", "hidden.sql"), sentinel, 0600); err != nil {
				t.Fatal(err)
			}
			m, base, _, _, _ := managedExecutionFixture(t)
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(t.TempDir(), "cas")}}
			p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: root, LiquibaseArgs: []string{"update", "--changelog-file=master.xml", "--search-path=db,shared"}})
			if err != nil {
				t.Fatal("normal selected main prerequisite", err)
			}
			before := issue174ProjectionInventory(t, root)
			if closure, err := collectLiquibaseSourceClosure(t.Context(), p, ""); err == nil || closure != nil {
				t.Fatal("source coordinates became an unauthorized lookup root", err)
			}
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, root)) {
				t.Fatal("root-boundary refusal changed source or private sentinel")
			}
		})
	}
}
