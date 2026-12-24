package prepare

import (
	"context"
	"os"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	"github.com/sqlrs/engine-local/internal/statefs"
)

// TestIssue171A07WorkingPublicationRejectsUnready revokes the exact last ready
// marker after credential activation but before reference admission. The saved
// seal and output metadata cannot substitute for present physical readiness.
// Requirements: issue171 delivery section 4A, final admission revalidation.
func TestIssue171A07WorkingPublicationRejectsUnready(t *testing.T) {
	m, p, job, db, runtime := newIssue174Workflow(t)
	base := m.managedAccess
	var target, path string
	changed := false
	m.managedAccess = &issue174AccessObserver{verify: base.Verify, ensure: func(ctx context.Context, connection dbms.ManagedConnection, password string) error {
		if err := base.EnsurePassword(ctx, connection, password); err != nil {
			return err
		}
		if err := db.QueryRowContext(ctx, "SELECT cursor_state_id FROM prepare_liquibase_sessions WHERE job_id=? AND retired_at IS NULL", job).Scan(&target); err != nil {
			return err
		}
		var err error
		path, err = m.statefs.StateDir(m.stateStoreRoot, p.effectiveImageID(), target)
		if err != nil {
			return err
		}
		if err := os.Remove(statefs.PublishedMarkerPath(path, "copy")); err != nil {
			return err
		}
		changed = true
		return nil
	}}
	if result := runIssue174Workflow(t, m, p, job); result != preparecost.Failed || !changed || runtime.invocations != 3 || runtime.passwords != 1 {
		t.Fatal("readiness revocation did not reach final reference admission", result, changed, runtime.invocations, runtime.passwords)
	}
	status, found := m.Get(job)
	if !found || status.Status != "recovery_required" || status.Result != nil {
		t.Fatal("unready output became a user result", status.Status)
	}
	var instances int
	if err := db.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil || instances != 0 {
		t.Fatal("unready output acquired an instance reference", instances, err)
	}
	if _, found, err := m.store.GetState(t.Context(), target); err != nil || !found {
		t.Fatal("failed admission erased original state metadata", found, err)
	}
	if statefs.VerifyPublishedMarker(path, "copy") == nil || len(runtime.databases) != 1 || len(runtime.containers) != 1 {
		t.Fatal("failed admission restored readiness or discarded original owned resources")
	}
	var published int
	if err := db.QueryRow("SELECT count(*) FROM prepare_tasks WHERE job_id=? AND type='state_execute' AND status=?", job, StatusSucceeded).Scan(&published); err != nil || published != 3 {
		t.Fatal("failed instance admission lost succeeded migration outputs", published, err)
	}
	q := m.queue.(*queue.SQLiteStore)
	if protected, err := q.IsStatePinnedForPrepare(t.Context(), target); err != nil || !protected {
		t.Fatal("unready output lost unfinished prepare protection", protected, err)
	}
}
