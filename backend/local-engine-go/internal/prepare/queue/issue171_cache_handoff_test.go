package queue_test

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// Final authority starts with a one-change saved plan and its real suffix
// projection. No admitted task/history row is deleted to manufacture it.
func issue171FinalFirstLaunch(t *testing.T, p *planningDBFixture, target string) queue.LiquibaseSessionLaunch {
	t.Helper()
	image, state, source := "image", "state", p.clone.SourceImageID
	change := p.changes[0]
	tasks := []queue.TaskRecord{
		{JobID: p.attempt.JobID, TaskID: "plan", Position: 0, Type: "plan", Status: "succeeded"},
		{JobID: p.attempt.JobID, TaskID: "one", Position: 1, Type: "state_execute", Status: "queued", InputKind: &image, InputID: &source, OutputStateID: &target, TaskHash: &change.SQLHash, ChangesetID: &change.ID, ChangesetAuthor: &change.Author, ChangesetPath: &change.Path},
		{JobID: p.attempt.JobID, TaskID: "prepare-instance", Position: 2, Type: "prepare_instance", Status: "queued", InputKind: &state, InputID: &target},
	}
	handoffCheck(t, p.q.AppendPlanningSuffix(t.Context(), p.attempt.JobID, tasks))
	running := "running"
	handoffCheck(t, p.q.UpdateTask(t.Context(), p.attempt.JobID, "one", queue.TaskUpdate{Status: &running}))
	binding := queue.ExecutionBinding{Digest: pgDigest("9"), PrepareKind: "lb", CommandDigest: pgDigest("9"), InputManifestDigest: p.record.BundleManifestDigest, ExecutorImageDigest: p.record.ImageManifestDigest, TargetIdentityDigest: p.record.TargetIdentityDigest, PolicyRevision: "lb-container-v2", EffectScope: "unknown", AdapterBindingDigest: p.record.ExecutionFingerprint}
	handoffCheck(t, p.q.BindStep(t.Context(), p.attempt.JobID, "one", binding, mainPathJournalUTC))
	return queue.LiquibaseSessionLaunch{Session: queue.LiquibaseSessionRecord{SessionID: "retained-session", JobID: p.attempt.JobID, CloneID: p.clone.ID, SessionNo: 1, WorkerGeneration: 1, ExecutionFingerprint: p.record.ExecutionFingerprint, StartKind: image, StartID: source, StartPosition: 1, PlannedRunnerName: "sqlrs-lb-retained-session", RunnerConfigDigest: pgDigest("8"), CaptureHelperDigest: pgDigest("6"), ProtectedConfigRef: "retained-session-input", CreatedAt: mainPathJournalUTC}, Clone: p.clone, FirstTaskID: "one", ExecutionDigest: binding.Digest, HelperLeaseID: "retained-session-helper"}
}

// The immutable successor is bound before handoff; creating this launch does
// not create a runtime, clone row or session row.
func issue171SuffixLaunch(t *testing.T, f *issue174FailureFixture) queue.LiquibaseSessionLaunch {
	t.Helper()
	next := queue.LiquibaseSessionRecord{JobID: "planning-handoff", SessionID: "issue171-next-session", CloneID: "issue171-next-clone", SessionNo: 2, WorkerGeneration: 1, ExecutionFingerprint: pgDigest("a"), StartKind: "state", StartID: strings.Repeat("2", 64), StartPosition: 2, PlannedRunnerName: "sqlrs-lb-issue171-next", RunnerConfigDigest: pgDigest("7"), CaptureHelperDigest: pgDigest("6"), ProtectedConfigRef: "issue171-next-input", CreatedAt: issue174Later}
	clone := queue.ClonePlan{ID: next.CloneID, Ref: "jobs/planning-handoff/runtime_successor", PlannedRuntimeName: "sqlrs-db-issue171-next", Generation: 2, SourceKind: "state", SourceStateID: next.StartID}
	record, found, err := f.q.GetLiquibaseExecutionForJob(t.Context(), f.session.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("successor execution missing")
	}
	binding := queue.ExecutionBinding{Digest: pgDigest("9"), PrepareKind: "lb", CommandDigest: pgDigest("9"), InputManifestDigest: record.BundleManifestDigest, ExecutorImageDigest: record.ImageManifestDigest, TargetIdentityDigest: record.TargetIdentityDigest, PolicyRevision: "lb-container-v2", EffectScope: "unknown", AdapterBindingDigest: record.ExecutionFingerprint}
	handoffCheck(t, f.q.BindStep(t.Context(), f.session.JobID, "two", binding, mainPathJournalUTC))
	return queue.LiquibaseSessionLaunch{Session: next, Clone: clone, FirstTaskID: "two", ExecutionDigest: binding.Digest, HelperLeaseID: "issue171-next-helper"}
}

// B04/CS06 inject actual SQLite boundaries after physical retirement, retaining
// complete catalog/row comparisons and two independent reopens for every cut.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func TestIssue171B04CacheHandoff(t *testing.T) {
	for _, variant := range []string{"final", "suffix"} {
		t.Run(variant, func(t *testing.T) {
			f, dir := issue171CacheOwnerPlanFixture(t, variant == "final")
			var replacement *queue.LiquibaseSessionLaunch
			if variant == "suffix" {
				next := issue171SuffixLaunch(t, f)
				replacement = &next
			}
			f.retireOperation(t)
			probe := &issue174Absence{f: f.issue174DisposalFixture}
			handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC))
			handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, mainPathJournalUTC))
			before := mainPathJournalRows(t, f.peer)
			points := []durableSQLBoundary{
				{name: "control"}, {name: "begin-rejected", kind: "begin"},
				{name: "read-selection-unavailable", kind: "query", sql: "SELECT selection.job_id"},
				{name: "read-target-provenance-unavailable", kind: "query", sql: "JOIN liquibase_state_bindings lb ON lb.state_id=state.state_id"},
				{name: "read-stop-authority-unavailable", kind: "query", sql: "request.kind='termination_requested'"},
				{name: "read-clone-creation-unavailable", kind: "query", sql: "SELECT created_at FROM prepare_clones WHERE job_id="},
			}
			if replacement == nil {
				points = append(points, durableSQLBoundary{name: "read-no-suffix-unavailable", kind: "query", sql: "SELECT count(*) FROM prepare_tasks WHERE job_id=? AND type='state_execute'"})
			} else {
				points = append(points, durableSQLBoundary{name: "read-successor-binding-unavailable", kind: "query", sql: "WHERE t.job_id=? AND t.task_id=? AND t.type='state_execute' AND t.position=?"})
			}
			writes := []struct {
				name, sql string
				match     func([]driver.NamedValue) bool
			}{
				{"quiescence-evidence", "INSERT INTO prepare_attempt_evidence", issue171EvidenceKind("db_quiescence")},
				{"cache-superseded-evidence", "INSERT INTO prepare_attempt_evidence", issue171EvidenceKind("cache_superseded")},
				{"clone-quiescent", "UPDATE prepare_clones SET phase='quiescent'", nil},
				{"attempt-closed", "UPDATE prepare_step_attempts SET phase='closed'", nil},
				{"restore-created", "INSERT INTO prepare_liquibase_cache_restores", nil},
				{"restore-stopped", "UPDATE prepare_liquibase_cache_restores SET restore_phase='stopped'", nil},
				{"database-stopped", "UPDATE prepare_liquibase_sessions SET db_phase='stopped'", nil},
				{"restore-abandoned", "UPDATE prepare_liquibase_cache_restores SET restore_phase='abandoned'", nil},
				{"invocations-retired", "UPDATE prepare_liquibase_invocations SET retired_at=", nil},
				{"clone-released", "UPDATE prepare_clones SET phase='released'", nil},
				{"session-retired", "UPDATE prepare_liquibase_sessions SET runner_phase='retired'", nil},
				{"cached-task-succeeded", "UPDATE prepare_tasks SET status='succeeded'", nil},
				{"selection-transferred", "UPDATE prepare_liquibase_cache_selections SET transferred_at=", nil},
			}
			if replacement != nil {
				writes = append(writes, struct {
					name, sql string
					match     func([]driver.NamedValue) bool
				}{"successor-clone", "INSERT INTO prepare_clones", nil}, struct {
					name, sql string
					match     func([]driver.NamedValue) bool
				}{"successor-session", "INSERT INTO prepare_liquibase_sessions", nil}, struct {
					name, sql string
					match     func([]driver.NamedValue) bool
				}{"successor-helper-lease", "INSERT INTO prepare_artifact_leases", nil})
			}
			for _, write := range writes {
				points = append(points, durableSQLBoundary{name: write.name + "-write-rejected", kind: "exec", sql: write.sql, match: write.match}, durableSQLBoundary{name: write.name + "-written-before-error", kind: "exec-after", sql: write.sql, match: write.match})
			}
			points = append(points, durableSQLBoundary{name: "commit-rejected", kind: "commit-before"}, durableSQLBoundary{name: "committed-reply-lost", kind: "commit-after", reconcilesCommitReply: true}, durableSQLBoundary{name: "committed-reply-and-readback-lost", kind: "commit-after", next: &durableSQLBoundary{kind: "query", sql: "SELECT selection.job_id"}})
			for _, point := range points {
				t.Run(point.name, func(t *testing.T) {
					submit := func(q *queue.SQLiteStore) error {
						return q.CommitLiquibaseSessionCacheSupersession(t.Context(), f.session, f.invocation, strings.Repeat("2", 64), replacement, dir, "copy", probe, issue174Later)
					}
					operation := func(q *queue.SQLiteStore) error {
						err := submit(q)
						if point.next != nil && !errors.Is(err, queue.ErrLiquibaseCacheSelectionIndeterminate) {
							t.Fatal("unreadable committed handoff lost uncertainty", err)
						}
						return err
					}
					verify := func(q *queue.SQLiteStore, db *sql.DB) {
						h, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
						handoffCheck(t, err)
						if !found || h.Selection.TransferredAt == nil || *h.Selection.TransferredAt != issue174Later || h.Selection.TargetStateID != strings.Repeat("2", 64) || h.Selection.SelectedAt != mainPathJournalUTC || h.Release != nil {
							t.Fatal("handoff changed original choice/disposition/time")
						}
						issue171AssertOriginalHistory(t, h)
						if replacement == nil {
							if h.SuccessorSession != nil || h.SuccessorClone != nil || h.Selection.SuccessorSessionID != nil {
								t.Fatal("final handoff invented successor")
							}
						} else {
							want := replacement.Session
							want.RunnerPhase, want.DBPhase, want.CursorKind, want.CursorID, want.CursorPosition = "planned", "running", "state", want.StartID, want.StartPosition
							if h.SuccessorSession == nil || !reflect.DeepEqual(*h.SuccessorSession, want) || h.SuccessorClone == nil || !reflect.DeepEqual(*h.SuccessorClone, queue.LiquibaseFailureClone{Plan: replacement.Clone, Phase: "allocated"}) || h.SuccessorTaskID != "two" || h.SuccessorExecutionDigest != pgDigest("9") {
								t.Fatal("handoff successor differs from complete literal tuple")
							}
						}
						var cached int
						var status, finished string
						handoffCheck(t, db.QueryRow("SELECT status,cached,finished_at FROM prepare_tasks WHERE job_id='planning-handoff' AND task_id='one'").Scan(&status, &cached, &finished))
						if status != "succeeded" || cached != 1 || finished != issue174Later {
							t.Fatal("cached task separated from selection transfer")
						}
						after := mainPathJournalRows(t, db)
						for _, table := range []string{"managed_runtime_operations", "liquibase_execution_bindings", "liquibase_job_bindings", "prepare_execution_bindings", "prepare_step_bindings", "states", "prepare_state_bindings", "liquibase_state_bindings"} {
							if before[table] != after[table] {
								t.Fatal("handoff changed unrelated immutable authority", table)
							}
						}
					}
					checkDurableSQLBoundary(t, f.db, point, operation, submit, verify)
				})
			}
		})
	}
}

// Match the exact evidence kind in bound parameters, not its incidental ordinal.
func issue171EvidenceKind(kind string) func([]driver.NamedValue) bool {
	return func(args []driver.NamedValue) bool {
		for _, arg := range args {
			if arg.Value == kind {
				return true
			}
		}
		return false
	}
}
