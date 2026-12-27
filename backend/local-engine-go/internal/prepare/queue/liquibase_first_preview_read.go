package queue

import (
	"context"
	"database/sql"

	"github.com/sqlrs/engine-local/internal/instanceaccess"
)

// LiquibaseRetainedFirstPreview binds the existing retained fact and exact
// managed operation to the saved planning snapshot in LiquibaseFirstLaunch.
// It adds no physical authority: the consumer authenticates that original DB
// and TransferPlanningDBToFirstSession repeats the ordinary eligibility check.
// Requirements: issue171 delivery section 4C, C05/NS01-NS04/NS08.
type LiquibaseRetainedFirstPreview struct {
	EvidenceID int64
	PlanDigest string
	Operation  instanceaccess.Operation
}

func readRetainedFirstPreviewTask(ctx context.Context, tx *sql.Tx, jobID string) (TaskRecord, *LiquibaseRetainedFirstPreview, bool, error) {
	o, err := readPlanningDBOwner(ctx, tx, jobID)
	if err == sql.ErrNoRows {
		return TaskRecord{}, nil, false, nil
	}
	if err != nil {
		return TaskRecord{}, nil, false, err
	}
	if o.Session.Valid || o.Request.Valid || o.Disposal.Valid || o.DisposedAt.Valid {
		return TaskRecord{}, nil, false, nil
	}
	p, operation, err := planningDBOwnerSnapshot(ctx, tx, o)
	if err != nil {
		return TaskRecord{}, nil, false, err
	}
	if p.ClonePhase != "active" || operation.Stage != "running" || operation.RuntimeRef == "" {
		return TaskRecord{}, nil, false, ErrCommonAttempt
	}
	var eligible int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM prepare_jobs j JOIN liquibase_job_bindings b ON b.job_id=j.job_id
	WHERE j.job_id=?1 AND j.prepare_kind='lb' AND j.purpose='prepare' AND j.plan_only=0
	AND j.status IN ('running','recovery_required') AND b.execution_fingerprint=?2
	AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_sessions WHERE job_id=j.job_id)
	AND NOT EXISTS(SELECT 1 FROM prepare_step_attempts WHERE job_id=j.job_id AND task_id<>'plan')
	AND NOT EXISTS(SELECT 1 FROM prepare_attempt_decisions WHERE job_id=j.job_id AND task_id<>'plan')
	AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_job_cancellations WHERE job_id=j.job_id)
	AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_job_finalizations WHERE job_id=j.job_id)
	AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_cache_selections WHERE job_id=j.job_id)
	AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_cache_restores WHERE job_id=j.job_id)
	AND NOT EXISTS(SELECT 1 FROM prepare_clones WHERE job_id=j.job_id AND clone_id<>?3 AND phase<>'released')
	AND NOT EXISTS(SELECT 1 FROM prepare_planning_attempt_artifacts WHERE job_id=j.job_id
	AND (executor_retired_at IS NULL OR protected_input_retired_at IS NULL OR output_retired_at IS NULL OR stderr_retired_at IS NULL OR manifest_retired_at IS NULL))`, jobID, p.Binding.AdapterBindingDigest, p.Clone.ID).Scan(&eligible)
	if err != nil {
		return TaskRecord{}, nil, false, err
	}
	if eligible != 1 {
		return TaskRecord{}, nil, false, nil
	}
	tasks, err := readPlanningDBSuffix(ctx, tx, p)
	if err != nil || len(tasks) == 0 {
		return TaskRecord{}, nil, false, ErrCommonAttempt
	}
	first := tasks[0]
	if first.Status != "queued" && first.Status != "running" && first.Status != "recovery_required" || first.Cached != nil && *first.Cached {
		return TaskRecord{}, nil, false, nil
	}
	for _, task := range tasks[1:] {
		if task.Status != "queued" {
			return TaskRecord{}, nil, false, ErrCommonAttempt
		}
	}
	// This bounded entry starts after the ordinary first-step binding. Earlier
	// unbound/all-cached/empty-plan entries retain their separate obligations.
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM prepare_step_bindings step
	JOIN prepare_execution_bindings b USING(execution_digest)
	WHERE step.job_id=? AND step.task_id=? AND b.prepare_kind='lb'
	AND b.policy_revision='lb-container-v2' AND b.adapter_binding_digest=?`, jobID, first.TaskID, p.Binding.AdapterBindingDigest).Scan(&eligible); err != nil {
		return TaskRecord{}, nil, false, err
	}
	if eligible != 1 {
		return TaskRecord{}, nil, false, nil
	}
	return first, &LiquibaseRetainedFirstPreview{EvidenceID: o.RetainedID, PlanDigest: o.PlanDigest, Operation: operation}, true, nil
}
