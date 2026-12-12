//go:build !windows

package liquibase

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
)

// SP05/F11: project entries cannot authorize an outside resource. Both the
// ordinary symlink refusal and a project containing the former boundary-probe
// name must retain the same public normalize/collect behavior.
func TestIssue173ProjectEntriesDoNotAuthorizeOutsideResource(t *testing.T) {
	for _, marker := range []bool{false, true} {
		name := "ordinary"
		if marker {
			name = "project_entries"
		}
		t.Run(name, func(t *testing.T) {
			root, outside := t.TempDir(), t.TempDir()
			db := filepath.Join(root, "db")
			if err := os.Mkdir(db, 0700); err != nil {
				t.Fatal(err)
			}
			const content = `<databaseChangeLog><changeSet id="outside" author="sqlrs"><sql>select 173;</sql></changeSet></databaseChangeLog>`
			writeFile(t, filepath.Join(db, "master.xml"), content)
			foreign := filepath.Join(outside, "master.xml")
			writeFile(t, foreign, content)
			resolver := inputset.NewWorkspaceResolver(root, root, nil)
			args := []string{"update", "--changelog-file", "master.xml", "--search-path", "db"}
			control, err := collectSearchContract(t, resolver, args)
			if err != nil || len(control.Entries) != 1 || control.Entries[0].Path != "db/master.xml" {
				t.Fatalf("inside-resource control refused: %+v %v", control, err)
			}
			if err := os.Remove(filepath.Join(db, "master.xml")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(foreign, filepath.Join(db, "master.xml")); err != nil {
				t.Fatal(err)
			}
			if marker {
				target := filepath.Join(outside, "marker")
				writeFile(t, target, "owned marker")
				for _, dir := range []string{root, db} {
					if err := os.Symlink(target, filepath.Join(dir, ".sqlrs-search-boundary")); err != nil {
						t.Fatal(err)
					}
				}
			}
			refused, err := collectSearchContract(t, resolver, args)
			if err == nil || len(refused.Entries) != 0 {
				t.Fatalf("project entries authorized outside resource: %+v %v", refused, err)
			}
			if data, err := os.ReadFile(foreign); err != nil || string(data) != content {
				t.Fatal("outside-resource refusal changed original bytes", err)
			}
		})
	}
}
