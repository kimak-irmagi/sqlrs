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

// TestLiquibaseSearchPathSavedRoots covers F8/F9's saved-root mutations from
// liquibase-search-path-tests.md §7. Root/source identifiers come from actual
// admission, never a guessed valid JSON shape. A missing admission prerequisite
// fails explicitly rather than crediting an unreached corruption boundary.
func TestLiquibaseSearchPathSavedRoots(t *testing.T) {
	ctx := context.Background()
	m, base, db, _, _ := managedExecutionFixture(t)
	if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	q := m.queue.(*queue.SQLiteStore)
	project := filepath.Join(m.stateStoreRoot, "saved-roots-source")
	if err := os.MkdirAll(filepath.Join(project, "db"), 0700); err != nil {
		t.Fatal(err)
	}
	const content = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="roots" author="sqlrs"><sql>select 1801;</sql></changeSet></databaseChangeLog>`
	for _, name := range []string{"db/master.xml", "outside.xml"} {
		if err := os.WriteFile(filepath.Join(project, filepath.FromSlash(name)), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	digest := "sha256:" + strings.Repeat("a", 64)
	resolver := &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "latest", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: digest, DigestRef: "liquibase/liquibase@" + digest}}
	runner := &bindingImageRuntime{inspection: engineRuntime.RunnerImageInspection{LiquibaseVersion: "5.0.4", JavaMajor: 21, PostgreSQLJars: []engineRuntime.RunnerJar{{Path: "/liquibase/internal/lib/postgresql.jar", Digest: "sha256:" + strings.Repeat("b", 64)}}}}
	m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: runner, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "saved-roots-bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "saved-roots-projections")}
	prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: []string{"update", "--changelog-file", filepath.Join(project, "db", "master.xml"), "--search-path", "db"}})
	if err != nil {
		t.Fatal(err)
	}
	prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
	job := queue.JobRecord{JobID: "saved-search-roots", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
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
		t.Fatal("actual admitted request unavailable", err)
	}
	lease, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
	if err != nil || !found {
		t.Fatal("actual source owner unavailable", err)
	}
	record, found, err := q.GetLiquibaseExecutionForJob(ctx, job.JobID)
	if err != nil || !found {
		t.Fatal("actual pinned execution unavailable", err)
	}
	if err := os.Rename(project, filepath.Join(m.stateStoreRoot, "retired-saved-roots-source")); err != nil {
		t.Fatal(err)
	}
	for _, damage := range []string{"control", "missing_source", "unknown_source", "root_traversal", "none_with_roots", "root_index_outside_array", "resource_outside_chosen_root"} {
		t.Run(damage, func(t *testing.T) {
			var document map[string]json.RawMessage
			if err := json.Unmarshal([]byte(*saved.RequestJSON), &document); err != nil {
				t.Fatal(err)
			}
			var snapshot map[string]json.RawMessage
			if err := json.Unmarshal(document["_sqlrs_container_admission"], &snapshot); err != nil {
				t.Fatal(err)
			}
			var binding map[string]json.RawMessage
			if err := json.Unmarshal(snapshot["search_binding"], &binding); err != nil {
				t.Fatal("named root mutation not reached: admission has no valid search_binding", err)
			}
			var roots []map[string]json.RawMessage
			if err := json.Unmarshal(binding["roots"], &roots); err != nil || len(roots) != 1 {
				t.Fatal("named mutation needs the actual admitted db root", err)
			}
			var source, rootPath string
			if err := json.Unmarshal(roots[0]["source"], &source); err != nil || source == "" {
				t.Fatal("actual admitted root source missing", err)
			}
			if err := json.Unmarshal(roots[0]["path"], &rootPath); err != nil || rootPath != "db" {
				t.Fatal("fixture did not capture source-relative db root", err)
			}
			var resources []map[string]json.RawMessage
			if err := json.Unmarshal(binding["resources"], &resources); err != nil || len(resources) != 1 {
				t.Fatal("actual admitted main resource missing", err)
			}
			switch damage {
			case "missing_source":
				delete(roots[0], "source")
			case "unknown_source":
				roots[0]["source"] = json.RawMessage(`"unadmitted-source"`)
			case "root_traversal":
				roots[0]["path"] = json.RawMessage(`"../outside"`)
			case "none_with_roots":
				binding["mode"] = json.RawMessage(`"explicit_none"`)
			case "root_index_outside_array":
				resources[0]["root_index"] = json.RawMessage(`1`)
			case "resource_outside_chosen_root":
				resources[0]["path"] = json.RawMessage(`"outside.xml"`)
			}
			binding["roots"], err = json.Marshal(roots)
			if err != nil {
				t.Fatal(err)
			}
			binding["resources"], err = json.Marshal(resources)
			if err != nil {
				t.Fatal(err)
			}
			snapshot["search_binding"], err = json.Marshal(binding)
			if err != nil {
				t.Fatal(err)
			}
			document["_sqlrs_container_admission"], err = json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			candidate := saved
			candidate.RequestJSON = strPtr(string(encoded))
			calls := resolver.calls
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
			if damage == "control" {
				if recoverErr != nil || recovered.liquibaseFingerprint != record.ExecutionFingerprint {
					t.Error("unchanged actual saved root did not recover", recoverErr)
				}
			} else if recoverErr == nil {
				t.Error("inconsistent saved source/root/resource accepted")
			}
			if resolver.calls != calls {
				t.Error("recovery resolved the mutable runner tag")
			}
			after, ok, err := q.GetJob(ctx, job.JobID)
			if err != nil || !ok || !reflect.DeepEqual(after, saved) {
				t.Error("saved admission changed", err)
			}
			afterLease, ok, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
			if err != nil || !ok || !reflect.DeepEqual(afterLease, lease) {
				t.Error("source owner changed", err)
			}
			afterRecord, ok, err := q.GetLiquibaseExecutionForJob(ctx, job.JobID)
			if err != nil || !ok || !reflect.DeepEqual(afterRecord, record) {
				t.Error("pinned execution changed", err)
			}
		})
	}
}
