package prepare

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// TestLiquibaseSearchPathAdmissionSourceClosure checks SP11/SP12/SP18: lookup
// roots grant resource lookup, not wholesale workspace capture. The bundle
// contains the required XML/SQL/data closure and empty selected view directories.
func TestLiquibaseSearchPathAdmissionSourceClosure(t *testing.T) {
	ctx := context.Background()
	m, base, _, _, _ := managedExecutionFixture(t)
	q := m.queue.(*queue.SQLiteStore)
	project := filepath.Join(t.TempDir(), "project")
	wrap := func(body string) string {
		return `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog">` + body + `</databaseChangeLog>`
	}
	files := map[string]string{
		"db/master.xml":         wrap(`<include file="parts/child.xml" relativeToChangelogFile="true"/><changeSet id="rows" author="sqlrs"><sqlFile path="rows.sql" relativeToChangelogFile="false"/></changeSet>`),
		"db/parts/child.xml":    wrap(`<changeSet id="data" author="sqlrs"><loadData tableName="probe" file="data.csv" relativeToChangelogFile="false"/></changeSet>`),
		"shared/rows.sql":       "select 173;\n",
		"shared/data.csv":       "id\n173\n",
		"fixture.properties":    "liquibase.command.contextFilter=dev\n",
		"private/unrelated.sql": "preserve private source\n",
		"db/unrelated.xml":      wrap(`<changeSet id="unrelated" author="sqlrs"><sql>select 999;</sql></changeSet>`),
		"shared/unrelated.csv":  "private\n",
	}
	for name, data := range files {
		full := filepath.Join(project, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			t.Fatal(err)
		}
		writeTempFile(t, full, data)
	}
	if err := os.MkdirAll(filepath.Join(project, "empty"), 0700); err != nil {
		t.Fatal(err)
	}
	sources := inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "bundles")}
	m.containerLiquibase = &LiquibaseContainerDeps{Sources: sources}
	prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"--defaults-file", filepath.Join(project, "fixture.properties"), "--search-path", "db,shared,empty", "update", "--changelog-file", "master.xml"}})
	if err != nil {
		t.Fatal(err)
	}
	prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
	job := queue.JobRecord{JobID: "source-closure", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: "2026-12-06T00:00:00Z"}
	if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
		t.Fatal(err)
	}
	binding, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
	if err != nil || !found {
		t.Fatal("source binding missing", err)
	}
	ref := inputbundle.BundleRef{ManifestDigest: binding.BundleManifestDigest}
	manifest, err := sources.ReadManifest(ref)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range manifest.Files {
		names = append(names, entry.Path)
	}
	sort.Strings(names)
	want := []string{"project/db/master.xml", "project/db/parts/child.xml", "project/fixture.properties", "project/shared/data.csv", "project/shared/rows.sql"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("captured files differ from required closure: got=%q want=%q", names, want)
	}
	copy := filepath.Join(t.TempDir(), "observed-cas-view")
	if err := sources.Materialize(ctx, ref, copy); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"project", "project/db", "project/db/parts", "project/shared", "project/empty"} {
		info, err := os.Stat(filepath.Join(copy, filepath.FromSlash(name)))
		if err != nil || !info.IsDir() {
			t.Error("required logical view directory missing", name, err)
		}
	}
	for _, name := range []string{"private/unrelated.sql", "db/unrelated.xml", "shared/unrelated.csv"} {
		if _, err := os.Stat(filepath.Join(copy, "project", filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Error("unrelated source exposed in captured view", name, err)
		}
	}
	for name, data := range files {
		actual, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(name)))
		if err != nil || string(actual) != data {
			t.Error("admission changed original source", name, err)
		}
	}
}
