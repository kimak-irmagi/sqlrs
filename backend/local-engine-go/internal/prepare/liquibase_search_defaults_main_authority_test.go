package prepare

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// TestLiquibaseSearchPathDefaultsMainCapturedAuthority checks SP11/SP17 at the
// new defaults-main route: structurally valid saved metadata cannot replace
// captured properties as authority for the selected resource or operand kind.
func TestLiquibaseSearchPathDefaultsMainCapturedAuthority(t *testing.T) {
	for _, variant := range []string{"missing_property", "different_resource", "relative_as_absolute", "absolute_as_relative"} {
		t.Run(variant, func(t *testing.T) {
			ctx := context.Background()
			m, base, _, _, _ := managedExecutionFixture(t)
			q := m.queue.(*queue.SQLiteStore)
			project := filepath.Join(t.TempDir(), "project")
			if err := os.MkdirAll(filepath.Join(project, "db"), 0700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"master.xml", "other.xml"} {
				writeTempFile(t, filepath.Join(project, "db", name), "<databaseChangeLog/>")
			}
			properties := "searchPath=db\n"
			args := []string{"update"}
			if variant == "missing_property" {
				args = append(args, "--changelog-file", "master.xml")
			} else if variant == "absolute_as_relative" {
				properties += "changelogFile=" + filepath.ToSlash(filepath.Join(project, "db", "master.xml")) + "\n"
			} else {
				properties += "changelogFile=master.xml\n"
			}
			writeTempFile(t, filepath.Join(project, "liquibase.properties"), properties)
			resolver := &bindingImageResolver{}
			runner := &bindingImageRuntime{}
			m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: runner, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "copies")}
			prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: args})
			if err != nil {
				t.Fatal(err)
			}
			prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
			job := queue.JobRecord{JobID: "defaults-main-authority", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: "2026-12-06T00:00:00Z"}
			if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
				t.Fatal(err)
			}
			saved, found, err := q.GetJob(ctx, job.JobID)
			if err != nil || !found || saved.RequestJSON == nil {
				t.Fatal("missing admitted request", err)
			}
			lease, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
			if err != nil || !found {
				t.Fatal("missing source binding", err)
			}
			var document map[string]any
			if err := json.Unmarshal([]byte(*saved.RequestJSON), &document); err != nil {
				t.Fatal(err)
			}
			snapshot := document["_sqlrs_container_admission"].(map[string]any)
			binding := snapshot["search_binding"].(map[string]any)
			resource := binding["resources"].([]any)[0].(map[string]any)
			switch variant {
			case "missing_property":
				document["liquibase_args"] = []string{"update"}
			case "different_resource":
				resource["resource_name"], resource["path"] = "other.xml", "db/other.xml"
				for i, arg := range snapshot["normalized_args"].([]any) {
					if arg == "master.xml" {
						snapshot["normalized_args"].([]any)[i] = "other.xml"
					}
				}
			case "relative_as_absolute":
				resource["operand_kind"] = "absolute_coordinate"
			case "absolute_as_relative":
				resource["operand_kind"] = "relative_resource"
			}
			raw, err := json.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			candidate := saved
			candidate.RequestJSON = strPtr(string(raw))
			if err := os.Rename(project, project+"-retired"); err != nil {
				t.Fatal(err)
			}
			restored, err := m.prepareFromJob(candidate)
			if err != nil {
				t.Fatal("mutation must reach captured-byte verification", err)
			}
			_, closeCopy, bindErr := m.bindContainerLiquibase(ctx, job.JobID, restored)
			if closeCopy != nil {
				t.Cleanup(func() {
					if err := closeCopy(); err != nil {
						t.Error(err)
					}
				})
			}
			if bindErr == nil || resolver.calls != 0 || runner.ensures != 0 {
				t.Fatal("unverified defaults main reached image binding", bindErr, resolver.calls, runner.ensures)
			}
			if _, found, err := q.GetLiquibaseExecutionForJob(ctx, job.JobID); err != nil || found {
				t.Fatal("invalid resource invented an execution", err)
			}
			after, found, err := q.GetJob(ctx, job.JobID)
			if err != nil || !found || after.RequestJSON == nil || *after.RequestJSON != *saved.RequestJSON {
				t.Fatal("refusal changed the saved declaration", err)
			}
			afterLease, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
			if err != nil || !found || !reflect.DeepEqual(afterLease, lease) {
				t.Fatal("refusal changed admitted source ownership", err)
			}
		})
	}
}
