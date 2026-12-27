package queue

import (
	"context"
	"database/sql"
	"reflect"
)

// SaveLiquibaseSessionCacheDisposal freezes exact original cleanup targets and
// capture slots under an already committed selection. It resolves no child,
// transfers no ownership and grants no terminal/replay permission. Callers hold
// job/session exclusion; all physical observations/effects occur outside SQL.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func (s *SQLiteStore) SaveLiquibaseSessionCacheDisposal(ctx context.Context, session LiquibaseSessionRecord, i LiquibaseInvocationRecord, at string) error {
	if s == nil || s.db == nil || !validFinalizationUTC(at) {
		return ErrCommonAttempt
	}
	_, err := withFinalization(ctx, s, func(f *finalizationConnection) (struct{}, error) {
		validate := func(ctx context.Context, tx *sql.Tx) (LiquibaseCacheSelection, string, string, error) {
			if err := verifyCacheSelectionInvocation(ctx, tx, session, i); err != nil {
				return LiquibaseCacheSelection{}, "", "", err
			}
			if err := verifyLiquibaseSessionStop(ctx, tx, session, i); err != nil {
				return LiquibaseCacheSelection{}, "", "", err
			}
			selection, found, err := loadLiquibaseCacheTarget(ctx, tx, session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo)
			if err != nil {
				return LiquibaseCacheSelection{}, "", "", err
			}
			want := LiquibaseCacheSelection{JobID: session.JobID, TaskID: i.Attempt.TaskID, AttemptNo: i.Attempt.AttemptNo, SessionID: session.SessionID, CloneID: session.CloneID, WorkerGeneration: session.WorkerGeneration, ExecutionDigest: i.Attempt.ExecutionDigest, TargetStateID: selection.TargetStateID}
			if !found || !sameCacheSelectionIdentity(selection, want) || selection.TransferredAt != nil || selection.ReleasedAt != nil {
				return LiquibaseCacheSelection{}, "", "", ErrCommonAttempt
			}
			if err := verifyLiquibaseCacheSourceTx(ctx, tx, session, i.Attempt.TaskID, selection.TargetStateID); err != nil {
				return LiquibaseCacheSelection{}, "", "", err
			}
			var authority, database string
			err = tx.QueryRowContext(ctx, `SELECT json_array(?,?,?),c.db_runtime_id
FROM prepare_liquibase_sessions s JOIN prepare_clones c ON c.clone_id=s.clone_id AND c.job_id=s.job_id
WHERE s.session_id=? AND s.clone_id=? AND s.worker_generation=? AND s.runner_id=? AND s.runner_phase='stopped'
AND s.retired_at IS NULL AND c.phase IN ('active','quiescent') AND c.db_runtime_id IS NOT NULL
AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_job_finalizations f WHERE f.job_id=s.job_id)
AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_job_cancellations cancel WHERE cancel.job_id=s.job_id)`, session.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo, session.SessionID, session.CloneID, session.WorkerGeneration, session.RunnerID).Scan(&authority, &database)
			if err != nil {
				return LiquibaseCacheSelection{}, "", "", err
			}
			if !dockerContainerID.MatchString(database) {
				return LiquibaseCacheSelection{}, "", "", ErrCommonAttempt
			}
			return selection, authority, database, nil
		}
		selection, authority, database, err := validate(ctx, f.tx)
		if err != nil {
			return struct{}{}, err
		}
		before, err := readPrivateFailureCaptureState(ctx, f.tx, session)
		if err != nil {
			return struct{}{}, err
		}
		if err := writePrivateSessionDisposalTx(ctx, f.tx, session, "cache_selected", authority, session.RunnerID, database, at); err != nil {
			return struct{}{}, err
		}
		wanted, err := readPrivateFailureCaptureState(ctx, f.tx, session)
		if err != nil {
			return struct{}{}, err
		}
		return struct{}{}, f.commit(func(ctx context.Context, read *sql.Tx) (bool, error) {
			observed, actualAuthority, actualDatabase, err := validate(ctx, read)
			if err != nil {
				return false, err
			}
			if !reflect.DeepEqual(observed, selection) || actualAuthority != authority || actualDatabase != database {
				return false, ErrCommonAttempt
			}
			actual, err := readPrivateFailureCaptureState(ctx, read, session)
			if err != nil {
				return false, err
			}
			if reflect.DeepEqual(actual, wanted) {
				return true, nil
			}
			if reflect.DeepEqual(actual, before) {
				return false, nil
			}
			return false, ErrCommonAttempt
		})
	})
	return err
}
