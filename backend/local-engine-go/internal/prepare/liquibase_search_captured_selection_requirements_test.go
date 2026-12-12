package prepare

import (
	"context"
	"encoding/json"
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

// TestLiquibaseSearchPathCapturedSelection covers SP11/SP17's independent
// captured-defaults/declaration check. It must not resolve a runner, borrow an
// execution, or reread the removed original source to reinterpret a binding.
func TestLiquibaseSearchPathCapturedSelection(t *testing.T) {
	for _, variant := range []string{"control", "defaults_changed", "declared_search_changed"} {
		t.Run(variant, func(t *testing.T) {
			ctx := context.Background()
			m, base, db, _, _ := managedExecutionFixture(t)
			if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
				t.Fatal(err)
			}
			q := m.queue.(*queue.SQLiteStore)
			project := filepath.Join(m.stateStoreRoot, "source")
			for _, dir := range []string{"db", "shared"} {
				if err := os.MkdirAll(filepath.Join(project, dir), 0700); err != nil {
					t.Fatal(err)
				}
				writeTempFile(t, filepath.Join(project, dir, "master.xml"), "<databaseChangeLog/>")
			}
			defaults := filepath.Join(project, "liquibase.properties")
			writeTempFile(t, defaults, "searchPath=db\n")
			digest := "sha256:" + strings.Repeat("a", 64)
			resolver := &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "latest", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: digest, DigestRef: "liquibase/liquibase@" + digest}}
			rt := &bindingImageRuntime{inspection: engineRuntime.RunnerImageInspection{LiquibaseVersion: "5.0.4", JavaMajor: 21, PostgreSQLJars: []engineRuntime.RunnerJar{{Path: "/liquibase/internal/lib/postgresql.jar", Digest: "sha256:" + strings.Repeat("b", 64)}}}}
			m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: rt, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "copies")}
			prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: []string{"update", "--changelog-file", "master.xml"}})
			if err != nil {
				t.Fatal(err)
			}
			prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
			if variant == "defaults_changed" {
				writeTempFile(t, defaults, "searchPath=shared\n")
			}
			job := queue.JobRecord{JobID: "captured-selection", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
			if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
				t.Fatal(err)
			}
			saved, found, err := q.GetJob(ctx, job.JobID)
			if err != nil || !found || saved.RequestJSON == nil {
				t.Fatal("admitted request unavailable", err)
			}
			candidate := saved
			if variant == "declared_search_changed" {
				var document map[string]json.RawMessage
				if err := json.Unmarshal([]byte(*saved.RequestJSON), &document); err != nil {
					t.Fatal(err)
				}
				document["liquibase_args"] = json.RawMessage(`["update","--changelog-file","master.xml","--search-path","shared"]`)
				raw, err := json.Marshal(document)
				if err != nil {
					t.Fatal(err)
				}
				candidate.RequestJSON = strPtr(string(raw))
			}
			if err := os.Rename(project, filepath.Join(m.stateStoreRoot, "retired-source")); err != nil {
				t.Fatal(err)
			}
			recovered, err := m.prepareFromJob(candidate)
			if err == nil {
				var closeCopy func() error
				_, closeCopy, err = m.bindContainerLiquibase(ctx, job.JobID, recovered)
				if closeCopy != nil {
					t.Cleanup(func() {
						if err := closeCopy(); err != nil {
							t.Error(err)
						}
					})
				}
			}
			if variant == "control" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil {
				t.Error("inconsistent captured selection accepted")
			}
			if resolver.calls != 0 {
				t.Error("runner tag resolved before captured selection verification")
			}
			if _, found, readErr := q.GetLiquibaseExecutionForJob(ctx, job.JobID); readErr != nil || found {
				t.Error("invalid selection bound an execution", readErr)
			}
			after, found, readErr := q.GetJob(ctx, job.JobID)
			if readErr != nil || !found || after.RequestJSON == nil || *after.RequestJSON != *saved.RequestJSON {
				t.Error("verification changed saved request", readErr)
			}
		})
	}
}
