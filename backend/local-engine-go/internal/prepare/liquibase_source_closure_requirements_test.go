package prepare

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// SP11/SP12/SP18 exercise real supported graph formats and consistency
// witnesses. These checks do not substitute for admission/native ownership.
func TestLiquibaseSourceClosureSupportedFormats(t *testing.T) {
	for _, tc := range []struct{ name, main, child string }{
		{"xml", "master.xml", `<databaseChangeLog><include file="parts/child.xml"/></databaseChangeLog>`},
		{"json", "master.json", `{"databaseChangeLog":[{"include":{"file":"parts/child.xml"}}]}`},
		{"yaml", "master.yaml", "databaseChangeLog:\n  - include:\n      file: parts/child.xml\n"},
		{"sql", "master.sql", "--liquibase formatted sql\n--changeset sqlrs:1\nselect 1;\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			if err := os.MkdirAll(filepath.Join(project, "db", "parts"), 0700); err != nil {
				t.Fatal(err)
			}
			writeTempFile(t, filepath.Join(project, "db", tc.main), tc.child)
			writeTempFile(t, filepath.Join(project, "db", "parts", "child.xml"), `<databaseChangeLog><changeSet id="1" author="sqlrs"><sqlFile path="rows.sql" relativeToChangelogFile="true"/></changeSet></databaseChangeLog>`)
			writeTempFile(t, filepath.Join(project, "db", "parts", "rows.sql"), "select 173;")
			writeTempFile(t, filepath.Join(project, "db", "private.xml"), "private")
			m, base, _, _, _ := managedExecutionFixture(t)
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "cas")}}
			p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"--search-path", "db", "update", "--changelog-file", tc.main}})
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
			want := []string{"project/db/" + tc.main}
			if tc.name != "sql" {
				want = append(want, "project/db/parts/child.xml", "project/db/parts/rows.sql")
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("wrong source closure: %q, want %q", got, want)
			}
			if err := c.recheck(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLiquibaseSourceClosureCaptureWitnesses(t *testing.T) {
	for _, variant := range []string{"earlier_candidate", "selected_bytes", "include_all_listing", "unrelated_file"} {
		t.Run(variant, func(t *testing.T) {
			project := t.TempDir()
			for _, dir := range []string{"a", "b", "b/parts"} {
				if err := os.MkdirAll(filepath.Join(project, filepath.FromSlash(dir)), 0700); err != nil {
					t.Fatal(err)
				}
			}
			writeTempFile(t, filepath.Join(project, "b", "master.xml"), `<databaseChangeLog><includeAll path="parts"/></databaseChangeLog>`)
			writeTempFile(t, filepath.Join(project, "b", "parts", "child.xml"), `<databaseChangeLog/>`)
			m, base, _, _, _ := managedExecutionFixture(t)
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "cas")}}
			p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"--search-path", "a,b", "update", "--changelog-file", "master.xml"}})
			if err != nil {
				t.Fatal(err)
			}
			c, err := collectLiquibaseSourceClosure(context.Background(), p, "")
			if err != nil {
				t.Fatal(err)
			}
			before, _ := c.selected()
			switch variant {
			case "earlier_candidate":
				writeTempFile(t, filepath.Join(project, "a", "master.xml"), `<databaseChangeLog/>`)
			case "selected_bytes":
				writeTempFile(t, filepath.Join(project, "b", "parts", "child.xml"), `<databaseChangeLog><!-- changed --></databaseChangeLog>`)
			case "include_all_listing":
				writeTempFile(t, filepath.Join(project, "b", "parts", "new.xml"), `<databaseChangeLog/>`)
			case "unrelated_file":
				writeTempFile(t, filepath.Join(project, "b", "private.sql"), "private")
			}
			err = c.recheck()
			if variant == "unrelated_file" {
				if err != nil {
					t.Fatal("unrelated source changed capture", err)
				}
				after, _ := c.selected()
				if !reflect.DeepEqual(before, after) {
					t.Fatal("unrelated file entered source closure")
				}
			} else if err == nil {
				t.Fatal("changed source witness accepted")
			}
		})
	}
}

// An admitted absolute dependency is a coordinate within eligible roots. Its
// projection is lexical on restore, without reopening the original host tree.
func TestLiquibaseSourceClosureAbsoluteReferences(t *testing.T) {
	project := t.TempDir()
	for _, dir := range []string{"db", "shared"} {
		if err := os.MkdirAll(filepath.Join(project, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	leaf := filepath.Join(project, "shared", "rows.sql")
	writeTempFile(t, leaf, "select 173;")
	writeTempFile(t, filepath.Join(project, "db", "master.xml"), `<databaseChangeLog><changeSet id="1" author="sqlrs"><sqlFile path="`+filepath.ToSlash(leaf)+`" relativeToChangelogFile="false"/></changeSet></databaseChangeLog>`)
	m, base, _, _, _ := managedExecutionFixture(t)
	sources := inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "cas")}
	m.containerLiquibase = &LiquibaseContainerDeps{Sources: sources}
	p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"--search-path", "db,shared", "update", "--changelog-file", "master.xml"}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := collectLiquibaseSourceClosure(context.Background(), p, "")
	if err != nil {
		t.Fatal(err)
	}
	files, dirs := c.selected()
	if len(files) != 2 || files[1].Path != "project/shared/rows.sql" {
		t.Fatalf("absolute dependency lost: %+v", files)
	}
	ref, err := sources.PublishView(context.Background(), files, dirs)
	if err != nil {
		t.Fatal(err)
	}
	copy := filepath.Join(t.TempDir(), "copy")
	if err := sources.Materialize(context.Background(), ref, copy); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(project, project+"-retired"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Rename(project+"-retired", project); err != nil {
			t.Error(err)
		}
	})
	manifest, err := sources.ReadManifest(ref)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyCapturedLiquibaseSourceClosure(context.Background(), p, copy, manifest); err != nil {
		t.Fatal("absolute reference restore read live sources", err)
	}
}
