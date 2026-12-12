package prepare

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// TestLiquibaseSearchPathBoundIdentity uses actual source/job admission and
// execution binding with fixed target, runner and JDBC identities (SP13/SP14).
// Only image inspection/resolution is fake. This is the binding-level portion;
// planned task/state identities and actual cache adoption need separate tests.
func TestLiquibaseSearchPathBoundIdentity(t *testing.T) {
	ctx := context.Background()
	m, base, db, _, _ := managedExecutionFixture(t)
	if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	q := m.queue.(*queue.SQLiteStore)
	digest := "sha256:" + strings.Repeat("a", 64)
	resolver := &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "latest", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: digest, DigestRef: "liquibase/liquibase@" + digest}}
	runner := &bindingImageRuntime{inspection: engineRuntime.RunnerImageInspection{LiquibaseVersion: "5.0.4", JavaMajor: 21, PostgreSQLJars: []engineRuntime.RunnerJar{{Path: "/liquibase/internal/lib/postgresql.jar", Digest: "sha256:" + strings.Repeat("b", 64)}}}}
	m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: runner, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "identity-bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "identity-projections")}
	m.now = time.Now
	var baseline queue.LiquibaseExecutionRecord
	for _, tc := range []struct {
		name, roots, resource, context string
		equals, equal                  bool
	}{
		{"baseline", ".,db", "master.xml", "dev", false, true},
		{"relocated", ".,db", "master.xml", "dev", false, true},
		{"alternate_spelling", ".,db", "master.xml", "dev", true, true},
		{"root_order", "db,.", "master.xml", "dev", false, false},
		{"root_repeat", ".,db,db", "master.xml", "dev", false, false},
		{"resource_name", ".,db", "other.xml", "dev", false, false},
		{"ordinary_config", ".,db", "master.xml", "prod", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := filepath.Join(m.stateStoreRoot, "identity-source-"+tc.name)
			if err := os.MkdirAll(filepath.Join(project, "db"), 0700); err != nil {
				t.Fatal(err)
			}
			const main = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="same" author="sqlrs"><sql>select 1201;</sql></changeSet></databaseChangeLog>`
			for name, contents := range map[string]string{"master.xml": main, "other.xml": main, "db/keep.txt": "same source tree\n", "liquibase.properties": "liquibase.command.contextFilter=" + tc.context + "\n"} {
				if err := os.WriteFile(filepath.Join(project, filepath.FromSlash(name)), []byte(contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{"update", "--changelog-file", tc.resource, "--search-path", tc.roots}
			if tc.equals {
				args = []string{"update", "--changelog-file=" + tc.resource, "--searchPath=" + tc.roots}
			}
			prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: args})
			if err != nil {
				t.Fatal(err)
			}
			// All samples deliberately share the same already established DB
			// target. Source relocation must not invent a different target.
			prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
			job := queue.JobRecord{JobID: "search-identity-" + tc.name, PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
			if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
				t.Fatal(err)
			}
			bound, closeCopy, err := m.bindContainerLiquibase(ctx, job.JobID, prepared)
			if closeCopy != nil {
				t.Cleanup(func() {
					if err := closeCopy(); err != nil {
						t.Error(err)
					}
				})
			}
			if err != nil {
				t.Fatal(err)
			}
			record, found, err := q.GetLiquibaseExecutionForJob(ctx, job.JobID)
			if err != nil || !found || record.ExecutionFingerprint == "" || bound.liquibaseFingerprint != record.ExecutionFingerprint {
				t.Fatalf("real saved binding missing: %+v %t %v", record, found, err)
			}
			if record.PolicyRevision != "lb-container-v2" {
				t.Error("search semantics changed replay authority", record.PolicyRevision)
			}
			if tc.name == "baseline" {
				baseline = record
				return
			}
			if baseline.ExecutionFingerprint == "" {
				t.Fatal("baseline binding failed; equality cannot be established")
			}
			if record.TargetIdentityDigest != baseline.TargetIdentityDigest || record.ImageManifestDigest != baseline.ImageManifestDigest || record.DriverDigest != baseline.DriverDigest || record.PlatformOS != baseline.PlatformOS || record.PlatformArch != baseline.PlatformArch {
				t.Fatal("fixture changed an unrelated pinned execution input")
			}
			if tc.equal {
				for _, pair := range [][3]string{{"declaration", record.DeclarationDigest, baseline.DeclarationDigest}, {"effective", record.EffectiveConfigDigest, baseline.EffectiveConfigDigest}, {"bundle", record.BundleManifestDigest, baseline.BundleManifestDigest}, {"execution", record.ExecutionFingerprint, baseline.ExecutionFingerprint}} {
					if pair[1] != pair[2] {
						t.Errorf("equivalent relocated/spelled input changed %s: %s != %s", pair[0], pair[1], pair[2])
					}
				}
			} else {
				if record.EffectiveConfigDigest == baseline.EffectiveConfigDigest {
					t.Error("semantic search/config change omitted from effective-input digest")
				}
				if record.ExecutionFingerprint == baseline.ExecutionFingerprint {
					t.Error("semantic search/config change reused execution fingerprint")
				}
			}
		})
	}
}
