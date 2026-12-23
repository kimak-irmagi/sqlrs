package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// PrepareStateProtection reads durable source ownership before deletion or
// eviction touches files. Implementations must return an error for an unreadable
// installed owner namespace. Independent retained SQL references keep their
// own lifetime, even after another owner has finished.
// Requirements: issue171-delivery-plan-2026-12-13.md §4A, A02/A03/CC04.
type PrepareStateProtection interface {
	StateProtectedByPrepare(context.Context, string) (bool, error)
}

// PrepareProtectsState preserves compatibility with stores that do not host the
// prepare journal. The SQLite store hosting O5 always implements this reader;
// its read failures are propagated, never interpreted as absence of ownership.
func PrepareProtectsState(ctx context.Context, source Store, stateID string) (bool, error) {
	if reader, ok := source.(PrepareStateProtection); ok {
		return reader.StateProtectedByPrepare(ctx, stateID)
	}
	return false, nil
}

// PrepareProtectionQueries is implemented by the existing SQLite connection
// owner. Keeping these reads in store lets queue and deletion share one policy
// without a store-to-queue import cycle. Reads grant no lasting deletion permit.
type PrepareProtectionQueries interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// ReadPrepareStateProtection reads durable ownership while the caller holds
// admission/removal exclusion. Managed startup must first validate the complete
// catalog. Standalone stores without a prepare namespace retain their old
// behavior; an unreadable/partial installed namespace fails closed.
// Requirements: issue171-delivery-plan-2026-12-13.md §4A, A02/A03/CC04/CS08.
func ReadPrepareStateProtection(ctx context.Context, reader PrepareProtectionQueries, stateID string) (bool, error) {
	if strings.TrimSpace(stateID) == "" {
		return false, fmt.Errorf("state protection requires an exact state ID")
	}
	var installed int
	if err := reader.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name='prepare_clones'`).Scan(&installed); err != nil {
		return false, err
	}
	if installed == 0 {
		// Any surviving attempt/session namespace means this is damage to an
		// installed journal, even if its format marker is missing too. The
		// standalone legacy job/task queue alone does not install these tables.
		var marked int
		if err := reader.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND lower(name) IN ('prepare_attempt_store_format','prepare_step_attempts','prepare_liquibase_sessions','prepare_liquibase_cache_selections','prepare_liquibase_cache_restores')`).Scan(&marked); err != nil {
			return false, err
		}
		if marked != 0 {
			return false, fmt.Errorf("installed prepare ownership table is missing")
		}
		return false, nil
	}
	var rows, version, slots int
	if err := reader.QueryRowContext(ctx, `SELECT count(*),coalesce(max(format_version),0),coalesce(sum(CASE WHEN slot=1 THEN 1 ELSE 0 END),0) FROM prepare_attempt_store_format`).Scan(&rows, &version, &slots); err != nil {
		return false, err
	}
	if rows != 1 || version != 3 || slots != 1 {
		return false, fmt.Errorf("installed prepare ownership format is invalid")
	}
	if held, err := readPublishedPrepareOwner(ctx, reader, stateID); held || err != nil {
		return held, err
	}
	// Ordinary instance usage is checked separately through StateEntry.RefCount
	// by eviction. It must not prohibit authorized recursive force retirement.
	// An active exact selection remains an independent owner until the atomic
	// transfer or terminal release; discharged history alone adds no target pin.
	// The current common materializer instead records its source in a managed
	// operation. Retain unpublished assigned/running copies without inventing
	// a psql session. Publication transfers that lifetime to ordinary references;
	// the exact retired access tombstone preserves release after instance removal.
	// Retained clone and restore source references survive physical retirement:
	// their foreign keys still forbid deleting the source metadata. Refuse before
	// touching bytes rather than discovering the constraint after destruction.
	var held bool
	err := reader.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM prepare_clones
WHERE source_state_id=?1) OR EXISTS(
SELECT 1 FROM prepare_liquibase_cache_restores WHERE state_id=?1) OR EXISTS(
SELECT 1 FROM prepare_liquibase_cache_selections INDEXED BY prepare_lb_cache_selection_active_target
WHERE target_state_id=?1 AND transferred_at IS NULL AND released_at IS NULL) OR EXISTS(
SELECT 1 FROM managed_runtime_operations operation
WHERE operation.source_ref=?1 AND operation.stage IN ('assigned','running')
AND NOT EXISTS(SELECT 1 FROM instances instance
 WHERE operation.runtime_ref<>'' AND instance.runtime_id=operation.runtime_ref)
AND NOT EXISTS(SELECT 1 FROM instance_access access
 WHERE access.stage='retired' AND operation.runtime_ref<>''
 AND json_extract(access.binding_json,'$.RuntimeRef')=operation.runtime_ref
 AND json_extract(access.binding_json,'$.PhysicalIdentity')=operation.physical_identity))`, stateID).Scan(&held)
	return held, err
}

// readPublishedPrepareOwner traverses indexed unfinished jobs, never terminal
// task history per candidate. LEFT JOINs retain a dangling succeeded owner:
// missing or inconsistent provenance is an error, not permission to evict.
func readPublishedPrepareOwner(ctx context.Context, reader PrepareProtectionQueries, stateID string) (bool, error) {
	rows, err := reader.QueryContext(ctx, `SELECT j.prepare_kind,
 step.execution_digest,published.execution_digest,state.prepare_kind,execution.prepare_kind,
 j.lineage_ref,state.lineage_ref,j.identity_digest,state.identity_digest,
 coalesce(nullif(j.resolved_image_id,''),j.image_id),state.image_id
FROM prepare_jobs j INDEXED BY idx_prepare_jobs_status
CROSS JOIN prepare_tasks t INDEXED BY idx_prepare_tasks_job ON t.job_id=j.job_id
LEFT JOIN prepare_step_bindings step ON step.job_id=t.job_id AND step.task_id=t.task_id
LEFT JOIN states state ON state.state_id=t.output_state_id
LEFT JOIN prepare_state_bindings published ON published.state_id=state.state_id
LEFT JOIN prepare_execution_bindings execution ON execution.execution_digest=step.execution_digest
WHERE j.status IN ('queued','running','recovery_required') AND j.purpose='prepare' AND j.plan_only=0
 AND t.type='state_execute' AND t.status='succeeded' AND t.output_state_id=?`, stateID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	held := false
	for rows.Next() {
		var kind string
		var step, published, stateKind, executionKind sql.NullString
		var jobLineage, stateLineage, jobIdentity, stateIdentity, jobImage, stateImage sql.NullString
		if err := rows.Scan(&kind, &step, &published, &stateKind, &executionKind,
			&jobLineage, &stateLineage, &jobIdentity, &stateIdentity, &jobImage, &stateImage); err != nil {
			return false, err
		}
		// Current normal psql persists the succeeded output and managed identity,
		// without a generic container/session attempt. Retain that exact result;
		// never invent executor, replay or cleanup authority from its absence.
		// A partially present generic binding is still contradictory, not legacy.
		if kind == "psql" && !step.Valid && !published.Valid && !executionKind.Valid {
			if !stateKind.Valid || stateKind.String != kind || !jobLineage.Valid || jobLineage.String == "" ||
				!stateLineage.Valid || stateLineage.String != jobLineage.String ||
				!jobIdentity.Valid || jobIdentity.String == "" || !stateIdentity.Valid || stateIdentity.String != jobIdentity.String ||
				!jobImage.Valid || !stateImage.Valid || protectionImageDigest(jobImage.String) != protectionImageDigest(stateImage.String) {
				return false, fmt.Errorf("published psql ownership has inconsistent managed identity")
			}
			held = true
			continue
		}
		if !step.Valid || step.String == "" || !published.Valid || step.String != published.String ||
			!stateKind.Valid || stateKind.String != kind || !executionKind.Valid || executionKind.String != kind {
			return false, fmt.Errorf("published prepare ownership has inconsistent provenance")
		}
		held = true
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	if err := rows.Close(); err != nil {
		return false, err
	}
	return held, nil
}

// Repository aliases preserve the immutable image component used by managed
// state identity. This comparison grants retention only, never cache admission.
func protectionImageDigest(image string) string {
	if at := strings.LastIndexByte(image, '@'); at >= 0 {
		return image[at+1:]
	}
	return image
}
