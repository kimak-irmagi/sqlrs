//go:build liquibase_search_path_native

package prepare

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

type nativeSessionContainer struct {
	ID     string `json:"Id"`
	Name   string `json:"Name"`
	Mounts []struct {
		Source string `json:"Source"`
	} `json:"Mounts"`
	State struct {
		Status    string `json:"Status"`
		ExitCode  int    `json:"ExitCode"`
		OOMKilled bool   `json:"OOMKilled"`
	} `json:"State"`
}

type prepareStateDeletionGuard interface {
	GuardStateDeletion(context.Context, string, func() error) (bool, error)
}

// explicitDeletionManager uses the real prepare-owned callback when present.
// The pre-implementation RED still executes the former deletion route, rather
// than failing only because a new option or method has not been declared.
func explicitDeletionManager(t *testing.T, m *PrepareService, includeFence bool) *deletion.Manager {
	t.Helper()
	opts := deletion.Options{Store: m.store, Access: m.access, Runtime: m.runtime, StateFS: m.statefs, StateStoreRoot: m.stateStoreRoot}
	if includeFence {
		if owner, ok := any(m).(prepareStateDeletionGuard); ok {
			field := reflect.ValueOf(&opts).Elem().FieldByName("StateDeletionFence")
			if !field.IsValid() || !field.CanSet() || field.Type() != reflect.TypeOf(owner.GuardStateDeletion) {
				t.Fatal("deletion option does not carry the exact prepare-owned fence")
			}
			field.Set(reflect.ValueOf(owner.GuardStateDeletion))
		}
	}
	manager, err := deletion.NewManager(opts)
	if err != nil {
		t.Fatal(err)
	}
	return manager
}

// Read every actual Docker ID, independently of the engine name/label filter.
// Only minimal ownership metadata is decoded; inspect environments and secrets
// never appear in test output. A failed observation is never absence.
func nativeSessionContainerInventory(t *testing.T, ctx context.Context) map[string]nativeSessionContainer {
	t.Helper()
	output, err := runDockerE2ECommand(ctx, "container", "ls", "-a", "--no-trunc", "--format", "{{.ID}}")
	if err != nil {
		t.Fatal("native container inventory unavailable")
	}
	result := make(map[string]nativeSessionContainer)
	for _, id := range strings.Fields(string(output)) {
		if _, err := hex.DecodeString(id); err != nil || len(id) != 64 {
			t.Fatal("invalid actual Docker inventory ID")
		}
		encoded, err := runDockerE2ECommand(ctx, "container", "inspect", id)
		if err != nil {
			remaining, listErr := runDockerE2ECommand(ctx, "container", "ls", "-a", "--no-trunc", "--filter", "id="+id, "--format", "{{.ID}}")
			if listErr == nil && len(strings.Fields(string(remaining))) == 0 {
				continue
			}
			t.Fatal("exact native container observation unavailable", id)
		}
		var inspected []nativeSessionContainer
		if err := json.Unmarshal(encoded, &inspected); err != nil || len(inspected) != 1 || inspected[0].ID != id {
			t.Fatal("native container inventory identity differs", id)
		}
		result[id] = inspected[0]
	}
	return result
}

func (c nativeSessionContainer) within(root string) bool {
	for _, mount := range c.Mounts {
		if filepath.IsAbs(mount.Source) && isWithin(root, mount.Source) {
			return true
		}
	}
	return false
}

// Common native acceptance oracle for the three successful cache paths.
// BEFORE fallback cleanup, executors and untransferred DBs must be absent.
// A live historical clone requires the exact delivered handoff receipt (E16,
// issue173-native-handoff-observer-alignment-2026-12-06.md).
// and independently enumerated owned containers must be exactly the published
// user instances. Normal product instance deletion must then leave none. This
// supplements, never replaces, each existing SQL/reuse/recovery assertion.
func assertSuccessfulLiquibaseContainerRetirement(t *testing.T, f *searchEngineNativeState) {
	t.Helper()
	ctx, cancel := context.WithTimeout(f.ctx, 3*time.Minute)
	defer cancel()
	var unfinished int
	if err := f.db.QueryRowContext(ctx, `SELECT count(*) FROM prepare_jobs WHERE status NOT IN ('succeeded','failed')`).Scan(&unfinished); err != nil || unfinished != 0 {
		t.Fatal("successful fixture still has unfinished jobs", unfinished, err)
	}
	inventory := nativeSessionContainerInventory(t, ctx)
	rows, err := f.db.QueryContext(ctx, `SELECT runner_id,planned_runner_name FROM prepare_liquibase_sessions
UNION ALL SELECT executor_id,planned_executor_name FROM prepare_step_attempts`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, name sql.NullString
		if err := rows.Scan(&id, &name); err != nil {
			t.Fatal(err)
		}
		for actualID, container := range inventory {
			if id.Valid && id.String == actualID || name.Valid && name.String != "" && name.String == strings.TrimPrefix(container.Name, "/") {
				t.Error("historical runner/executor leaked before fallback cleanup", actualID)
			}
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	instances, err := f.m.store.ListInstances(ctx, store.InstanceFilters{})
	if err != nil || len(instances) == 0 {
		t.Fatal("successful fixture has no published native instances", err)
	}
	allowed := make(map[string]bool)
	for _, instance := range instances {
		if instance.RuntimeID == nil || instance.RuntimeDir == nil || !isWithin(f.m.stateStoreRoot, *instance.RuntimeDir) {
			t.Fatal("published instance lacks exact test-owned physical locator")
		}
		access, err := f.m.access.Lookup(ctx, instance.InstanceID)
		if err != nil || access.RuntimeBinding.RuntimeRef != *instance.RuntimeID {
			t.Fatal("published instance ownership differs", err)
		}
		if _, err := f.rt.InspectManaged(ctx, access.RuntimeBinding); err != nil {
			t.Fatal("published native instance labels/identity are unproved")
		}
		container, found := inventory[*instance.RuntimeID]
		if !found || !container.within(f.m.stateStoreRoot) || !isDockerE2ERuntimeName(container.Name) || allowed[*instance.RuntimeID] {
			t.Fatal("published instance not independently observed as exact owned container")
		}
		allowed[*instance.RuntimeID] = true
	}
	// Read clone identities before querying receipts: the fixture uses the actual
	// SQLite owner, so no nested query retains an open rows cursor.
	clones, err := f.db.QueryContext(ctx, `SELECT job_id,clone_id,db_runtime_id,planned_db_runtime_name FROM prepare_clones`)
	if err != nil {
		t.Fatal(err)
	}
	type historicalClone struct {
		job, clone string
		id, name   sql.NullString
	}
	var historical []historicalClone
	for clones.Next() {
		var clone historicalClone
		if err := clones.Scan(&clone.job, &clone.clone, &clone.id, &clone.name); err != nil {
			t.Fatal(err)
		}
		historical = append(historical, clone)
	}
	if err := clones.Err(); err != nil {
		t.Fatal(err)
	}
	if err := clones.Close(); err != nil {
		t.Fatal(err)
	}
	for _, clone := range historical {
		for id, container := range inventory {
			if !(clone.id.Valid && clone.id.String == id || clone.name.Valid && clone.name.String != "" && clone.name.String == strings.TrimPrefix(container.Name, "/")) {
				continue
			}
			if !allowed[id] || !clone.id.Valid || clone.id.String != id {
				t.Error("historical DB survived without exact published runtime", id)
				continue
			}
			var instance, state, operation, directory, source, digest string
			err := f.db.QueryRowContext(ctx, `SELECT d.handoff_instance_id,d.handoff_state_id,d.handoff_operation_ref,d.handoff_runtime_dir,s.start_id,d.handoff_outcome_digest
FROM prepare_liquibase_session_disposals d
JOIN prepare_liquibase_sessions s ON s.session_id=d.session_id
JOIN prepare_clones c ON c.clone_id=s.clone_id AND c.job_id=s.job_id
JOIN prepare_liquibase_job_finalizations f ON f.job_id=d.handoff_job_id
JOIN prepare_jobs j ON j.job_id=f.job_id
JOIN instances i ON i.instance_id=d.handoff_instance_id
JOIN managed_runtime_operations o ON o.operation_ref=d.handoff_operation_ref
WHERE c.job_id=? AND c.clone_id=? AND c.db_runtime_id=?
AND d.reason='instance_transferred' AND d.handoff_job_id=s.job_id
AND d.db_runtime_id=c.db_runtime_id AND d.runner_id=s.runner_id
AND d.authority_ref=d.handoff_outcome_digest AND d.handoff_outcome_digest<>''
AND f.outcome_kind='prepare_success' AND f.outcome_digest=d.handoff_outcome_digest
AND f.instance_pin IS NULL AND f.projections_removed_at IS NOT NULL
AND j.status='succeeded' AND j.finished_at IS NOT NULL AND j.error_json IS NULL
AND f.instance_id=i.instance_id
AND f.final_state_id=i.state_id AND d.handoff_state_id=i.state_id
AND i.runtime_id=d.db_runtime_id AND i.runtime_dir=d.handoff_runtime_dir
AND o.runtime_ref=i.runtime_id AND o.target_path=i.runtime_dir AND o.source_ref=s.start_id AND o.stage='running'
AND c.phase='released' AND s.runner_phase='retired' AND s.retired_at IS NOT NULL
AND s.db_phase='running' AND s.cursor_state_id IS NULL AND s.cursor_image_id IS NULL
AND d.runner_absent_at IS NOT NULL AND d.db_absent_at IS NULL
AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_capture_slots slots WHERE slots.session_id=s.session_id)`, clone.job, clone.clone, id).Scan(&instance, &state, &operation, &directory, &source, &digest)
			if err != nil {
				t.Error("historical DB lacks exact retired transfer receipt", id, err)
				continue
			}
			var exact int
			if err := f.db.QueryRowContext(ctx, `SELECT count(*) FROM prepare_liquibase_session_disposals d JOIN prepare_liquibase_sessions s USING(session_id) WHERE s.job_id=? AND s.clone_id=? AND d.db_runtime_id=?`, clone.job, clone.clone, id).Scan(&exact); err != nil || exact != 1 {
				t.Error("historical DB transfer receipt is ambiguous", id, exact, err)
				continue
			}
			access, op, err := f.m.access.ResumePublication(ctx, instance)
			if err != nil || access.RuntimeRef != id || op.Ref != operation || op.Target != directory || op.Source != source {
				t.Error("historical DB transfer differs from live access owner", id, err)
			}
			// Load through the real queue reader to verify the canonical selected
			// payload/digest as well as SQL's duplicated instance/state references.
			q, ok := f.m.queue.(*queue.SQLiteStore)
			if !ok {
				t.Fatal("native fixture lost actual finalization reader")
			}
			intent, found, err := q.LoadFinalization(ctx, clone.job)
			if err != nil || !found || intent.Outcome.Prepare == nil || intent.Digest != digest || intent.Outcome.Prepare.InstanceID != instance || intent.Outcome.Prepare.StateID != state || intent.InstancePin != "" || intent.ProjectionsRemovedAt == "" {
				t.Error("historical DB finalization or terminal pin discharge differs", id, err)
			}
			var result string
			if err := f.db.QueryRowContext(ctx, `SELECT result_json FROM prepare_jobs WHERE job_id=? AND status='succeeded'`, clone.job).Scan(&result); err != nil {
				t.Fatal(err)
			}
			var selected struct {
				InstanceID string `json:"instance_id"`
				StateID    string `json:"state_id"`
			}
			if err := json.Unmarshal([]byte(result), &selected); err != nil || selected.InstanceID != instance || selected.StateID != state {
				t.Error("historical DB terminal result differs from transfer", id, err)
			}
		}
	}
	for id, container := range inventory {
		if container.within(f.m.stateStoreRoot) && !allowed[id] {
			t.Error("unpublished test-owned container leaked before fallback cleanup", id)
		}
	}
	manager := explicitDeletionManager(t, f.m, true)
	for _, instance := range instances {
		result, found, err := manager.DeleteInstance(ctx, instance.InstanceID, deletion.DeleteOptions{})
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("normal product deletion failed for published test instance", found, result.Outcome, err)
		}
	}
	after := nativeSessionContainerInventory(t, ctx)
	for id, container := range after {
		if container.within(f.m.stateStoreRoot) || allowed[id] {
			t.Error("normal instance/job completion left owned container before fallback cleanup", id)
		}
	}
}
func isDockerE2ERuntimeName(name string) bool {
	for _, prefix := range []string{"/sqlrs-step-", "/sqlrs-db-", "/sqlrs-lb-", "/sqlrs-managed-physical_"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// runDockerE2ECommand keeps Docker diagnostics local to the integration test.
func runDockerE2ECommand(ctx context.Context, args ...string) ([]byte, error) {
	output, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("docker %s failed: %w: %s", args[0], err, strings.TrimSpace(string(output)))
	}
	return output, nil
}
