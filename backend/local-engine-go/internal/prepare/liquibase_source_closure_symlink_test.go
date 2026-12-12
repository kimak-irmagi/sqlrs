//go:build !windows

package prepare

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// SP18 rejects a replaced source symlink before parsing or capturing target
// bytes, including an otherwise valid target under another eligible directory.
func TestLiquibaseSourceClosureRejectsSymlinkBeforeRead(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "db"), 0700); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(project, "db", "master.xml")
	writeTempFile(t, main, `<databaseChangeLog/>`)
	target := filepath.Join(project, "target.xml")
	writeTempFile(t, target, "unparseable target that must not be read")
	m, base, _, _, _ := managedExecutionFixture(t)
	m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "cas")}}
	p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"--search-path", "db", "update", "--changelog-file", "master.xml"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(main); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, main); err != nil {
		t.Fatal(err)
	}
	if _, err := collectLiquibaseSourceClosure(context.Background(), p, ""); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatal("source symlink reached source read/parser", err)
	}
	bytes, err := os.ReadFile(target)
	if err != nil || string(bytes) != "unparseable target that must not be read" {
		t.Fatal("source target changed", err)
	}
}
