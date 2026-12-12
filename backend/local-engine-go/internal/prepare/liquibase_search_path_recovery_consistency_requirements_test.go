package prepare

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// TestLiquibaseSearchPathRecoveryConsistency exercises F9/SP17 through actual
// admission, source publication and execution binding. A damaged saved request
// must not borrow an existing execution fingerprint for another resource or
// search selection. See liquibase-search-path-tests.md §7 and component §5.
// Only image resolution/inspection is fake; no Docker/SQL command is launched.
func TestLiquibaseSearchPathRecoveryConsistency(t *testing.T) {
	for _, variant := range []string{"unchanged", "projected_resource", "projected_search", "declared_resource"} {
		t.Run(variant, func(t *testing.T) {
			ctx := context.Background()
			m, base, db, _, _ := managedExecutionFixture(t)
			if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
				t.Fatal(err)
			}
			q := m.queue.(*queue.SQLiteStore)
			project := filepath.Join(m.stateStoreRoot, "consistency-source")
			if err := os.MkdirAll(filepath.Join(project, "db"), 0700); err != nil {
				t.Fatal(err)
			}
			const contents = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="saved" author="sqlrs"><sql>select 1701;</sql></changeSet></databaseChangeLog>`
			// Both files are admitted with identical bytes: refusal must follow
			// saved selection/identity, not a missing file or changed file hash.
			for _, name := range []string{"master.xml", "other.xml"} {
				if err := os.WriteFile(filepath.Join(project, "db", name), []byte(contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			digest := "sha256:" + strings.Repeat("a", 64)
			resolver := &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "latest", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: digest, DigestRef: "liquibase/liquibase@" + digest}}
			runner := &bindingImageRuntime{inspection: engineRuntime.RunnerImageInspection{LiquibaseVersion: "5.0.4", JavaMajor: 21, PostgreSQLJars: []engineRuntime.RunnerJar{{Path: "/liquibase/internal/lib/postgresql.jar", Digest: "sha256:" + strings.Repeat("b", 64)}}}}
			m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: runner, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "consistency-bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "consistency-projections")}
			// Use an eligible absolute coordinate so this identity test does not
			// stop at the separately tested relative-name normalization gap.
			prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: []string{"update", "--changelog-file", filepath.Join(project, "db", "master.xml"), "--search-path", "db"}})
			if err != nil {
				t.Fatal(err)
			}
			prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
			job := queue.JobRecord{JobID: "search-consistency", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
			if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
				t.Fatal(err)
			}
			_, closeInitial, err := m.bindContainerLiquibase(ctx, job.JobID, prepared)
			if closeInitial != nil {
				t.Cleanup(func() {
					if err := closeInitial(); err != nil {
						t.Error(err)
					}
				})
			}
			if err != nil {
				t.Fatal(err)
			}
			saved, found, err := q.GetJob(ctx, job.JobID)
			if err != nil || !found || saved.RequestJSON == nil {
				t.Fatal("saved admission unavailable", err)
			}
			record, found, err := q.GetLiquibaseExecutionForJob(ctx, job.JobID)
			if err != nil || !found || record.ExecutionFingerprint == "" {
				t.Fatal("saved execution unavailable", err)
			}
			lease, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
			if err != nil || !found {
				t.Fatal("saved source ownership unavailable", err)
			}
			manifest, err := m.containerLiquibase.Sources.ReadManifest(inputbundle.BundleRef{ManifestDigest: lease.BundleManifestDigest})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(project, filepath.Join(m.stateStoreRoot, "retired-consistency-source")); err != nil {
				t.Fatal(err)
			}
			candidate := saved
			if variant != "unchanged" {
				var document map[string]json.RawMessage
				if err := json.Unmarshal([]byte(*saved.RequestJSON), &document); err != nil {
					t.Fatal(err)
				}
				var snapshot map[string]json.RawMessage
				if err := json.Unmarshal(document["_sqlrs_container_admission"], &snapshot); err != nil {
					t.Fatal(err)
				}
				key, target := "normalized_args", snapshot
				if variant == "declared_resource" {
					key, target = "liquibase_args", document
				}
				var args []string
				if err := json.Unmarshal(target[key], &args); err != nil {
					t.Fatal(err)
				}
				changed := false
				for i, arg := range args {
					if variant == "projected_search" {
						if (arg == "--search-path" || arg == "--searchPath") && i+1 < len(args) {
							args[i+1], changed = ",", true
							break
						}
						if strings.HasPrefix(arg, "--search-path=") || strings.HasPrefix(arg, "--searchPath=") {
							args[i], changed = "--search-path=,", true
							break
						}
					} else if strings.Contains(arg, "master.xml") {
						args[i], changed = strings.Replace(arg, "master.xml", "other.xml", 1), true
						break
					}
				}
				if !changed {
					t.Fatal("fixture did not reach the named saved-argument mutation")
				}
				encoded, err := json.Marshal(args)
				if err != nil {
					t.Fatal(err)
				}
				target[key] = encoded
				if variant != "declared_resource" {
					document["_sqlrs_container_admission"], err = json.Marshal(snapshot)
					if err != nil {
						t.Fatal(err)
					}
				}
				encoded, err = json.Marshal(document)
				if err != nil {
					t.Fatal(err)
				}
				candidate.RequestJSON = strPtr(string(encoded))
			}
			calls := resolver.calls
			// Offer a different tag resolution: recovery must never ask for it.
			resolver.image.ManifestDigest = "sha256:" + strings.Repeat("d", 64)
			resolver.image.DigestRef = "liquibase/liquibase@" + resolver.image.ManifestDigest
			recovered, recoverErr := m.prepareFromJob(candidate)
			if recoverErr == nil {
				var closeRecovered func() error
				recovered, closeRecovered, recoverErr = m.bindContainerLiquibase(ctx, job.JobID, recovered)
				if closeRecovered != nil {
					t.Cleanup(func() {
						if err := closeRecovered(); err != nil {
							t.Error(err)
						}
					})
				}
			}
			if variant == "unchanged" {
				if recoverErr != nil || recovered.liquibaseFingerprint != record.ExecutionFingerprint || !reflect.DeepEqual(recovered.normalizedArgs, prepared.normalizedArgs) {
					t.Errorf("unchanged saved binding did not recover: %v", recoverErr)
				}
			} else if recoverErr == nil {
				t.Error("inconsistent saved arguments borrowed the original execution fingerprint")
			}
			if resolver.calls != calls {
				t.Error("recovery resolved the mutable runner tag again")
			}
			afterJob, ok, err := q.GetJob(ctx, job.JobID)
			if err != nil || !ok || !reflect.DeepEqual(saved, afterJob) {
				t.Error("recovery changed the admitted job", err)
			}
			afterRecord, ok, err := q.GetLiquibaseExecutionForJob(ctx, job.JobID)
			if err != nil || !ok || !reflect.DeepEqual(record, afterRecord) {
				t.Error("recovery changed the pinned execution", err)
			}
			afterLease, ok, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
			if err != nil || !ok || !reflect.DeepEqual(lease, afterLease) {
				t.Error("recovery released or changed the source owner", err)
			}
			afterManifest, err := m.containerLiquibase.Sources.ReadManifest(inputbundle.BundleRef{ManifestDigest: lease.BundleManifestDigest})
			if err != nil || !reflect.DeepEqual(manifest, afterManifest) {
				t.Error("recovery changed the immutable source manifest", err)
			}
		})
	}
}
