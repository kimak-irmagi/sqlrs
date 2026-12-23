package prepare

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// A03 isolates selection protection from clone/cursor, ordinary instances and
// unfinished output pins. Only the donor uses the default normal workflow;
// the independent original invocation is admitted by real queue writers.
// This is metadata/readiness evidence, not native execution/absence evidence.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func issue171TestActiveSelectionOwner(t *testing.T) {
	t.Run("active-selection", func(t *testing.T) {
		m, _, job, db, _ := newIssue174FreshWorkflow(t)
		q := m.queue.(*queue.SQLiteStore)
		tasks, err := q.ListTasks(t.Context(), "issue174-workflow")
		if err != nil {
			t.Fatal(err)
		}
		var first queue.TaskRecord
		ordinal := 0
		for _, task := range tasks {
			if task.Type == "state_execute" {
				ordinal++
				if ordinal == 2 {
					first = task
					break
				}
			}
		}
		if first.OutputStateID == nil || first.InputKind == nil || first.InputID == nil || *first.InputKind != "state" {
			t.Fatal("normal donor lacks the retained leaf checkpoint")
		}
		target := *first.OutputStateID
		entry, found, err := m.store.GetState(t.Context(), target)
		if err != nil || !found || entry.RefCount != 0 {
			t.Fatal("ordinary instance masks selection", err, entry.RefCount)
		}
		record, found, err := q.GetLiquibaseExecutionForJob(t.Context(), "issue174-workflow")
		if err != nil || !found {
			t.Fatal(err)
		}
		if err := q.BindLiquibaseExecution(t.Context(), job, record); err != nil {
			t.Fatal(err)
		}
		running := "running"
		if err := q.UpdateJob(t.Context(), job, queue.JobUpdate{Status: &running}); err != nil {
			t.Fatal(err)
		}
		first.JobID, first.TaskID, first.Position, first.Status = job, "selected-step", 0, running
		first.Cached, first.StartedAt, first.FinishedAt = nil, nil, nil
		if err := q.ReplaceTasks(t.Context(), job, []queue.TaskRecord{first}); err != nil {
			t.Fatal(err)
		}
		var binding queue.ExecutionBinding
		var enforcement, adapter sql.NullString
		var partial int
		err = db.QueryRow(`SELECT b.execution_digest,b.prepare_kind,b.command_digest,b.input_manifest_digest,
b.executor_image_digest,b.target_identity_digest,b.policy_revision,b.effect_scope,b.enforcement_digest,b.adapter_binding_digest,b.partial_prefix_safe
FROM prepare_state_bindings s JOIN prepare_execution_bindings b USING(execution_digest) WHERE s.state_id=?`, target).Scan(&binding.Digest, &binding.PrepareKind, &binding.CommandDigest, &binding.InputManifestDigest, &binding.ExecutorImageDigest, &binding.TargetIdentityDigest, &binding.PolicyRevision, &binding.EffectScope, &enforcement, &adapter, &partial)
		if err != nil {
			t.Fatal(err)
		}
		binding.EnforcementDigest, binding.AdapterBindingDigest, binding.PartialPrefixSafe = enforcement.String, adapter.String, partial == 1
		const at = "2026-12-14T00:00:00Z"
		if err := q.BindStep(t.Context(), job, first.TaskID, binding, at); err != nil {
			t.Fatal(err)
		}
		s := queue.LiquibaseSessionRecord{JobID: job, SessionID: "issue171-selection-session", CloneID: "issue171-selection-clone", SessionNo: 1, WorkerGeneration: 1, ExecutionFingerprint: record.ExecutionFingerprint, StartKind: *first.InputKind, StartID: *first.InputID, StartPosition: 0, PlannedRunnerName: "sqlrs-lb-issue171-selection", RunnerConfigDigest: "sha256:" + strings.Repeat("8", 64), CaptureHelperDigest: "sha256:" + strings.Repeat("6", 64), ProtectedConfigRef: "issue171-selection-input", CreatedAt: at}
		clone := queue.ClonePlan{ID: s.CloneID, Ref: "jobs/" + job + "/runtime_selection", PlannedRuntimeName: "sqlrs-db-issue171-selection", Generation: 1, SourceKind: s.StartKind, SourceStateID: s.StartID}
		s, err = q.PlanLiquibaseSession(t.Context(), queue.LiquibaseSessionLaunch{Session: s, Clone: clone, FirstTaskID: first.TaskID, ExecutionDigest: binding.Digest, HelperLeaseID: "issue171-selection-helper"})
		if err != nil {
			t.Fatal(err)
		}
		if err := q.ActivateLiquibaseSessionClone(t.Context(), s, clone.PlannedRuntimeName, strings.Repeat("d", 64)); err != nil {
			t.Fatal(err)
		}
		if err := q.RequestLiquibaseSessionRunnerCreate(t.Context(), s); err != nil {
			t.Fatal(err)
		}
		s.RunnerID = strings.Repeat("e", 64)
		if err := q.AttachLiquibaseSessionRunner(t.Context(), s, s.RunnerID); err != nil {
			t.Fatal(err)
		}
		if err := q.RequestLiquibaseSessionRunnerStart(t.Context(), s); err != nil {
			t.Fatal(err)
		}
		if err := q.MarkLiquibaseSessionRunnerRunning(t.Context(), s); err != nil {
			t.Fatal(err)
		}
		s.RunnerPhase = "running"
		if _, err := q.RecordLiquibaseSessionReadiness(t.Context(), s, issue171OwnerReadiness{db: db, want: s}, at); err != nil {
			t.Fatal(err)
		}
		i, err := q.PlanLiquibaseSessionInvocation(t.Context(), s, first.TaskID, binding.Digest, queue.LiquibaseInvocationPlan{InvocationRef: "issue171-selected-child", StdoutRef: "issue171-selected-child-stdout", StderrRef: "issue171-selected-child-stderr", ManifestRef: "issue171-selected-child-manifest", ProtocolRevision: "lb-step-capture-v2", CreatedAt: at})
		if err != nil {
			t.Fatal(err)
		}
		if err := q.RequestLiquibaseSessionExec(t.Context(), s, i, at); err != nil {
			t.Fatal(err)
		}
		if err := q.RequestLiquibaseSessionRunnerStop(t.Context(), s); err != nil {
			t.Fatal(err)
		}
		if err := q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), s); err != nil {
			t.Fatal(err)
		}
		if err := q.MarkLiquibaseSessionRunnerStopped(t.Context(), s); err != nil {
			t.Fatal(err)
		}
		s.RunnerPhase = "stopped"
		if held, err := q.IsStatePinnedForPrepare(t.Context(), target); err != nil || held {
			t.Fatal("another prepare owner masks selection prerequisite", held, err)
		}
		dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, target)
		if err != nil {
			t.Fatal(err)
		}
		if err := statefs.VerifyPublishedMarker(dir, "copy"); err != nil {
			t.Fatal(err)
		}
		payload := filepath.Join(dir, "selected-owner-payload")
		if err := os.WriteFile(payload, []byte("independent selection"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := q.SelectLiquibaseCacheTarget(t.Context(), s, i, target, dir, "copy", at); err != nil {
			t.Fatal(err)
		}
		held, err := q.IsStatePinnedForPrepare(t.Context(), target)
		if err != nil || !held {
			t.Fatal("queue lost exact active selection", held, err)
		}
		held, err = store.PrepareProtectsState(t.Context(), m.store, target)
		if err != nil || !held {
			t.Fatal("deletion reader lost exact active selection", held, err)
		}
		if data, err := os.ReadFile(payload); err != nil || string(data) != "independent selection" {
			t.Fatal("pin read changed target bytes", err)
		}
	})
}

type issue171OwnerReadiness struct {
	db   *sql.DB
	want queue.LiquibaseSessionRecord
}

func (v issue171OwnerReadiness) VerifyLiquibaseSessionReady(ctx context.Context, s queue.LiquibaseSessionRecord) (string, int64, error) {
	if s != v.want {
		return "", 0, queue.ErrCommonAttempt
	}
	var count int
	if err := v.db.QueryRowContext(ctx, "SELECT count(*) FROM prepare_liquibase_sessions WHERE session_id=? AND runner_id=?", s.SessionID, s.RunnerID).Scan(&count); err != nil {
		return "", 0, err
	}
	if count != 1 {
		return "", 0, queue.ErrCommonAttempt
	}
	return "sha256:" + strings.Repeat("9", 64), 128, nil
}
