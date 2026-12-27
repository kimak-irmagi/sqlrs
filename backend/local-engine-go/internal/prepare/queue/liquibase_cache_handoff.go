package queue

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/sqlrs/engine-local/internal/statefs"
)

// cacheHandoffBasis is a transient comparison witness, not cleanup permission.
// Durable selection/private disposal remain authoritative across a lost reply.
type cacheHandoffBasis struct {
	selection       LiquibaseCacheSelection
	clone           ClonePlan
	phase, database string
	cloneCreatedAt  string
	capture         privateFailureCaptureState
	committed       bool
}

// CommitLiquibaseSessionCacheSupersession transfers the exact committed choice
// after physical retirement. The caller retains job/session ownership and uses
// the shared eviction fence for final local validation/commit. The verifier must
// carry exact absence observations obtained outside that fence; it may not run
// Docker, remove files or acquire application locks here. It runs outside SQL.
// A committed retry needs neither target bytes nor a new absence observation.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func (s *SQLiteStore) CommitLiquibaseSessionCacheSupersession(ctx context.Context, session LiquibaseSessionRecord,
	i LiquibaseInvocationRecord, stateID string, replacement *LiquibaseSessionLaunch, sourceDir, kind string,
	verifier LiquibaseSessionAbsenceVerifier, at string) error {
	if s == nil || s.db == nil || !validFinalizationUTC(at) || stateID == "" || i.SessionID != session.SessionID ||
		i.Attempt.JobID != session.JobID || i.Attempt.CloneID != session.CloneID || i.Attempt.WorkerGeneration != session.WorkerGeneration {
		return ErrCommonAttempt
	}
	before, err := withFinalization(ctx, s, func(f *finalizationConnection) (cacheHandoffBasis, error) {
		return readCacheHandoffBasis(ctx, f.tx, session, i, stateID, replacement, sourceDir, kind)
	})
	if err != nil {
		return cacheHandoffError(err)
	}
	if before.committed {
		return nil
	}
	if verifier == nil {
		return ErrCommonAttempt
	}
	if err := verifier.VerifyReleasedLiquibaseSession(ctx, session, before.clone, before.database); err != nil {
		return err
	}
	_, err = withFinalization(ctx, s, func(f *finalizationConnection) (struct{}, error) {
		tx := f.tx
		actual, err := readCacheHandoffBasis(ctx, tx, session, i, stateID, replacement, sourceDir, kind)
		if err != nil {
			return struct{}{}, err
		}
		if actual.committed {
			return struct{}{}, nil
		}
		if !reflect.DeepEqual(actual, before) {
			return struct{}{}, ErrCommonAttempt
		}
		quiet, err := appendSessionEvidenceTx(ctx, tx, i.Attempt, "db_quiescence", map[string]any{
			"session_id": session.SessionID, "runtime_name": actual.clone.PlannedRuntimeName, "runtime_id": actual.database, "runtime_absent": 1}, at)
		if err != nil {
			return struct{}{}, err
		}
		if _, err := appendSessionEvidenceTx(ctx, tx, i.Attempt, "cache_superseded", map[string]any{
			"session_id": session.SessionID, "runner_id": session.RunnerID, "cached_state_id": stateID, "quiescence_id": quiet}, at); err != nil {
			return struct{}{}, err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE prepare_clones SET phase='quiescent' WHERE clone_id=? AND phase='active'", session.CloneID); err != nil {
			return struct{}{}, err
		}
		changed, err := tx.ExecContext(ctx, `UPDATE prepare_step_attempts SET phase='closed',resolution='discarded_clone'
WHERE job_id=? AND task_id=? AND attempt_no=? AND clone_id=? AND execution_digest=? AND worker_generation=?
AND executor_kind='session_exec' AND resolution IS NULL`, session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo, session.CloneID, i.Attempt.ExecutionDigest, session.WorkerGeneration)
		if err != nil {
			return struct{}{}, err
		}
		if oneRowChanged(changed) != nil {
			return struct{}{}, ErrCommonAttempt
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO prepare_liquibase_cache_restores(job_id,task_id,session_id,state_id,restore_phase,requested_at)
VALUES(?,?,?,?,'requested',?)`, session.JobID, i.Attempt.TaskID, session.SessionID, stateID, at); err != nil {
			return struct{}{}, err
		}
		if err := finishCacheHandoffTx(ctx, tx, session, i, stateID, replacement, at); err != nil {
			return struct{}{}, err
		}
		var successor any
		if replacement != nil {
			successor = replacement.Session.SessionID
		}
		changed, err = tx.ExecContext(ctx, `UPDATE prepare_liquibase_cache_selections SET transferred_at=?,successor_session_id=?
WHERE job_id=? AND task_id=? AND attempt_no=? AND session_id=? AND clone_id=? AND worker_generation=?
AND execution_digest=? AND target_state_id=? AND transferred_at IS NULL AND released_at IS NULL`, at, successor,
			session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo, session.SessionID, session.CloneID, session.WorkerGeneration, i.Attempt.ExecutionDigest, stateID)
		if err != nil {
			return struct{}{}, err
		}
		if oneRowChanged(changed) != nil {
			return struct{}{}, ErrCommonAttempt
		}
		wanted, found, err := readLiquibaseCacheSelectionHistory(ctx, tx, session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo)
		if err != nil {
			return struct{}{}, err
		}
		if !found || !cacheHandoffMatchesReplacement(wanted, replacement) || wanted.OriginalCloneCreatedAt != actual.cloneCreatedAt {
			return struct{}{}, ErrCommonAttempt
		}
		return struct{}{}, f.commit(func(ctx context.Context, read *sql.Tx) (bool, error) {
			observed, found, err := readLiquibaseCacheSelectionHistory(ctx, read, session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo)
			if err != nil || !found {
				return false, err
			}
			if reflect.DeepEqual(observed, wanted) {
				return true, nil
			}
			// A still-active exact original choice proves rollback, not a new donor.
			if sameCacheSelectionIdentity(observed.Selection, before.selection) && observed.Selection.SelectedAt == before.selection.SelectedAt && observed.Selection.TransferredAt == nil && observed.Selection.ReleasedAt == nil {
				return false, nil
			}
			return false, ErrCommonAttempt
		})
	})
	return cacheHandoffError(err)
}

// readCacheHandoffBasis accepts a discharged exact bundle before any source or
// cleanup requirement; otherwise it validates the complete active authority.
func readCacheHandoffBasis(ctx context.Context, tx *sql.Tx, session LiquibaseSessionRecord, i LiquibaseInvocationRecord,
	stateID string, replacement *LiquibaseSessionLaunch, sourceDir, kind string) (cacheHandoffBasis, error) {
	selection, found, err := loadLiquibaseCacheTarget(ctx, tx, session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo)
	if err != nil {
		return cacheHandoffBasis{}, err
	}
	want := LiquibaseCacheSelection{JobID: session.JobID, TaskID: i.Attempt.TaskID, AttemptNo: i.Attempt.AttemptNo, SessionID: session.SessionID, CloneID: session.CloneID, WorkerGeneration: session.WorkerGeneration, ExecutionDigest: i.Attempt.ExecutionDigest, TargetStateID: stateID}
	if !found || !sameCacheSelectionIdentity(selection, want) || selection.ReleasedAt != nil {
		return cacheHandoffBasis{}, ErrCommonAttempt
	}
	if err := verifyCacheSelectionInvocation(ctx, tx, session, i); err != nil {
		return cacheHandoffBasis{}, err
	}
	if selection.TransferredAt != nil {
		history, found, err := readLiquibaseCacheSelectionHistory(ctx, tx, session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo)
		if err != nil {
			return cacheHandoffBasis{}, err
		}
		if !found || !cacheHandoffMatchesReplacement(history, replacement) {
			return cacheHandoffBasis{}, ErrCommonAttempt
		}
		return cacheHandoffBasis{selection: selection, committed: true}, nil
	}
	if err := statefs.VerifyPublishedMarker(sourceDir, kind); err != nil {
		return cacheHandoffBasis{}, err
	}
	if err := verifyLiquibaseCacheSourceTx(ctx, tx, session, i.Attempt.TaskID, stateID); err != nil {
		return cacheHandoffBasis{}, err
	}
	if err := verifyLiquibaseSessionStop(ctx, tx, session, i); err != nil {
		return cacheHandoffBasis{}, err
	}
	if err := validateCacheHandoffSuffix(ctx, tx, session, stateID, replacement); err != nil {
		return cacheHandoffBasis{}, err
	}
	var eligible bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM prepare_liquibase_invocations child
JOIN prepare_step_attempts a USING(job_id,task_id,attempt_no)
WHERE child.job_id=? AND child.task_id=? AND child.attempt_no=? AND child.session_id=?
AND a.resolution IS NULL AND a.phase IN ('planned','exec_requested','exec_completed')
AND (child.complete_at IS NULL OR child.exit_code=0) AND child.retired_at IS NULL
AND NOT EXISTS(SELECT 1 FROM prepare_step_attempts other WHERE other.job_id=a.job_id AND other.resolution IS NULL
 AND (other.task_id<>a.task_id OR other.attempt_no<>a.attempt_no))
AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_cache_restores r WHERE r.job_id=a.job_id AND r.task_id=a.task_id)
AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_job_finalizations f WHERE f.job_id=a.job_id)
AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_job_cancellations cancel WHERE cancel.job_id=a.job_id))`, session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo, session.SessionID).Scan(&eligible)
	if err != nil {
		return cacheHandoffBasis{}, err
	}
	if !eligible {
		return cacheHandoffBasis{}, ErrCommonAttempt
	}
	capture, err := readPrivateFailureCaptureState(ctx, tx, session)
	if err != nil {
		return cacheHandoffBasis{}, err
	}
	authority := capture.disposal
	authorityRef, _ := json.Marshal([]any{session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo})
	if authority == nil || authority.reason != "cache_selected" || authority.authority != string(authorityRef) || !authority.dbAbsent.Valid || !authority.runnerAbsent.Valid || len(capture.slots) != 0 {
		return cacheHandoffBasis{}, ErrCommonAttempt
	}
	for _, retirement := range capture.retirements {
		if !retirement.verified.Valid || !retirement.absence.Valid {
			return cacheHandoffBasis{}, ErrCommonAttempt
		}
	}
	var owners LiquibaseFailureOwners
	owners.Job.JobID = session.JobID
	owners.Execution.ExecutionFingerprint = session.ExecutionFingerprint
	if err := tx.QueryRowContext(ctx, "SELECT coalesce(lineage_ref,''),coalesce(identity_digest,'') FROM prepare_jobs WHERE job_id=?", session.JobID).Scan(&owners.Job.LineageRef, &owners.Job.IdentityDigest); err != nil {
		return cacheHandoffBasis{}, err
	}
	if err := readFailureClones(ctx, tx, &owners); err != nil {
		return cacheHandoffBasis{}, err
	}
	if err := readFailureOperations(ctx, tx, &owners); err != nil {
		return cacheHandoffBasis{}, err
	}
	for _, clone := range owners.Clones {
		if clone.Plan.ID != session.CloneID {
			continue
		}
		if clone.DBRuntimeID != authority.database || authority.runner != session.RunnerID || !dockerContainerID.MatchString(clone.DBRuntimeID) || !retiredFailureCloneOperations(owners, clone.Plan) {
			return cacheHandoffBasis{}, ErrCommonAttempt
		}
		created, err := cacheHistoryCloneCreatedAt(ctx, tx, session.JobID, session.CloneID)
		if err != nil {
			return cacheHandoffBasis{}, err
		}
		return cacheHandoffBasis{selection: selection, clone: clone.Plan, phase: clone.Phase, database: clone.DBRuntimeID, cloneCreatedAt: created, capture: capture}, nil
	}
	return cacheHandoffBasis{}, ErrCommonAttempt
}

// validateCacheHandoffSuffix requires the exact next bound task and fresh
// generation, or proves that this is the final state task with no successor.
func validateCacheHandoffSuffix(ctx context.Context, tx *sql.Tx, session LiquibaseSessionRecord, stateID string, replacement *LiquibaseSessionLaunch) error {
	if replacement == nil {
		var remaining int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM prepare_tasks WHERE job_id=? AND type='state_execute' AND position>?", session.JobID, session.CursorPosition).Scan(&remaining); err != nil {
			return err
		}
		if remaining != 0 {
			return ErrCommonAttempt
		}
		return nil
	}
	next, clone := replacement.Session, replacement.Clone
	if next.JobID != session.JobID || next.SessionID == session.SessionID || next.CloneID != clone.ID || next.SessionNo != session.SessionNo+1 || next.WorkerGeneration != session.WorkerGeneration ||
		next.ExecutionFingerprint != session.ExecutionFingerprint || next.StartKind != "state" || next.StartID != stateID || next.StartPosition != session.CursorPosition+1 ||
		next.RunnerID != "" || !sessionOpaqueRef.MatchString(next.SessionID) || !sessionOpaqueRef.MatchString(next.ProtectedConfigRef) ||
		!sessionOpaqueRef.MatchString(replacement.HelperLeaseID) || !bindingDigest.MatchString(next.RunnerConfigDigest) || next.CaptureHelperDigest != session.CaptureHelperDigest ||
		next.PlannedRunnerName == "" || !validFinalizationUTC(next.CreatedAt) || clone.ID == session.CloneID || clone.SourceKind != "state" || clone.SourceStateID != stateID || clone.SourceImageID != "" ||
		clone.PlannedRuntimeName == "" || filepath.IsAbs(clone.Ref) || filepath.ToSlash(filepath.Clean(clone.Ref)) != clone.Ref || !strings.HasPrefix(clone.Ref, "jobs/"+session.JobID+"/") {
		return ErrCommonAttempt
	}
	var nextGeneration int
	if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(clone_generation),0)+1 FROM prepare_clones WHERE job_id=?", session.JobID).Scan(&nextGeneration); err != nil {
		return err
	}
	if clone.Generation != nextGeneration {
		return ErrCommonAttempt
	}
	var eligible bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM prepare_tasks t JOIN prepare_step_bindings b USING(job_id,task_id)
WHERE t.job_id=? AND t.task_id=? AND t.type='state_execute' AND t.position=? AND t.input_kind='state' AND t.input_id=?
AND t.status IN ('queued','running') AND b.execution_digest=?)`, session.JobID, replacement.FirstTaskID, next.StartPosition, stateID, replacement.ExecutionDigest).Scan(&eligible); err != nil {
		return err
	}
	if !eligible {
		return ErrCommonAttempt
	}
	return nil
}

// finishCacheHandoffTx performs only logical writes after proved physical
// retirement. One transaction publishes the cached task and its successor pin.
func finishCacheHandoffTx(ctx context.Context, tx *sql.Tx, session LiquibaseSessionRecord, i LiquibaseInvocationRecord, stateID string, replacement *LiquibaseSessionLaunch, at string) error {
	// The existing restore protocol provides the database-stop transition after
	// the attempt is closed. Keep it visible to guards until that transition is
	// complete; abandoning it first would erase the stop authority.
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{"UPDATE prepare_liquibase_cache_restores SET restore_phase='stopped' WHERE job_id=? AND task_id=? AND session_id=? AND restore_phase='requested'", []any{session.JobID, i.Attempt.TaskID, session.SessionID}},
		{"UPDATE prepare_liquibase_sessions SET db_phase='stopped' WHERE session_id=? AND retired_at IS NULL", []any{session.SessionID}},
	} {
		changed, err := tx.ExecContext(ctx, statement.sql, statement.args...)
		if err != nil {
			return err
		}
		if err := oneRowChanged(changed); err != nil {
			return err
		}
	}
	statements := []struct {
		sql  string
		args []any
	}{
		{"UPDATE prepare_liquibase_cache_restores SET restore_phase='abandoned',completed_at=? WHERE job_id=? AND task_id=? AND session_id=? AND restore_phase='stopped'", []any{at, session.JobID, i.Attempt.TaskID, session.SessionID}},
		{"UPDATE prepare_liquibase_invocations SET retired_at=? WHERE session_id=? AND retired_at IS NULL", []any{at, session.SessionID}},
		{"UPDATE prepare_clones SET phase='released' WHERE clone_id=? AND phase='quiescent'", []any{session.CloneID}},
		{"UPDATE prepare_liquibase_sessions SET runner_phase='retired',db_phase='stopped',retired_at=?,cursor_image_id=NULL,cursor_state_id=NULL WHERE session_id=? AND retired_at IS NULL", []any{at, session.SessionID}},
		{"UPDATE prepare_tasks SET status='succeeded',cached=1,finished_at=?,error_json=NULL WHERE job_id=? AND task_id=? AND status IN ('running','recovery_required')", []any{at, session.JobID, i.Attempt.TaskID}},
	}
	for index, statement := range statements {
		changed, err := tx.ExecContext(ctx, statement.sql, statement.args...)
		if err != nil {
			return err
		}
		// A session can retain several completed children before the selected
		// attempt. Retire that entire history, while all other owners are singular.
		count, countErr := changed.RowsAffected()
		if countErr != nil || count < 1 || index != 1 && count != 1 {
			return ErrCommonAttempt
		}
	}
	if replacement == nil {
		return nil
	}
	next, clone := replacement.Session, replacement.Clone
	if _, err := tx.ExecContext(ctx, `INSERT INTO prepare_clones(clone_id,job_id,clone_generation,source_kind,source_state_id,clone_ref,planned_db_runtime_name,phase,created_at)
VALUES(?,?,?,'state',?,?,?,'allocated',?)`, clone.ID, session.JobID, clone.Generation, stateID, clone.Ref, clone.PlannedRuntimeName, next.CreatedAt); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO prepare_liquibase_sessions(session_id,job_id,session_no,clone_id,worker_generation,execution_fingerprint,start_kind,start_id,start_position,
planned_runner_name,runner_config_digest,capture_helper_digest,protected_config_ref,runner_phase,db_phase,cursor_state_id,cursor_position,created_at,capture_location,capture_protocol_revision)
VALUES(?,?,?,?,?,?,'state',?,?,?,?,?,?,'planned','running',?,?,?,'container_private','lb-step-capture-v2')`, next.SessionID, session.JobID, next.SessionNo, clone.ID, session.WorkerGeneration, session.ExecutionFingerprint, stateID, next.StartPosition, next.PlannedRunnerName, next.RunnerConfigDigest, next.CaptureHelperDigest, next.ProtectedConfigRef, stateID, next.StartPosition, next.CreatedAt); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO prepare_artifact_leases(lease_id,artifact_kind,artifact_digest,owner_kind,owner_id,created_at)
VALUES(?,'capture_helper',?,'job',?,?) ON CONFLICT(artifact_kind,artifact_digest,owner_kind,owner_id) DO NOTHING`, replacement.HelperLeaseID, next.CaptureHelperDigest, session.JobID, next.CreatedAt)
	return err
}

// cacheHandoffMatchesReplacement compares immutable launch fields only, so a
// legitimate successor may have advanced while an earlier reply was lost.
func cacheHandoffMatchesReplacement(h LiquibaseCacheSelectionHistory, replacement *LiquibaseSessionLaunch) bool {
	if h.Selection.TransferredAt == nil || h.Selection.ReleasedAt != nil {
		return false
	}
	if replacement == nil {
		return h.Selection.SuccessorSessionID == nil && h.SuccessorSession == nil && h.SuccessorClone == nil
	}
	if h.SuccessorSession == nil || h.SuccessorClone == nil || h.Selection.SuccessorSessionID == nil {
		return false
	}
	next, want := h.SuccessorSession, replacement.Session
	return *h.Selection.SuccessorSessionID == want.SessionID && next.SessionID == want.SessionID && next.JobID == want.JobID && next.CloneID == want.CloneID &&
		next.SessionNo == want.SessionNo && next.WorkerGeneration == want.WorkerGeneration && next.ExecutionFingerprint == want.ExecutionFingerprint &&
		next.StartKind == want.StartKind && next.StartID == want.StartID && next.StartPosition == want.StartPosition && next.PlannedRunnerName == want.PlannedRunnerName &&
		next.RunnerConfigDigest == want.RunnerConfigDigest && next.CaptureHelperDigest == want.CaptureHelperDigest && next.ProtectedConfigRef == want.ProtectedConfigRef &&
		next.CreatedAt == want.CreatedAt && h.SuccessorCloneCreatedAt == want.CreatedAt && h.SuccessorClone.Plan == replacement.Clone && h.SuccessorTaskID == replacement.FirstTaskID && h.SuccessorExecutionDigest == replacement.ExecutionDigest
}

// Unproved settlement never grants a different target or another successor.
func cacheHandoffError(err error) error {
	if errors.Is(err, ErrFinalizationIndeterminate) {
		return errors.Join(ErrLiquibaseCacheSelectionIndeterminate, err)
	}
	return err
}
