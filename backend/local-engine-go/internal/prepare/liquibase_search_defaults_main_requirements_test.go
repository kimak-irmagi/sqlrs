package prepare

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// TestLiquibaseSearchPathDefaultsMainResource checks SP02/SP03/SP15/SP17:
// properties select a main resource once, while the original declaration and
// captured defaults remain immutable. Binding must work after source removal.
func TestLiquibaseSearchPathDefaultsMainResource(t *testing.T) {
	for _, tc := range []struct {
		name, properties, resource string
		auto                       bool
		cli                        []string
	}{
		{"explicit", "searchPath=db\nliquibase.command.changelogFile=master.xml\n", "master.xml", false, nil},
		{"automatic", "searchPath=db\nchangelogFile=master.xml\n", "master.xml", true, nil},
		{"empty_cli_search", "searchPath=db\nchangeLogFile=master.xml\n", "master.xml", false, []string{"--search-path="}},
		{"cli_search_wins", "searchPath=missing\nliquibase.changelogFile=master.xml\n", "master.xml", false, []string{"--search-path=db"}},
		{"empty_prefixed_main", "searchPath=db\nliquibase.command.changelogFile=\nchangelogFile=master.xml\n", "master.xml", false, nil},
		{"absolute_main", "searchPath=db\nchangelogFile=${ABS}\n", "master.xml", false, nil},
		{"cli_main_wins", "searchPath=db\nchangelogFile=missing.xml\n", "master.xml", false, []string{"--changelog-file", "master.xml"}},
		{"escaped_unicode_main", "searchPath=db\nchangelogFile=caf\\u00e9.xml\n", "café.xml", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			m, base, db, _, _ := managedExecutionFixture(t)
			q := m.queue.(*queue.SQLiteStore)
			project := filepath.Join(t.TempDir(), "project")
			if err := os.MkdirAll(filepath.Join(project, "db"), 0700); err != nil {
				t.Fatal(err)
			}
			const xml = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"/>`
			writeTempFile(t, filepath.Join(project, "db", tc.resource), xml)
			writeTempFile(t, filepath.Join(project, "db", "other.xml"), xml)
			defaults := filepath.Join(project, "fixture.properties")
			if tc.auto {
				defaults = filepath.Join(project, "liquibase.properties")
			}
			properties := strings.ReplaceAll(tc.properties, "${ABS}", filepath.ToSlash(filepath.Join(project, "db", tc.resource)))
			writeTempFile(t, defaults, properties+"liquibase.command.contextFilter=dev\n")
			args := []string{"update"}
			if !tc.auto {
				args = append(args, "--defaults-file", defaults)
			}
			args = append(args, tc.cli...)
			original := append([]string(nil), args...)
			resolver := &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "latest", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: "sha256:" + strings.Repeat("a", 64), DigestRef: "liquibase/liquibase@sha256:" + strings.Repeat("a", 64)}}
			runner := &bindingImageRuntime{inspection: engineRuntime.RunnerImageInspection{LiquibaseVersion: "5.0.4", JavaMajor: 21, PostgreSQLJars: []engineRuntime.RunnerJar{{Path: "/liquibase/internal/lib/postgresql.jar", Digest: "sha256:" + strings.Repeat("b", 64)}}}}
			m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: runner, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "copies")}
			prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: args})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(args, original) || !reflect.DeepEqual(prepared.request.LiquibaseArgs, original) {
				t.Fatal("defaults selection rewrote the original declaration")
			}
			binding := prepared.liquibaseSearchBinding
			if binding == nil || len(binding.Resources) != 1 || binding.Resources[0].ResourceName != tc.resource || binding.Resources[0].Path != "db/"+tc.resource || binding.Resources[0].RootIndex == nil || *binding.Resources[0].RootIndex != 0 {
				t.Fatalf("defaults main resource not bound: %+v", binding)
			}
			wantKind := "relative_resource"
			if tc.name == "absolute_main" {
				wantKind = "absolute_coordinate"
			}
			if binding.Resources[0].OperandKind != wantKind || !containsArgPair(prepared.normalizedArgs, "--changelog-file", tc.resource) {
				t.Fatalf("wrong selected operand/projection: %+v %q", binding, prepared.normalizedArgs)
			}
			prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
			job := queue.JobRecord{JobID: "defaults-main", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: "2026-12-06T00:00:00Z"}
			if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
				t.Fatal(err)
			}
			saved, found, err := q.GetJob(ctx, job.JobID)
			if err != nil || !found || saved.RequestJSON == nil {
				t.Fatal("missing admitted defaults request", err)
			}
			var declaration struct {
				Args []string `json:"liquibase_args"`
			}
			if err := json.Unmarshal([]byte(*saved.RequestJSON), &declaration); err != nil || !reflect.DeepEqual(declaration.Args, original) {
				t.Fatal("saved declaration changed", err)
			}
			if err := os.Rename(project, project+"-retired"); err != nil {
				t.Fatal(err)
			}
			restored, err := m.prepareFromJob(saved)
			if err != nil {
				t.Fatal(err)
			}
			bound, closeCopy, err := m.bindContainerLiquibase(ctx, job.JobID, restored)
			if closeCopy != nil {
				t.Cleanup(func() {
					if err := closeCopy(); err != nil {
						t.Error(err)
					}
				})
			}
			if err != nil || bound.liquibaseProperties["liquibase.command.contextFilter"] != "dev" {
				t.Fatal("captured defaults did not bind after source removal", err)
			}
			for key := range bound.liquibaseProperties {
				if strings.Contains(strings.ToLower(key), "changelogfile") || strings.EqualFold(key, "searchPath") || strings.EqualFold(key, "liquibase.searchPath") {
					t.Fatal("selected file property retained for a second interpretation", key)
				}
			}
			var leases int
			if err := db.QueryRowContext(ctx, `SELECT count(*) FROM prepare_artifact_leases WHERE owner_kind='job' AND owner_id=? AND artifact_kind='bundle'`, job.JobID).Scan(&leases); err != nil || leases != 1 {
				t.Fatal("binding lost admitted source ownership", leases, err)
			}
		})
	}
}
