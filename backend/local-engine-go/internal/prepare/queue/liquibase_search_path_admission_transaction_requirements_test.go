package queue_test

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// TestLiquibaseSearchPathAdmissionTransaction covers the storage portion of
// SP15/F1-F4 in liquibase-search-path-tests.md. The real transaction must keep
// the request (including its search marker/binding), bundle selector and lease
// indivisible. Publication/semantic validation and caller-side reconciliation
// are separate boundaries; this test does not manufacture those guarantees.
func TestLiquibaseSearchPathAdmissionTransaction(t *testing.T) {
	ctx := context.Background()
	source, selected := searchAdmissionCurrentStore(t)
	const request = `{"prepare_kind":"lb","image_id":"postgres:17","liquibase_version":"latest","work_dir":"/project","liquibase_args":["update","--changelog-file","master.xml"],"_sqlrs_container_admission":{"search_semantics_revision":1,"search_binding":{"mode":"inherit","roots":[],"resources":[{"operand_kind":"relative_resource","resource_name":"master.xml","path":"master.xml"}]},"normalized_args":["update","--changelog-file","master.xml"],"container_work_dir":"/sqlrs/view/project","mounts":["/sqlrs/view/project"]}}`
	requestValue := request
	job := queue.JobRecord{JobID: "search-admission", PrepareKind: "lb", Status: "queued", Purpose: "prepare", SnapshotMode: "always", ImageID: "postgres:17", CreatedAt: "2026-10-28T01:00:00Z", ResolvedImageID: "sha256:" + strings.Repeat("a", 64), LineageRef: selected.LineageRef, IdentityDigest: selected.IdentityDigest, RequestJSON: &requestValue}
	bundle := "sha256:" + strings.Repeat("f", 64)
	for _, cut := range []durableSQLBoundary{
		{name: "control"},
		{name: "F1_begin", kind: "begin"},
		{name: "F1_before_job", kind: "exec", sql: "INSERT INTO prepare_jobs"},
		{name: "F2_after_job", kind: "exec-after", sql: "INSERT INTO prepare_jobs"},
		{name: "F2_before_bundle_binding", kind: "exec", sql: "INSERT INTO liquibase_job_bindings"},
		{name: "F2_after_bundle_binding", kind: "exec-after", sql: "INSERT INTO liquibase_job_bindings"},
		{name: "F2_before_source_lease", kind: "exec", sql: "INSERT INTO prepare_artifact_leases"},
		{name: "F2_after_source_lease", kind: "exec-after", sql: "INSERT INTO prepare_artifact_leases"},
		{name: "F3_commit_rejected", kind: "commit-before"},
		{name: "F4_committed_reply_lost", kind: "commit-after"},
	} {
		t.Run(cut.name, func(t *testing.T) {
			operation := func(q *queue.SQLiteStore) error { return q.AdmitLiquibaseJob(ctx, job, "latest", bundle) }
			// An authoritative read by stable ID distinguishes rollback from
			// reply loss. Never reinsert a job already committed by the cut.
			converge := func(q *queue.SQLiteStore) error {
				_, found, err := q.GetJob(ctx, job.JobID)
				if err != nil || found {
					return err
				}
				return operation(q)
			}
			checkDurableSQLBoundary(t, source, cut, operation, converge, func(q *queue.SQLiteStore, db *sql.DB) {
				saved, found, err := q.GetJob(ctx, job.JobID)
				// The current base reader deliberately excludes component-only
				// fields. Read the actual saved purpose through its owner;
				// never fill it from the expected job (E14).
				view, viewErr := q.LoadContainerJobView(ctx, job.JobID)
				if viewErr != nil || view.Explanation != nil || view.LiquibaseImageDigest != "" {
					t.Fatal("admitted component view missing or execution invented", viewErr)
				}
				saved.Purpose = view.Purpose
				if err != nil || !found || !reflect.DeepEqual(saved, job) {
					t.Fatalf("exact admitted request split or changed: found=%t err=%v saved=%+v", found, err, saved)
				}
				binding, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
				if err != nil || !found || binding.RequestedTag != "latest" || binding.BundleManifestDigest != bundle || binding.ExecutionFingerprint != "" {
					t.Fatal("source selector missing/changed or execution invented", found, err)
				}
				var jobs, bindings, leases, executions, tasks, attempts int
				err = db.QueryRow(`SELECT
(SELECT count(*) FROM prepare_jobs WHERE job_id=?),
(SELECT count(*) FROM liquibase_job_bindings WHERE job_id=?),
(SELECT count(*) FROM prepare_artifact_leases WHERE owner_kind='job' AND owner_id=? AND artifact_kind='bundle' AND artifact_digest=?),
(SELECT count(*) FROM liquibase_execution_bindings),
(SELECT count(*) FROM prepare_tasks WHERE job_id=?),
(SELECT count(*) FROM prepare_step_attempts WHERE job_id=?)`, job.JobID, job.JobID, job.JobID, bundle, job.JobID, job.JobID).Scan(&jobs, &bindings, &leases, &executions, &tasks, &attempts)
				if err != nil || jobs != 1 || bindings != 1 || leases != 1 || executions != 0 || tasks != 0 || attempts != 0 {
					t.Fatal("partial/duplicate admission or invented execution", jobs, bindings, leases, executions, tasks, attempts, err)
				}
				var leaseID, created string
				if err := db.QueryRow(`SELECT lease_id,created_at FROM prepare_artifact_leases WHERE owner_kind='job' AND owner_id=?`, job.JobID).Scan(&leaseID, &created); err != nil || leaseID != job.JobID+":bundle" || created != job.CreatedAt {
					t.Fatal("exact stable source ownership lost", leaseID, created, err)
				}
			})
		})
	}
}
