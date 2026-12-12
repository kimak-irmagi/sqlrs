package prepare

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// F08 starts with a real prepared request and captured/materialized view.
// Moving its test-owned original project proves the reader uses admitted bytes,
// not the client's current filesystem. See the search-path amendment §§4–5.
func issue173AdmittedMetadataFixture(t *testing.T, absolute bool) (preparedRequest, string, string) {
	t.Helper()
	parent := t.TempDir()
	project := filepath.Join(parent, "project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"master.xml": "<databaseChangeLog/>\n", "liquibase.properties": "x=y\n"} {
		if err := os.WriteFile(filepath.Join(project, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m, base, _, _, _ := managedExecutionFixture(t)
	store := inputbundle.Store{Root: filepath.Join(t.TempDir(), "cas")}
	m.containerLiquibase = &LiquibaseContainerDeps{Sources: store}
	main := "master.xml"
	if absolute {
		main = filepath.Join(project, main)
	}
	p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"update", "--changelog-file=" + main}})
	if err != nil {
		t.Fatal(err)
	}
	closure, err := collectLiquibaseSourceClosure(t.Context(), p, "")
	if err != nil {
		t.Fatal(err)
	}
	files, dirs := closure.selected()
	ref, err := store.PublishView(t.Context(), files, dirs)
	if err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(t.TempDir(), "view")
	if err := store.Materialize(t.Context(), ref, view); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(project, filepath.Join(parent, "detached-project")); err != nil {
		t.Fatal(err)
	}
	properties, digest, err := readAdmittedLiquibaseSettings(view, p)
	if err != nil || digest == "" || !reflect.DeepEqual(properties, map[string]string{"x": "y"}) {
		t.Fatal("captured settings control refused or read live source", err, properties)
	}
	return p, view, digest
}

// Corrupted saved rendering must not escape the admitted namespace or return
// partial settings/identity. Existing valid files prevent missing-file errors
// from masking an absent namespace/canonical-path guard.
func TestIssue173AdmittedSettingsMetadataRefusal(t *testing.T) {
	for _, mode := range []string{"outside-prefix", "traversal", "dot", "missing-value", "repeated-split", "repeated-equals", "missing-binding", "missing-workdir"} {
		t.Run(mode, func(t *testing.T) {
			p, view, _ := issue173AdmittedMetadataFixture(t, false)
			foreign := filepath.Join(filepath.Dir(view), "outside.properties")
			if err := os.WriteFile(foreign, []byte("x=y\n"), 0600); err != nil {
				t.Fatal(err)
			}
			setDefaults := func(value string) {
				p.normalizedArgs = []string{"update", "--changelog-file=master.xml", "--defaults-file=" + value}
			}
			switch mode {
			case "outside-prefix":
				setDefaults(foreign)
			case "traversal":
				setDefaults("/sqlrs/view/../outside.properties")
			case "dot":
				setDefaults("/sqlrs/view/project/./liquibase.properties")
			case "missing-value":
				p.normalizedArgs = []string{"update", "--changelog-file=master.xml", "--defaults-file"}
			case "repeated-split":
				p.normalizedArgs = []string{"update", "--changelog-file=master.xml", "--defaults-file", "/sqlrs/view/project/liquibase.properties", "--defaults-file", "/sqlrs/view/project/liquibase.properties"}
			case "repeated-equals":
				p.normalizedArgs = []string{"update", "--changelog-file=master.xml", "--defaults-file=/sqlrs/view/project/liquibase.properties", "--defaults-file=/sqlrs/view/project/liquibase.properties"}
			case "missing-binding":
				p.liquibaseSearchBinding = nil
			case "missing-workdir":
				p.liquibaseContainerWorkDir = ""
			}
			properties, digest, err := readAdmittedLiquibaseSettings(view, p)
			if err == nil || properties != nil || digest != "" {
				t.Fatal("invalid saved metadata returned settings or identity", err, properties)
			}
			if closure, err := collectLiquibaseSourceClosure(t.Context(), p, view); err == nil || closure != nil {
				t.Fatal("invalid saved coordinates returned a captured closure", err)
			}
			if data, err := os.ReadFile(foreign); err != nil || string(data) != "x=y\n" {
				t.Fatal("refusal changed foreign data", err)
			}
			if data, err := os.ReadFile(filepath.Join(view, "project", "liquibase.properties")); err != nil || string(data) != "x=y\n" {
				t.Fatal("refusal changed admitted data", err)
			}
		})
	}
}

func TestIssue173CapturedSelectionDeclarationRefusal(t *testing.T) {
	for _, mode := range []string{"relative-cwd", "remote-search", "empty-defaults", "remote-defaults", "different-workdir"} {
		t.Run(mode, func(t *testing.T) {
			p, _, _ := issue173AdmittedMetadataFixture(t, false)
			switch mode {
			case "relative-cwd":
				p.request.WorkDir = "relative"
			case "remote-search":
				p.request.LiquibaseArgs = append(p.request.LiquibaseArgs, "--search-path=https://example.invalid/db")
			case "empty-defaults":
				p.request.LiquibaseArgs = append(p.request.LiquibaseArgs, "--defaults-file=")
			case "remote-defaults":
				p.request.LiquibaseArgs = append(p.request.LiquibaseArgs, "--defaults-file=https://example.invalid/settings")
			case "different-workdir":
				p.liquibaseContainerWorkDir = "/sqlrs/view/other"
			}
			if err := verifyCapturedLiquibaseSearch(map[string]string{"x": "y"}, p); err == nil {
				t.Fatal("saved declaration mismatch gained selection authority")
			}
			if properties, digest, err := boundLiquibaseEffectiveInputs(map[string]string{"x": "y"}, p); err == nil || properties != nil || digest != "" {
				t.Fatal("saved declaration mismatch returned partial identity", err)
			}
		})
	}
}

func TestIssue173CapturedAbsoluteMainInheritsWorkSource(t *testing.T) {
	p, view, digest := issue173AdmittedMetadataFixture(t, true)
	properties, repeated, err := readAdmittedLiquibaseSettings(view, p)
	if err != nil || repeated != digest || !reflect.DeepEqual(properties, map[string]string{"x": "y"}) {
		t.Fatal("eligible absolute main lost inherited captured source", err)
	}
}
