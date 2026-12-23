package prepare

import (
	"context"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/store"
)

// A03/CC04: a published instance owns its state independently of a completed
// job's output pin. The real managed service publishes it; runtime observations
// are metadata doubles, not native PostgreSQL evidence.
// See docs/architecture/issue171-delivery-plan-2026-12-13.md §4A.
func TestIssue171A03IndependentProtection(t *testing.T) {
	t.Run("published-instance", func(t *testing.T) {
		m, p, _, db, runtime := newIssue174Workflow(t)
		m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
		m.async = false
		sql := &fakePsqlRunner{output: "SELECT 1\n"}
		m.psql = sql
		accepted, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
		if err != nil {
			t.Fatal(err)
		}
		status, ok := m.Get(accepted.JobID)
		if !ok || status.Status != StatusSucceeded || status.Result == nil || len(sql.runs) != 1 {
			t.Fatal("normal published-instance prerequisite failed", status.Error)
		}
		instance, found, err := m.store.GetInstance(t.Context(), status.Result.InstanceID)
		if err != nil || !found || instance.StateID != status.Result.StateID {
			t.Fatal("literal published instance identity missing", err)
		}
		peer := issue174ManagerPeer(t, db)
		before := issue174ManagerInventory(t, peer)
		var active int
		if err := peer.QueryRow(`SELECT count(*) FROM prepare_tasks t JOIN prepare_jobs j USING(job_id)
WHERE t.output_state_id=? AND t.type='state_execute' AND t.status='succeeded'
AND j.status IN ('queued','running','recovery_required') AND j.purpose='prepare' AND j.plan_only=0`, instance.StateID).Scan(&active); err != nil || active != 0 {
			t.Fatal("fixture masks independent instance ownership", err, active)
		}
		held, err := store.PrepareProtectsState(t.Context(), m.store, instance.StateID)
		if err != nil || held {
			t.Fatal("ordinary instance incorrectly became unfinished prepare ownership", held, err)
		}
		reader, ok := m.queue.(interface {
			IsStatePinnedForPrepare(context.Context, string) (bool, error)
		})
		if !ok {
			t.Fatal("queue protection reader unavailable")
		}
		held, err = reader.IsStatePinnedForPrepare(t.Context(), instance.StateID)
		if err != nil || held {
			t.Fatal("queue and deletion protection disagree", held, err)
		}
		entry, found, err := m.store.GetState(t.Context(), instance.StateID)
		if err != nil || !found || entry.RefCount <= 0 {
			t.Fatal("published instance has no actual state reference", entry.RefCount, err)
		}
		candidates, blocked, _, err := m.listEvictionCandidates(t.Context(), capacitySettings{})
		if err != nil || blocked == 0 {
			t.Fatal("instance reference did not block automatic eviction", blocked, err)
		}
		for _, candidate := range candidates {
			if candidate.StateID == instance.StateID {
				t.Fatal("automatic eviction admitted an ordinary instance's state")
			}
		}
		if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
			t.Fatal("read-only pin check changed other ownership")
		}
	})
	issue171TestIndependentSourceOwners(t)
	issue171TestActiveSelectionOwner(t)
	issue171TestUnfinishedPsqlOutput(t)
	issue171TestManagedOperationSourceOwner(t)
	issue171TestRetainedSourceOwners(t)
}
