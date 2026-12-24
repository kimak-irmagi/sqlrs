package queue

import (
	"context"
	"database/sql"
	"errors"

	"github.com/sqlrs/engine-local/internal/statefs"
)

// ErrLiquibaseCacheSelectionIndeterminate preserves uncertainty after an
// unreadable COMMIT result. The original environment must remain retained.
var ErrLiquibaseCacheSelectionIndeterminate = errors.New("Liquibase cache selection commit outcome is unknown")

// SelectLiquibaseCacheTarget protects the exact independently published target
// before destructive retirement. The caller holds eviction exclusion and has
// verified its managed seal and the original runner's actual stop. This writer
// independently validates durable identity, provenance and ordered stop facts.
// Identical retries preserve the first selected time; no native work runs here.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func (s *SQLiteStore) SelectLiquibaseCacheTarget(ctx context.Context, session LiquibaseSessionRecord,
	i LiquibaseInvocationRecord, stateID, sourceDir, kind, at string) (LiquibaseCacheSelection, error) {
	if s == nil || s.db == nil || stateID == "" || !validFinalizationUTC(at) ||
		i.SessionID != session.SessionID || i.Attempt.JobID != session.JobID || i.Attempt.CloneID != session.CloneID ||
		i.Attempt.WorkerGeneration != session.WorkerGeneration || i.Attempt.AttemptNo < 1 || !dockerContainerID.MatchString(session.RunnerID) {
		return LiquibaseCacheSelection{}, ErrCommonAttempt
	}
	want := LiquibaseCacheSelection{JobID: session.JobID, TaskID: i.Attempt.TaskID, AttemptNo: i.Attempt.AttemptNo,
		SessionID: session.SessionID, CloneID: session.CloneID, WorkerGeneration: session.WorkerGeneration,
		ExecutionDigest: i.Attempt.ExecutionDigest, TargetStateID: stateID, SelectedAt: at}
	result, err := withFinalization(ctx, s, func(f *finalizationConnection) (LiquibaseCacheSelection, error) {
		tx := f.tx
		if err := verifyCacheSelectionInvocation(ctx, tx, session, i); err != nil {
			return LiquibaseCacheSelection{}, err
		}
		saved, found, err := loadLiquibaseCacheTarget(ctx, tx, want.JobID, want.TaskID, want.AttemptNo)
		if err != nil {
			return LiquibaseCacheSelection{}, err
		}
		if found {
			if !sameCacheSelectionIdentity(saved, want) {
				return LiquibaseCacheSelection{}, ErrCommonAttempt
			}
			if saved.TransferredAt == nil && saved.ReleasedAt == nil {
				if err := statefs.VerifyPublishedMarker(sourceDir, kind); err != nil {
					return LiquibaseCacheSelection{}, ErrCommonAttempt
				}
			}
			return saved, nil
		}
		if err := statefs.VerifyPublishedMarker(sourceDir, kind); err != nil {
			return LiquibaseCacheSelection{}, ErrCommonAttempt
		}
		if err := verifyLiquibaseCacheSourceTx(ctx, tx, session, i.Attempt.TaskID, stateID); err != nil {
			return LiquibaseCacheSelection{}, err
		}
		if err := verifyLiquibaseSessionStop(ctx, tx, session, i); err != nil {
			return LiquibaseCacheSelection{}, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO prepare_liquibase_cache_selections
(job_id,task_id,attempt_no,session_id,clone_id,worker_generation,execution_digest,target_state_id,selected_at)
VALUES(?,?,?,?,?,?,?,?,?)`, want.JobID, want.TaskID, want.AttemptNo, want.SessionID, want.CloneID,
			want.WorkerGeneration, want.ExecutionDigest, want.TargetStateID, want.SelectedAt); err != nil {
			return LiquibaseCacheSelection{}, err
		}
		accepted := want
		if err := f.commit(func(ctx context.Context, read *sql.Tx) (bool, error) {
			observed, found, err := loadLiquibaseCacheTarget(ctx, read, want.JobID, want.TaskID, want.AttemptNo)
			if err != nil || !found {
				return false, err
			}
			// This branch settles a newly inserted choice, not an idempotent
			// retry. Its first time and undischarged initial disposition are
			// part of the complete committed bundle, not just its owner IDs.
			if observed != want {
				return false, ErrCommonAttempt
			}
			accepted = observed
			return true, nil
		}); err != nil {
			return LiquibaseCacheSelection{}, err
		}
		return accepted, nil
	})
	if errors.Is(err, ErrFinalizationIndeterminate) {
		return LiquibaseCacheSelection{}, errors.Join(ErrLiquibaseCacheSelectionIndeterminate, err)
	}
	return result, err
}

// LoadLiquibaseCacheTarget reads the immutable retained choice. Discharged
// history neither requires target bytes nor grants active cleanup authority.
// This tuple reader is distinct from the full historical snapshot in RF01.
func (s *SQLiteStore) LoadLiquibaseCacheTarget(ctx context.Context, jobID, taskID string, attemptNo int) (LiquibaseCacheSelection, bool, error) {
	if s == nil || s.db == nil || jobID == "" || taskID == "" || attemptNo < 1 {
		return LiquibaseCacheSelection{}, false, ErrCommonAttempt
	}
	return loadLiquibaseCacheTarget(ctx, s.db, jobID, taskID, attemptNo)
}

// Identity excludes the caller's retry clock and mutable discharge disposition.
func sameCacheSelectionIdentity(a, b LiquibaseCacheSelection) bool {
	return a.JobID == b.JobID && a.TaskID == b.TaskID && a.AttemptNo == b.AttemptNo &&
		a.SessionID == b.SessionID && a.CloneID == b.CloneID && a.WorkerGeneration == b.WorkerGeneration &&
		a.ExecutionDigest == b.ExecutionDigest && a.TargetStateID == b.TargetStateID
}
