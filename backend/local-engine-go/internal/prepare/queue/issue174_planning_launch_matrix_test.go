// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P01/P02/J01: admission and binding are real normal writers. The planning
// launch has not happened in this seed, so the matrix can refuse every reached
// reservation boundary without manufacturing a partially constructed history.
func newIssue174PlanningLaunch(t *testing.T) (*issue174MatrixSeed, queue.PlanningLaunch) {
	t.Helper()
	db, q, foreign, _ := mainPathSessionJournal(t)
	job, found, err := q.GetJob(t.Context(), foreign.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("source job missing")
	}
	record, found, err := q.GetLiquibaseExecutionForJob(t.Context(), foreign.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("source binding missing")
	}
	job.JobID, job.Status, job.StartedAt, job.Signature = "issue174-launch", "queued", nil, nil
	handoffCheck(t, q.AdmitLiquibaseJob(t.Context(), job, record.RequestedTag, record.BundleManifestDigest))
	handoffCheck(t, q.BindLiquibaseExecution(t.Context(), job.JobID, record))
	running := "running"
	handoffCheck(t, q.UpdateJob(t.Context(), job.JobID, queue.JobUpdate{Status: &running}))
	binding, err := queue.ProjectLiquibasePlanningBinding(record, `["updateSQL"]`, pgDigest("6"))
	handoffCheck(t, err)
	clone := queue.ClonePlan{ID: "issue174-preview", Ref: "jobs/issue174-launch/runtime", PlannedRuntimeName: "sqlrs-db-issue174-preview", Generation: 1, SourceKind: "image", SourceImageID: job.ResolvedImageID}
	capture := queue.PlanningCaptureNames{ProtectedInput: "issue174-input", Stdout: "issue174-stdout", Stderr: "issue174-stderr", Manifest: "issue174-manifest", HelperDigest: pgDigest("6"), ProtocolRevision: planningcodec.CaptureProtocolRevision}
	launch := queue.PlanningLaunch{BoundLaunch: queue.BoundLaunch{Attempt: queue.AttemptPlan{JobID: job.JobID, TaskID: "plan", CloneID: clone.ID, ExecutionDigest: binding.Digest, WorkerGeneration: 1, CreatedAt: mainPathJournalUTC}, Binding: binding, Clone: clone, Leases: []queue.ArtifactLease{{ID: "issue174-launch-helper", Kind: "capture_helper", Digest: pgDigest("6")}}}, Capture: capture}
	seed := &issue174MatrixSeed{f: &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, db, q, foreign)}, snapshot: filepath.Join(t.TempDir(), "before-launch.db")}
	_, err = db.ExecContext(t.Context(), "VACUUM INTO ?", seed.snapshot)
	handoffCheck(t, err)
	return seed, launch
}

func assertIssue174PlanningLaunch(t *testing.T, f *issue174FailureFixture, before map[string]string, launch queue.PlanningLaunch, a queue.AttemptRecord) {
	t.Helper()
	if a.AttemptPlan != launch.Attempt || a.AttemptNo != 1 || a.Phase != "planned" || a.PlannedExecutorName == "" || a.ExecutorID != "" || a.StartedAt != "" || a.Resolution != "" {
		t.Fatal("launch returned wrong reservation")
	}
	after := mainPathJournalRows(t, f.peer)
	allowed := map[string]bool{"prepare_tasks": true, "prepare_execution_bindings": true, "prepare_step_bindings": true, "prepare_clones": true, "prepare_artifact_leases": true, "prepare_planning_intents": true, "prepare_step_attempts": true, "prepare_planning_attempt_artifacts": true}
	for table, raw := range before {
		if !allowed[table] {
			if after[table] != raw {
				t.Fatal("launch changed unrelated history", table)
			}
			continue
		}
		// Every prior row, including the other running job and shared bindings,
		// remains byte-identical. Launch only appends its owned reservations.
		old, now := f.namedRows(t, table, raw), f.namedRows(t, table, after[table])
		for _, row := range old {
			found := false
			for _, current := range now {
				found = found || reflect.DeepEqual(row, current)
			}
			if !found {
				t.Fatal("launch rewrote preexisting owner", table)
			}
		}
		if len(now)-len(old) > 1 || len(now) < len(old) {
			t.Fatal("launch added unrelated reservations", table)
		}
	}
	for _, table := range []string{"prepare_tasks", "prepare_step_bindings", "prepare_clones", "prepare_artifact_leases", "prepare_planning_intents", "prepare_step_attempts", "prepare_planning_attempt_artifacts"} {
		if len(f.namedRows(t, table, after[table])) != len(f.namedRows(t, table, before[table]))+1 {
			t.Fatal("launch omitted atomic reservation", table)
		}
	}
	got, found, err := f.q.LoadPlanningAttempt(t.Context(), launch.Attempt.JobID, 1)
	handoffCheck(t, err)
	if !found || got.Attempt != a || got.Clone != launch.Clone || got.Binding != launch.Binding || got.Capture != launch.Capture || got.ClonePhase != "allocated" || got.CloneRuntimeID != "" || got.OutputComplete || got.PlanSaved || got.DecisionSaved {
		t.Fatal("launch did not persist its exact complete identity")
	}
}

func TestIssue174PlanningLaunchMatrix(t *testing.T) {
	seed, launch := newIssue174PlanningLaunch(t)
	f, c := seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	c.record = true
	a, err := f.q.PlanBoundPlanningAttempt(t.Context(), launch)
	handoffCheck(t, err)
	c.record = false
	assertIssue174PlanningLaunch(t, f, before, launch, a)
	for index, read := range c.reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%02d/stream_%t", index+1, stream), func(t *testing.T) {
				f, c := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				c.record, c.failAt, c.stream = true, index+1, stream
				got, err := f.q.PlanBoundPlanningAttempt(t.Context(), launch)
				c.record = false
				if err == nil || !reflect.DeepEqual(got, queue.AttemptRecord{}) || c.hits != 1 || len(c.reads) != index+1 || c.reads[index] != read {
					t.Fatal("unreadable authority admitted launch", err, c.hits)
				}
				f.unchanged(t, before)
			})
		}
	}
	for index, write := range c.writes {
		t.Run(fmt.Sprintf("statement_%02d", index+1), func(t *testing.T) {
			f, c := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			c.record, c.abortAt = true, index+1
			got, err := f.q.PlanBoundPlanningAttempt(t.Context(), launch)
			c.record = false
			if err == nil || !reflect.DeepEqual(got, queue.AttemptRecord{}) || c.hits != 1 || len(c.writes) != index+1 || c.writes[index].query != write.query {
				t.Fatal("ABORT returned a partial launch", err, c.hits)
			}
			f.unchanged(t, before)
		})
	}
	t.Run("committed-lost-reply", func(t *testing.T) {
		f, c := seed.copy(t)
		before := mainPathJournalRows(t, f.peer)
		c.record, c.armOnWrite = true, true
		got, err := f.q.PlanBoundPlanningAttempt(t.Context(), launch)
		c.record = false
		if err == nil || !reflect.DeepEqual(got, queue.AttemptRecord{}) || c.commits != 1 {
			t.Fatal("lost reply granted execution authority", err, c.commits)
		}
		assertIssue174PlanningLaunch(t, f, before, launch, a)
	})
}
