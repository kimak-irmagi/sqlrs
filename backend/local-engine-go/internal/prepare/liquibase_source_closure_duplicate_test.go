package prepare

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// SP07/SP08/SP12 retain native duplicate ERROR rather than substituting a later
// unrelated parse error. WARN still traverses the selected graph normally.
func TestLiquibaseSourceClosureDuplicateFailurePrecedence(t *testing.T) {
	for _, mode := range []string{"ERROR", "WARN"} {
		t.Run(mode, func(t *testing.T) {
			project := t.TempDir()
			for _, dir := range []string{"a/all", "b/all"} {
				if err := os.MkdirAll(filepath.Join(project, filepath.FromSlash(dir)), 0700); err != nil {
					t.Fatal(err)
				}
			}
			writeTempFile(t, filepath.Join(project, "fixture.properties"), "liquibase.duplicateFileMode="+mode+"\n")
			writeTempFile(t, filepath.Join(project, "a", "master.xml"), `<databaseChangeLog><includeAll path="all" relativeToChangelogFile="false"/></databaseChangeLog>`)
			writeTempFile(t, filepath.Join(project, "a", "all", "duplicate.xml"), `<databaseChangeLog/>`)
			writeTempFile(t, filepath.Join(project, "b", "all", "duplicate.xml"), "secondary invalid XML must remain native duplicate input")
			writeTempFile(t, filepath.Join(project, "a", "all", "z-invalid.xml"), "later invalid XML must not replace duplicate ERROR")
			m, base, _, _, _ := managedExecutionFixture(t)
			sources := inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "cas")}
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: sources}
			p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"--defaults-file", filepath.Join(project, "fixture.properties"), "--search-path", "a,b", "update", "--changelog-file", "master.xml"}})
			if err != nil {
				t.Fatal(err)
			}
			c, err := collectLiquibaseSourceClosure(context.Background(), p, "")
			if mode == "WARN" {
				if err == nil {
					t.Fatal("WARN incorrectly suppressed later required parse failure")
				}
				return
			}
			if err != nil {
				t.Fatal("native duplicate ERROR replaced by unrelated parser failure", err)
			}
			files, dirs := c.selected()
			expected := map[string]bool{"project/a/master.xml": true, "project/fixture.properties": true, "project/a/all/duplicate.xml": true, "project/b/all/duplicate.xml": true}
			if len(files) != len(expected) {
				t.Fatalf("duplicate closure includes unrelated inputs: %+v", files)
			}
			for _, file := range files {
				if !expected[file.Path] {
					t.Fatal("unexpected duplicate closure file", file.Path)
				}
			}
			ref, err := sources.PublishView(context.Background(), files, dirs)
			if err != nil {
				t.Fatal(err)
			}
			copy := filepath.Join(t.TempDir(), "copy")
			if err := sources.Materialize(context.Background(), ref, copy); err != nil {
				t.Fatal(err)
			}
			manifest, err := sources.ReadManifest(ref)
			if err != nil {
				t.Fatal(err)
			}
			if err := verifyCapturedLiquibaseSourceClosure(context.Background(), p, copy, manifest); err != nil {
				t.Fatal("captured duplicate selection not reproducible", err)
			}
		})
	}
}
