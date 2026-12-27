package queue

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/sqlrs/engine-local/internal/instanceaccess"
)

// LiquibaseFirstLaunch is a consistent saved-plan projection for an ordinary
// job with no working history and a released or exactly retained preview. It is
// neither a replay permit nor proof that a previously planned child never ran.
// Requirements: issue171 delivery section 4C, C05/NS01-NS04/NS08.
type LiquibaseFirstLaunch struct {
	Job        JobRecord
	Execution  LiquibaseExecutionRecord
	Plan       PlanningResult
	Preview    PlanningRecoverySnapshot
	Task       TaskRecord
	Tasks      []TaskRecord
	Operations []instanceaccess.Operation
	Retained   *LiquibaseRetainedFirstPreview
}

// LoadLiquibaseFirstLaunch classifies before mutable source/image/config work.
// Any existing working session excludes this route, including retired sessions
// and planned handoff successors. The ordinary admission rechecks no-history.
func (s *SQLiteStore) LoadLiquibaseFirstLaunch(ctx context.Context, jobID string) (LiquibaseFirstLaunch, bool, error) {
	if s == nil || s.db == nil || jobID == "" {
		return LiquibaseFirstLaunch{}, false, ErrCommonAttempt
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return LiquibaseFirstLaunch{}, false, err
	}
	defer tx.Rollback()
	return loadLiquibaseFirstLaunchTx(ctx, tx, jobID)
}

func loadLiquibaseFirstLaunchTx(ctx context.Context, tx *sql.Tx, jobID string) (LiquibaseFirstLaunch, bool, error) {
	var result LiquibaseFirstLaunch
	task, found, err := readLiquibaseFirstSessionTask(ctx, tx, jobID)
	if err != nil {
		return result, false, err
	}
	if !found {
		task, result.Retained, found, err = readRetainedFirstPreviewTask(ctx, tx, jobID)
		if err != nil || !found {
			return LiquibaseFirstLaunch{}, false, err
		}
	}
	result.Task = task
	result.Job, err = scanJob(tx.QueryRowContext(ctx, `SELECT job_id,status,prepare_kind,image_id,plan_only,snapshot_mode,prepare_args_normalized,signature,request_json,created_at,started_at,finished_at,result_json,error_json,coalesce(resolved_image_id,''),coalesce(lineage_ref,''),coalesce(identity_digest,'') FROM prepare_jobs WHERE job_id=?`, jobID))
	if err != nil {
		return result, true, err
	}
	if err := tx.QueryRowContext(ctx, "SELECT purpose FROM prepare_jobs WHERE job_id=?", jobID).Scan(&result.Job.Purpose); err != nil {
		return result, true, err
	}
	result.Execution, found, err = readLiquibaseExecutionForJob(ctx, tx, jobID)
	if err != nil || !found {
		return result, true, fmt.Errorf("first-launch execution: %w", ErrCommonAttempt)
	}
	result.Plan, found, err = loadPlanningResult(ctx, tx, jobID)
	if err != nil || !found {
		return result, true, fmt.Errorf("first-launch plan: %w", ErrCommonAttempt)
	}
	result.Preview, found, err = loadPlanningAttemptTx(ctx, tx, jobID, result.Plan.AttemptNo)
	if err != nil || !found {
		return result, true, fmt.Errorf("first-launch preview: %w", ErrCommonAttempt)
	}
	if result.Preview.Attempt.AttemptNo != result.Plan.AttemptNo || result.Preview.Binding.Digest != result.Plan.ExecutionDigest ||
		result.Preview.Binding.AdapterBindingDigest != result.Execution.ExecutionFingerprint ||
		result.Preview.Binding.InputManifestDigest != result.Execution.BundleManifestDigest ||
		result.Preview.Binding.ExecutorImageDigest != result.Execution.ImageManifestDigest ||
		result.Preview.Binding.TargetIdentityDigest != result.Execution.TargetIdentityDigest {
		return result, true, fmt.Errorf("first-launch saved plan binding: %w", ErrCommonAttempt)
	}
	result.Tasks, err = readCheckpointTasksTx(ctx, tx, jobID)
	if err != nil {
		return result, true, err
	}
	owners := LiquibaseFailureOwners{Job: result.Job}
	if err := readFailureClones(ctx, tx, &owners); err != nil {
		return result, true, err
	}
	if err := readFailureOperations(ctx, tx, &owners); err != nil {
		return result, true, err
	}
	retainedOperations := 0
	for _, operation := range owners.Operations {
		if result.Retained != nil && operation == result.Retained.Operation {
			retainedOperations++
			continue
		}
		if operation.Stage != "retired" {
			return result, true, fmt.Errorf("first-launch unretired operation: %w", ErrCommonAttempt)
		}
	}
	if result.Retained != nil && retainedOperations != 1 {
		return result, true, ErrCommonAttempt
	}
	result.Operations = owners.Operations
	var excluded int
	if err := tx.QueryRowContext(ctx, `SELECT
	(SELECT count(*) FROM prepare_liquibase_cache_selections WHERE job_id=?1)+
	(SELECT count(*) FROM prepare_liquibase_cache_restores WHERE job_id=?1)+
	(SELECT count(*) FROM prepare_attempt_decisions WHERE job_id=?1 AND task_id<>'plan')`, jobID).Scan(&excluded); err != nil {
		return result, true, err
	}
	if excluded != 0 || result.Job.FinishedAt != nil || result.Job.ResultJSON != nil {
		return result, true, fmt.Errorf("first-launch excluded history: %w", ErrCommonAttempt)
	}
	return result, true, nil
}

// Keep the plan and all task rows in the same read transaction.
func readCheckpointTasksTx(ctx context.Context, tx *sql.Tx, jobID string) ([]TaskRecord, error) {
	rows, err := tx.QueryContext(ctx, `SELECT job_id,task_id,position,type,status,planner_kind,input_kind,input_id,image_id,resolved_image_id,task_hash,output_state_id,cached,instance_mode,changeset_id,changeset_author,changeset_path,started_at,finished_at,error_json FROM prepare_tasks WHERE job_id=? ORDER BY position`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []TaskRecord
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, rows.Close()
}
