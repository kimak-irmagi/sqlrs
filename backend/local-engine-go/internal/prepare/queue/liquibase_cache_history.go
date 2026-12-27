package queue

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
)

// LiquibaseCacheSelectionHistory is a consistent read-only association snapshot.
// Mutable successor phases may progress; immutable start/source fields must not.
// No field grants cleanup, new execution, replay or physical source ownership.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B/RF01.
type LiquibaseCacheSelectionHistory struct {
	Selection                                 LiquibaseCacheSelection
	OriginalSession                           LiquibaseSessionRecord
	OriginalClone                             LiquibaseFailureClone
	OriginalCloneCreatedAt                    string
	OriginalInvocation                        LiquibaseFailureInvocation
	Disposal                                  *LiquibaseCacheDisposalHistory
	CaptureRetirements                        []LiquibaseCaptureRetirementHistory
	SuccessorSession                          *LiquibaseSessionRecord
	SuccessorClone                            *LiquibaseFailureClone
	SuccessorCloneCreatedAt                   string
	SuccessorTaskID, SuccessorExecutionDigest string
	Release                                   *FinalizationSnapshot
}

// LiquibaseCacheDisposalHistory preserves the original physical reason and
// observations independently of a later immutable failure/cancellation outcome.
type LiquibaseCacheDisposalHistory struct {
	Reason, AuthorityRef, RequestedAt, RunnerID, DBRuntimeID string
	DBAbsentAt, RunnerAbsentAt                               *string
}

// LiquibaseCaptureRetirementHistory retains the exact capture association after
// its occupied slot was lawfully freed; it does not recreate a slot or callback.
type LiquibaseCaptureRetirementHistory struct {
	Ref, JobID, TaskID, SessionID, Reason, RequestedAt string
	AttemptNo                                          int
	VerifiedAt, AbsenceKind                            *string
}

// LoadLiquibaseCacheSelectionHistory reads original and successor associations
// in one SQLite snapshot, using only saved facts. Target bytes are deliberately
// absent from this read: they may have been lawfully evicted after discharge.
// Active-cleanup readers retain their separate, stricter lifetime requirements.
func (s *SQLiteStore) LoadLiquibaseCacheSelectionHistory(ctx context.Context, jobID, taskID string, attemptNo int) (LiquibaseCacheSelectionHistory, bool, error) {
	if s == nil || s.db == nil || jobID == "" || taskID == "" || attemptNo < 1 {
		return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
	}
	type result struct {
		history LiquibaseCacheSelectionHistory
		found   bool
	}
	observed, err := withFinalization(ctx, s, func(f *finalizationConnection) (result, error) {
		h, found, err := readLiquibaseCacheSelectionHistory(ctx, f.tx, jobID, taskID, attemptNo)
		return result{history: h, found: found}, err
	})
	if err != nil {
		return LiquibaseCacheSelectionHistory{}, false, err
	}
	return observed.history, observed.found, nil
}

// readLiquibaseCacheSelectionHistory shares the historical association policy
// with write-transaction reconciliation, without borrowing another connection.
func readLiquibaseCacheSelectionHistory(ctx context.Context, tx *sql.Tx, jobID, taskID string, attemptNo int) (LiquibaseCacheSelectionHistory, bool, error) {
	selection, found, err := loadLiquibaseCacheTarget(ctx, tx, jobID, taskID, attemptNo)
	if err != nil || !found {
		return LiquibaseCacheSelectionHistory{}, false, err
	}
	h := LiquibaseCacheSelectionHistory{Selection: selection}
	var owners LiquibaseFailureOwners
	owners.Job.JobID = jobID
	if err := tx.QueryRowContext(ctx, "SELECT execution_fingerprint FROM liquibase_job_bindings WHERE job_id=?", jobID).Scan(&owners.Execution.ExecutionFingerprint); err != nil {
		return LiquibaseCacheSelectionHistory{}, false, err
	}
	if !bindingDigest.MatchString(owners.Execution.ExecutionFingerprint) {
		return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
	}
	for _, read := range []func(context.Context, *sql.Tx, *LiquibaseFailureOwners) error{readFailureClones, readFailureSessions, readFailureAttempts, readFailureInvocations} {
		if err := read(ctx, tx, &owners); err != nil {
			return LiquibaseCacheSelectionHistory{}, false, err
		}
	}
	originalFound, cloneFound, invocationFound := false, false, false
	for _, session := range owners.Sessions {
		if session.SessionID == selection.SessionID {
			h.OriginalSession = session
			originalFound = true
		}
	}
	for _, clone := range owners.Clones {
		if clone.Plan.ID == selection.CloneID {
			h.OriginalClone = clone
			cloneFound = true
		}
	}
	for _, invocation := range owners.Invocations {
		a := invocation.Record.Attempt
		if a.JobID == jobID && a.TaskID == taskID && a.AttemptNo == attemptNo {
			h.OriginalInvocation = invocation
			invocationFound = true
		}
	}
	a := h.OriginalInvocation.Record.Attempt
	if !originalFound || !cloneFound || !invocationFound || h.OriginalSession.JobID != jobID ||
		h.OriginalSession.CloneID != selection.CloneID || h.OriginalSession.WorkerGeneration != selection.WorkerGeneration ||
		h.OriginalInvocation.Record.SessionID != selection.SessionID || a.CloneID != selection.CloneID ||
		a.ExecutionDigest != selection.ExecutionDigest || a.WorkerGeneration != selection.WorkerGeneration {
		return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
	}
	h.OriginalCloneCreatedAt, err = cacheHistoryCloneCreatedAt(ctx, tx, jobID, selection.CloneID)
	if err != nil {
		return LiquibaseCacheSelectionHistory{}, false, err
	}
	// Task history retains the immutable target even after its bytes/state
	// row disappear. Validate that association without reviving a source pin.
	var exactTask bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM prepare_tasks t
JOIN prepare_step_bindings b USING(job_id,task_id)
WHERE t.job_id=? AND t.task_id=? AND t.type='state_execute' AND t.position=?
AND t.output_state_id=? AND b.execution_digest=?
AND (? IS NULL OR (t.status='succeeded' AND t.cached=1 AND t.finished_at=?)))`, jobID, taskID, h.OriginalSession.CursorPosition,
		selection.TargetStateID, selection.ExecutionDigest, selection.TransferredAt, selection.TransferredAt).Scan(&exactTask); err != nil {
		return LiquibaseCacheSelectionHistory{}, false, err
	}
	if !exactTask {
		return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
	}
	capture, err := readPrivateFailureCaptureState(ctx, tx, h.OriginalSession)
	if err != nil {
		return LiquibaseCacheSelectionHistory{}, false, err
	}
	if capture.disposal != nil {
		d := capture.disposal
		if d.runner != h.OriginalSession.RunnerID || d.database != h.OriginalClone.DBRuntimeID {
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
		authority, _ := json.Marshal([]any{jobID, taskID, attemptNo})
		switch d.reason {
		case "cache_selected":
			if d.authority != string(authority) {
				return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
			}
		case "selected_failure":
			if selection.ReleaseOutcomeDigest == nil || d.authority != *selection.ReleaseOutcomeDigest {
				return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
			}
		case "accepted_cancel":
			if selection.ReleasedAt == nil || d.authority != jobID {
				return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
			}
		default:
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
		h.Disposal = &LiquibaseCacheDisposalHistory{Reason: d.reason, AuthorityRef: d.authority, RequestedAt: d.requested, RunnerID: d.runner, DBRuntimeID: d.database, DBAbsentAt: cacheHistoryString(d.dbAbsent), RunnerAbsentAt: cacheHistoryString(d.runnerAbsent)}
	}
	for _, r := range capture.retirements {
		if r.job != jobID || !validFinalizationUTC(r.requested) || r.verified.Valid && !validFinalizationUTC(r.verified.String) || r.verified.Valid != r.absence.Valid {
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
		h.CaptureRetirements = append(h.CaptureRetirements, LiquibaseCaptureRetirementHistory{Ref: r.ref, JobID: r.job, TaskID: r.task, SessionID: selection.SessionID, Reason: r.reason, RequestedAt: r.requested, AttemptNo: r.attempt, VerifiedAt: cacheHistoryString(r.verified), AbsenceKind: cacheHistoryString(r.absence)})
	}
	discharged := selection.TransferredAt != nil || selection.ReleasedAt != nil
	if discharged {
		if h.OriginalSession.RetiredAt == nil || h.OriginalSession.RunnerPhase != "retired" || h.OriginalClone.Phase != "released" ||
			a.Phase != "closed" || a.Resolution != "discarded_clone" || h.OriginalInvocation.RetiredAt == nil || h.Disposal == nil || h.Disposal.DBAbsentAt == nil || h.Disposal.RunnerAbsentAt == nil {
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
		for _, r := range h.CaptureRetirements {
			if r.VerifiedAt == nil || r.AbsenceKind == nil {
				return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
			}
		}
	}
	if selection.SuccessorSessionID != nil {
		for _, next := range owners.Sessions {
			if next.SessionID == *selection.SuccessorSessionID {
				copy := next
				h.SuccessorSession = &copy
			}
		}
		if h.SuccessorSession == nil {
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
		next := h.SuccessorSession
		for _, clone := range owners.Clones {
			if clone.Plan.ID == next.CloneID {
				copy := clone
				h.SuccessorClone = &copy
			}
		}
		if h.SuccessorClone == nil || next.JobID != jobID || next.SessionNo != h.OriginalSession.SessionNo+1 || next.WorkerGeneration != selection.WorkerGeneration ||
			next.ExecutionFingerprint != h.OriginalSession.ExecutionFingerprint || next.StartKind != "state" || next.StartID != selection.TargetStateID ||
			next.StartPosition != h.OriginalSession.CursorPosition+1 || next.CursorPosition < next.StartPosition ||
			h.SuccessorClone.Plan.SourceKind != "state" || h.SuccessorClone.Plan.SourceStateID != selection.TargetStateID {
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
		h.SuccessorCloneCreatedAt, err = cacheHistoryCloneCreatedAt(ctx, tx, jobID, next.CloneID)
		if err != nil {
			return LiquibaseCacheSelectionHistory{}, false, err
		}
		if err := tx.QueryRowContext(ctx, `SELECT t.task_id,b.execution_digest FROM prepare_tasks t JOIN prepare_step_bindings b USING(job_id,task_id)
WHERE t.job_id=? AND t.position=? AND t.type='state_execute' AND t.input_kind='state' AND t.input_id=?`, jobID, next.StartPosition, selection.TargetStateID).Scan(&h.SuccessorTaskID, &h.SuccessorExecutionDigest); err != nil {
			return LiquibaseCacheSelectionHistory{}, false, err
		}
		if !bindingDigest.MatchString(h.SuccessorExecutionDigest) {
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
	}
	if selection.ReleasedAt != nil {
		terminal, found, err := loadFinalization(ctx, tx, jobID)
		if err != nil {
			return LiquibaseCacheSelectionHistory{}, false, err
		}
		if !found || selection.ReleaseOutcomeDigest == nil || terminal.Digest != *selection.ReleaseOutcomeDigest ||
			terminal.Outcome.Kind != finalizationcodec.Failure && terminal.Outcome.Kind != finalizationcodec.Cancelled || terminal.ProjectionsRemovedAt == "" {
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
		var status string
		var finished sql.NullString
		if err := tx.QueryRowContext(ctx, "SELECT status,finished_at FROM prepare_jobs WHERE job_id=?", jobID).Scan(&status, &finished); err != nil {
			return LiquibaseCacheSelectionHistory{}, false, err
		}
		if status != "failed" || !finished.Valid || finished.String != *selection.ReleasedAt {
			return LiquibaseCacheSelectionHistory{}, false, ErrCommonAttempt
		}
		h.Release = &terminal
	}
	return h, true, nil
}

// Clone creation predates a retained planner's transfer to a session. Read its
// own saved timestamp; neither session start nor selection time can replace it.
func cacheHistoryCloneCreatedAt(ctx context.Context, tx *sql.Tx, jobID, cloneID string) (string, error) {
	var created string
	if err := tx.QueryRowContext(ctx, "SELECT created_at FROM prepare_clones WHERE job_id=? AND clone_id=?", jobID, cloneID).Scan(&created); err != nil {
		return "", err
	}
	if !validFinalizationUTC(created) {
		return "", ErrCommonAttempt
	}
	return created, nil
}

// A fresh pointer preserves SQL nullability without exposing the private reader.
func cacheHistoryString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}
