package prepare

import (
	"context"
	"database/sql/driver"
	"encoding/json"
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
)

// TestLiquibaseSearchPathAdmissionReplyLoss covers caller-side F3/F4/F5 in
// liquibase-search-path-tests.md §7. SQLite really commits before its response
// is lost; a separate named request/binding read can then fail. No worker is
// launched by this admission-only boundary, and no fake successful rows exist.
func TestLiquibaseSearchPathAdmissionReplyLoss(t *testing.T) {
	for _, cut := range []string{"control", "commit_rejected", "committed_reply_lost", "committed_reply_and_read_lost"} {
		t.Run(cut, func(t *testing.T) {
			ctx := context.Background()
			m, base, db, _, _ := managedExecutionFixture(t)
			if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
				t.Fatal(err)
			}
			truth := m.queue.(*queue.SQLiteStore)
			project := filepath.Join(m.stateStoreRoot, "admission-source")
			if err := os.MkdirAll(project, 0700); err != nil {
				t.Fatal(err)
			}
			const content = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="admission" author="sqlrs"><sql>select 1501;</sql></changeSet></databaseChangeLog>`
			if err := os.WriteFile(filepath.Join(project, "master.xml"), []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "admission-bundles")}}
			prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: []string{"update", "--changelog-file", filepath.Join(project, "master.xml")}})
			if err != nil {
				t.Fatal(err)
			}
			job := queue.JobRecord{JobID: "admission-reply", PrepareKind: "lb", Status: "queued", Purpose: "prepare", SnapshotMode: "always", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
			fault := &publicationBoundaryFault{kind: "commit-after"}
			if cut == "commit_rejected" {
				fault.kind = "commit-before"
			}
			if cut == "committed_reply_and_read_lost" {
				fault.next = &publicationBoundaryFault{enabled: true, kind: "query", match: func(query string, _ []driver.NamedValue) bool {
					return strings.Contains(query, "FROM prepare_jobs") || strings.Contains(query, "FROM liquibase_job_bindings")
				}}
			}
			writerDB := openPublicationBoundaryStore(filepath.Join(m.stateStoreRoot, "state.db"), fault)
			t.Cleanup(func() { _ = writerDB.Close() })
			writer, err := queue.New(writerDB)
			if err != nil {
				t.Fatal(err)
			}
			m.queue = writer
			fault.enabled = cut != "control"
			admitErr := m.admitContainerLiquibase(ctx, job, prepared)
			fault.enabled = false
			if cut != "control" && !fault.fired {
				t.Fatal("named commit boundary not reached")
			}
			if cut == "control" || cut == "committed_reply_lost" {
				if admitErr != nil {
					t.Errorf("complete admission with readable authoritative state not accepted: %v", admitErr)
				}
			} else if admitErr == nil {
				t.Error("rejected/unresolved admission reported success")
			}
			if cut == "commit_rejected" && !errors.Is(admitErr, errPublicationBoundary) {
				t.Error("primary commit failure lost", admitErr)
			}
			if fault.next != nil && !fault.next.fired {
				t.Error("authoritative read after committed reply loss was not attempted")
			}
			saved, found, err := truth.GetJob(ctx, job.JobID)
			if err != nil {
				t.Fatal(err)
			}
			committed := cut != "commit_rejected"
			if found != committed {
				t.Fatalf("wrong real commit outcome: found=%t expected=%t", found, committed)
			}
			binding, bound, err := truth.GetLiquibaseJobBinding(ctx, job.JobID)
			if err != nil || bound != committed {
				t.Fatal("job/source binding split", bound, err)
			}
			var jobs, leases, tasks, attempts int
			if err := db.QueryRow(`SELECT
(SELECT count(*) FROM prepare_jobs WHERE job_id=?),
(SELECT count(*) FROM prepare_artifact_leases WHERE owner_kind='job' AND owner_id=? AND artifact_kind='bundle'),
(SELECT count(*) FROM prepare_tasks WHERE job_id=?),
(SELECT count(*) FROM prepare_step_attempts WHERE job_id=?)`, job.JobID, job.JobID, job.JobID, job.JobID).Scan(&jobs, &leases, &tasks, &attempts); err != nil {
				t.Fatal(err)
			}
			want := 0
			if committed {
				want = 1
			}
			if jobs != want || leases != want || tasks != 0 || attempts != 0 {
				t.Error("partial/duplicate admission or execution intent", jobs, leases, tasks, attempts)
			}
			if !committed {
				return
			}
			if saved.RequestJSON == nil || saved.Signature != nil || binding.ExecutionFingerprint != "" || binding.RequestedTag != "latest" {
				t.Fatal("committed request incomplete or execution fabricated")
			}
			var document struct {
				Container struct {
					Args []string `json:"normalized_args"`
				} `json:"_sqlrs_container_admission"`
			}
			if err := json.Unmarshal([]byte(*saved.RequestJSON), &document); err != nil || !reflect.DeepEqual(document.Container.Args, prepared.normalizedArgs) {
				t.Fatal("saved argument snapshot lost/changed", err)
			}
			ref := inputbundle.BundleRef{ManifestDigest: binding.BundleManifestDigest}
			manifest, err := m.containerLiquibase.Sources.ReadManifest(ref)
			if err != nil || len(manifest.Files) == 0 {
				t.Fatal("committed source bundle lost", err)
			}
			// This later authoritative read is deliberately outside the fault:
			// unknown caller outcome must not destroy committed recovery inputs.
			after, stillFound, err := truth.GetJob(ctx, job.JobID)
			if err != nil || !stillFound || !reflect.DeepEqual(saved, after) {
				t.Error("later read changed/lost the same stable admission", err)
			}
		})
	}
}
