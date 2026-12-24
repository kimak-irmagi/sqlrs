package prepare

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
	storeSQLite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// A03 isolates real planning-clone source owners from terminal donor history:
// the normal cold/partial-cache fixture supplies sealed published prefix bytes,
// and the normal planning admission writer acquires each source reference.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func issue171TestIndependentSourceOwners(t *testing.T) {
	for _, variant := range []string{"clone-source", "overlapping-owners", "unreadable-owner"} {
		t.Run(variant, func(t *testing.T) {
			m, p, job, db, _ := newIssue174FreshWorkflow(t)
			q := m.queue.(*queue.SQLiteStore)
			var source string
			if err := db.QueryRow(`SELECT state.state_id FROM states state
WHERE state.prepare_kind='lb' AND NOT EXISTS(SELECT 1 FROM states child WHERE child.parent_state_id=state.state_id)`).Scan(&source); err != nil {
				t.Fatal(err)
			}
			entry, found, err := m.store.GetState(t.Context(), source)
			if err != nil || !found || entry.RefCount != 0 {
				t.Fatal("normal independent prefix prerequisite", err, entry.RefCount)
			}
			count := 1
			if variant == "overlapping-owners" {
				count = 2
			}
			for owner := 0; owner < count; owner++ {
				current := job
				if owner == 1 {
					current = job + "-other"
					admitIssue174WorkflowAgain(t, m, p, current, "prepare")
				}
				record, found, err := q.GetLiquibaseExecutionForJob(t.Context(), "issue174-workflow")
				if err != nil || !found {
					t.Fatal("normal donor execution missing", err)
				}
				// The new job is admitted but has not entered the worker yet.
				// Bind its identical retained execution with the real writer.
				if err := q.BindLiquibaseExecution(t.Context(), current, record); err != nil {
					t.Fatal(err)
				}
				running := "running"
				if err := q.UpdateJob(t.Context(), current, queue.JobUpdate{Status: &running}); err != nil {
					t.Fatal(err)
				}
				helper := "sha256:6666666666666666666666666666666666666666666666666666666666666666"
				binding, err := queue.ProjectLiquibasePlanningBinding(record, `["updateSQL"]`, helper)
				if err != nil {
					t.Fatal(err)
				}
				ref := "jobs/" + current + "/runtime_source_owner"
				clone := queue.ClonePlan{ID: current + "-preview", Ref: ref, PlannedRuntimeName: "sqlrs-db-" + current, Generation: 1, SourceKind: "state", SourceStateID: source}
				_, err = q.PlanBoundPlanningAttempt(t.Context(), queue.PlanningLaunch{BoundLaunch: queue.BoundLaunch{
					Attempt: queue.AttemptPlan{JobID: current, TaskID: "plan", CloneID: clone.ID, ExecutionDigest: binding.Digest, WorkerGeneration: 1, CreatedAt: "2026-12-14T00:00:00Z"},
					Binding: binding, Clone: clone, Leases: []queue.ArtifactLease{{ID: current + "-helper", Kind: "capture_helper", Digest: helper}},
				}, Capture: queue.PlanningCaptureNames{ProtectedInput: current + "-input", Stdout: current + "-stdout", Stderr: current + "-stderr", Manifest: current + "-manifest", HelperDigest: helper, ProtocolRevision: planningcodec.CaptureProtocolRevision}})
				if err != nil {
					t.Fatal("real source admission failed", err)
				}
			}
			var pins, clones int
			if err := db.QueryRow(`SELECT count(*) FROM prepare_tasks t JOIN prepare_jobs j USING(job_id)
WHERE t.type='state_execute' AND t.status='succeeded' AND t.output_state_id=?
AND j.status IN ('queued','running','recovery_required') AND j.purpose='prepare' AND j.plan_only=0`, source).Scan(&pins); err != nil || pins != 0 {
				t.Fatal("task owner masks independent source", pins, err)
			}
			if err := db.QueryRow("SELECT count(*) FROM prepare_clones WHERE source_state_id=? AND phase<>'released'", source).Scan(&clones); err != nil || clones != count {
				t.Fatal("literal source owner count", clones, err)
			}
			dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, source)
			if err != nil {
				t.Fatal(err)
			}
			if err := statefs.VerifyPublishedMarker(dir, "copy"); err != nil {
				t.Fatal(err)
			}
			payload := filepath.Join(dir, "independent-owner-payload")
			if err := os.WriteFile(payload, []byte("retained source"), 0600); err != nil {
				t.Fatal(err)
			}
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			held, err := store.PrepareProtectsState(t.Context(), m.store, source)
			if err != nil || !held {
				t.Fatal("deletion reader lost independent clone source", held, err)
			}
			held, err = q.IsStatePinnedForPrepare(t.Context(), source)
			if err != nil || !held {
				t.Fatal("queue reader lost independent clone source", held, err)
			}
			if variant == "unreadable-owner" {
				brokenDB := issue174ManagerPeer(t, db)
				brokenQueue, err := queue.New(brokenDB)
				if err != nil {
					t.Fatal(err)
				}
				brokenStore, err := storeSQLite.New(brokenDB)
				if err != nil {
					t.Fatal(err)
				}
				if err := brokenDB.Close(); err != nil {
					t.Fatal(err)
				}
				if held, err := brokenQueue.IsStatePinnedForPrepare(t.Context(), source); err == nil || held {
					t.Fatal("unreadable source granted queue absence", held, err)
				}
				if held, err := brokenStore.StateProtectedByPrepare(t.Context(), source); err == nil || held {
					t.Fatal("unreadable source granted deletion absence", held, err)
				}
			}
			if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
				t.Fatal("owner read changed source journal")
			}
			if data, err := os.ReadFile(payload); err != nil || string(data) != "retained source" {
				t.Fatal("owner read changed payload", err)
			}
			if err := statefs.VerifyPublishedMarker(dir, "copy"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
