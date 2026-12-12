package prepare

import (
	"context"
	"errors"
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

// TestLiquibaseSearchPathProjectionFaults exercises the existing projection
// lifecycle from actual source/job admission (SP18/F11/F12). Filesystem cuts
// operate only on this test's exact namespace; immutable CAS and unrelated
// sentinels remain separate from disposable copies. No SQL executor is used.
func TestLiquibaseSearchPathProjectionFaults(t *testing.T) {
	for _, variant := range []string{"control", "allocation_blocked", "blob_unavailable", "cleanup_before", "cleanup_after", "blob_unavailable_cleanup_after"} {
		t.Run(variant, func(t *testing.T) {
			ctx := context.Background()
			m, base, db, _, _ := managedExecutionFixture(t)
			if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
				t.Fatal(err)
			}
			q := m.queue.(*queue.SQLiteStore)
			project := filepath.Join(m.stateStoreRoot, "projection-source")
			if err := os.MkdirAll(project, 0700); err != nil {
				t.Fatal(err)
			}
			const contents = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="projection" author="sqlrs"><sql>select 1901;</sql></changeSet></databaseChangeLog>`
			if err := os.WriteFile(filepath.Join(project, "master.xml"), []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			sentinel := filepath.Join(m.stateStoreRoot, "other-projection-sentinel")
			if err := os.WriteFile(sentinel, []byte("keep other owner"), 0600); err != nil {
				t.Fatal(err)
			}
			digest := "sha256:" + strings.Repeat("a", 64)
			resolver := &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "latest", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: digest, DigestRef: "liquibase/liquibase@" + digest}}
			runner := &bindingImageRuntime{inspection: engineRuntime.RunnerImageInspection{LiquibaseVersion: "5.0.4", JavaMajor: 21, PostgreSQLJars: []engineRuntime.RunnerJar{{Path: "/liquibase/internal/lib/postgresql.jar", Digest: "sha256:" + strings.Repeat("b", 64)}}}}
			m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: runner, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "projection-bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "projection-copies")}
			prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: []string{"update", "--search-path", ".", "--changelog-file", filepath.Join(project, "master.xml")}})
			if err != nil {
				t.Fatal(err)
			}
			prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
			job := queue.JobRecord{JobID: "search-projection", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
			if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
				t.Fatal(err)
			}
			lease, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
			if err != nil || !found {
				t.Fatal(err)
			}
			ref := inputbundle.BundleRef{ManifestDigest: lease.BundleManifestDigest}
			manifest, err := m.containerLiquibase.Sources.ReadManifest(ref)
			if err != nil || len(manifest.Files) != 1 {
				t.Fatal("actual source fixture missing", err)
			}
			if err := os.Rename(project, filepath.Join(m.stateStoreRoot, "retired-projection-source")); err != nil {
				t.Fatal(err)
			}
			obstruction := filepath.Join(m.containerLiquibase.MaterializedRoot, "jobs")
			if variant == "allocation_blocked" {
				if err := os.MkdirAll(filepath.Dir(obstruction), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(obstruction, []byte("owned allocation obstacle"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			missingBlob := strings.HasPrefix(variant, "blob_unavailable")
			blob := filepath.Join(m.containerLiquibase.Sources.Root, "blobs", strings.TrimPrefix(manifest.Files[0].Digest, "sha256:"))
			heldBlob := blob + ".retained-by-test"
			if missingBlob {
				if err := os.Rename(blob, heldBlob); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if _, err := os.Stat(heldBlob); err == nil {
						if err := os.Rename(heldBlob, blob); err != nil {
							t.Error(err)
						}
					}
				})
			}
			bound, closeCopy, bindErr := m.bindContainerLiquibase(ctx, job.JobID, prepared)
			if closeCopy != nil {
				t.Cleanup(func() {
					if bound.liquibaseProjection != nil {
						bound.liquibaseProjection.job.owner.hook = nil
					}
					if err := closeCopy(); err != nil {
						t.Error(err)
					}
				})
			}
			if variant == "allocation_blocked" {
				if bindErr == nil || closeCopy != nil || resolver.calls != 0 {
					t.Fatal("allocation failure did not precede image/execution work", bindErr)
				}
				if err := os.Remove(obstruction); err != nil {
					t.Fatal(err)
				}
			} else {
				if closeCopy == nil || bound.liquibaseProjection == nil {
					t.Fatal("allocated success/failure lost the exact cleanup locator", bindErr)
				}
				if missingBlob {
					if bindErr == nil || !errors.Is(bindErr, os.ErrNotExist) || resolver.calls != 0 {
						t.Error("missing admitted bytes did not fail before image/execution binding", bindErr)
					}
				} else if bindErr != nil {
					t.Fatal("control projection failed", bindErr)
				}
				if strings.Contains(variant, "cleanup_") {
					cut := "after:payload_remove"
					if variant == "cleanup_before" {
						cut = "before:payload_remove"
					}
					fired := false
					cleanupFailure := errors.New("owned projection cleanup boundary unavailable")
					bound.liquibaseProjection.job.owner.hook = func(point string) error {
						if !fired && point == cut {
							fired = true
							return cleanupFailure
						}
						return nil
					}
					if err := closeCopy(); !errors.Is(err, cleanupFailure) || !fired {
						t.Fatal("named physical cleanup cut not reached", err)
					}
					if _, err := os.Stat(bound.liquibaseProjection.root); err != nil {
						t.Error("failed cleanup lost its stable root locator", err)
					}
					bound.liquibaseProjection.job.owner.hook = nil
				}
				if err := closeCopy(); err != nil {
					t.Fatal("cleanup retry failed", err)
				}
				if err := closeCopy(); err != nil {
					t.Fatal("repeat cleanup was not idempotent", err)
				}
				if _, err := os.Lstat(bound.liquibaseProjection.root); !errors.Is(err, os.ErrNotExist) {
					t.Error("successful cleanup retained the disposable copy", err)
				}
			}
			if missingBlob {
				if err := os.Rename(heldBlob, blob); err != nil {
					t.Fatal(err)
				}
			}
			// Removing an owned obstacle or restoring the exact CAS object
			// permits a new disposable copy, never a recapture of live inputs.
			if variant == "allocation_blocked" || missingBlob {
				retry, closeRetry, err := m.bindContainerLiquibase(ctx, job.JobID, prepared)
				if closeRetry != nil {
					t.Cleanup(func() {
						if err := closeRetry(); err != nil {
							t.Error(err)
						}
					})
				}
				if err != nil || retry.liquibaseFingerprint == "" {
					t.Fatal("same admitted bytes did not recover after repairing the exact fault", err)
				}
			}
			after, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
			// A successful later binding may fill only execution_fingerprint.
			after.ExecutionFingerprint = lease.ExecutionFingerprint
			if err != nil || !found || !reflect.DeepEqual(after, lease) {
				t.Error("projection lifecycle changed/released source ownership", err)
			}
			afterManifest, err := m.containerLiquibase.Sources.ReadManifest(ref)
			if err != nil || !reflect.DeepEqual(afterManifest, manifest) {
				t.Error("projection lifecycle changed immutable manifest", err)
			}
			if data, err := os.ReadFile(blob); err != nil || string(data) != contents {
				t.Error("projection cleanup changed source bytes", err)
			}
			if data, err := os.ReadFile(sentinel); err != nil || string(data) != "keep other owner" {
				t.Error("projection cleanup changed unrelated owner", err)
			}
		})
	}
}
