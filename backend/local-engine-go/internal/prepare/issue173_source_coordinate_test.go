//go:build linux || darwin

package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/searchbinding"
)

// F06: a Linux host filename can be legal locally but ineligible in the
// portable view grammar. Selected roots do not make that cwd coordinate valid.
// See issue173-completion-program-2026-12-07.md F06 and searchbinding revision 1.
func TestIssue173NonportableCwdSourceRefusal(t *testing.T) {
	root := t.TempDir()
	cwd := filepath.Join(root, "cwd:nonportable")
	dbRoot := filepath.Join(root, "db")
	for _, dir := range []string{cwd, dbRoot} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dbRoot, "master.sql"), []byte("--liquibase formatted sql\n--changeset sqlrs:173\nSELECT 173;\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, "sentinel"), []byte("private cwd sentinel\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m, base, _, _, _ := managedExecutionFixture(t)
	m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(t.TempDir(), "cas")}}
	p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: cwd, LiquibaseArgs: []string{"update", "--changelog-file=master.sql", "--search-path=" + dbRoot}})
	if err != nil {
		t.Fatal("normal host preparation prerequisite", err)
	}
	before := issue174ProjectionInventory(t, root)
	if closure, err := collectLiquibaseSourceClosure(t.Context(), p, ""); closure != nil || !errors.Is(err, searchbinding.ErrInvalid) {
		t.Fatal("nonportable cwd became an admitted source coordinate", err)
	}
	if !reflect.DeepEqual(before, issue174ProjectionInventory(t, root)) {
		t.Fatal("nonportable cwd refusal changed readable source sentinels")
	}
}
