package prepare

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/store"
	storesqlite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// Completed jobs release their extra output pins, not retained foreign-key
// references. Both cases use complete default normal histories and actual
// publication/retirement writers; no row is damaged to isolate the owner.
// Requirements: issue171 delivery plan §4A, A03/CC04 independent source lifetimes.
func issue171TestRetainedSourceOwners(t *testing.T) {
	t.Run("clone-source/retained-history", func(t *testing.T) {
		m, p, job, db, _ := newIssue174FreshWorkflow(t)
		q := m.queue.(*queue.SQLiteStore)
		cold, err := q.ListTasks(t.Context(), "issue174-workflow")
		if err != nil {
			t.Fatal(err)
		}
		var source string
		ordinal := 0
		for _, task := range cold {
			if task.Type == "state_execute" {
				ordinal++
				if ordinal == 2 {
					source = *task.OutputStateID
				}
			}
		}
		if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded {
			status, _ := m.Get(job)
			t.Fatal("real suffix did not complete", outcome, status.Error)
		}
		var clones, restores, active int
		if err := db.QueryRow(`SELECT
(SELECT count(*) FROM prepare_clones WHERE source_state_id=?1 AND phase='released'),
(SELECT count(*) FROM prepare_liquibase_cache_restores WHERE state_id=?1),
(SELECT count(*) FROM prepare_jobs j JOIN prepare_tasks t USING(job_id) WHERE t.output_state_id=?1 AND t.type='state_execute' AND t.status='succeeded' AND j.status IN ('queued','running','recovery_required'))`, source).Scan(&clones, &restores, &active); err != nil {
			t.Fatal(err)
		}
		if source == "" || clones != 1 || restores != 0 || active != 0 {
			t.Fatal("retained clone source is masked or not real", clones, restores, active)
		}
		issue171AssertRetainedSource(t, m, db, source)
	})
	t.Run("restore-source/retained-history", func(t *testing.T) {
		m, p, job, db, r := newIssue174Workflow(t)
		q := m.queue.(*queue.SQLiteStore)
		donorJob := job + "-retained-restore-donor"
		triggered := false
		r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
			if triggered || id.JobID != job || id.TaskID != "execute-2" {
				return
			}
			triggered = true
			donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
			if outcome := runIssue174Workflow(t, m, donor, donorJob); outcome != preparecost.Succeeded {
				status, _ := m.Get(donorJob)
				t.Fatal("independent final donor failed", outcome, status.Error)
			}
		}
		if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded || !triggered {
			status, _ := m.Get(job)
			t.Fatal("real final handoff did not complete", outcome, status.Error)
		}
		status, found := m.Get(job)
		if !found || status.Result == nil {
			t.Fatal("normal final result missing")
		}
		source := status.Result.StateID
		d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
		if err != nil {
			t.Fatal(err)
		}
		instances, err := m.store.ListInstances(t.Context(), store.InstanceFilters{StateID: source})
		if err != nil || len(instances) != 2 {
			t.Fatal("normal independent instances missing", err)
		}
		for _, instance := range instances {
			result, found, err := d.DeleteInstance(t.Context(), instance.InstanceID, deletion.DeleteOptions{})
			if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
				t.Fatal("lawful ordinary instance retirement failed", err)
			}
		}
		var clones, restores, active, selections int
		if err := db.QueryRow(`SELECT
(SELECT count(*) FROM prepare_clones WHERE source_state_id=?1),
(SELECT count(*) FROM prepare_liquibase_cache_restores WHERE state_id=?1 AND restore_phase='abandoned'),
(SELECT count(*) FROM prepare_jobs j JOIN prepare_tasks t USING(job_id) WHERE t.output_state_id=?1 AND t.type='state_execute' AND t.status='succeeded' AND j.status IN ('queued','running','recovery_required')),
(SELECT count(*) FROM prepare_liquibase_cache_selections WHERE target_state_id=?1 AND transferred_at IS NULL AND released_at IS NULL)`, source).Scan(&clones, &restores, &active, &selections); err != nil {
			t.Fatal(err)
		}
		if clones != 0 || restores != 1 || active != 0 || selections != 0 {
			t.Fatal("restore-history source is masked or not real", clones, restores, active, selections)
		}
		// Both published instances are already gone; their exact retired access
		// tombstones must not mask this independently retained restore reference.
		if _, found, err := q.LoadLiquibaseCacheTarget(t.Context(), job, "execute-2", 1); err != nil || !found {
			t.Fatal("transferred selection history missing", err)
		}
		issue171AssertRetainedSource(t, m, db, source)
	})
}

// Two actual file opens exercise the queue and deletion readers independently.
// A public forced removal must refuse before marker/byte destruction or native
// instance retirement; the full journal and source payload stay unchanged.
func issue171AssertRetainedSource(t *testing.T, m *PrepareService, db *sql.DB, source string) {
	t.Helper()
	entry, found, err := m.store.GetState(t.Context(), source)
	if err != nil || !found || entry.RefCount != 0 {
		t.Fatal("independent source prerequisite", entry.RefCount, err)
	}
	dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, source)
	if err != nil {
		t.Fatal(err)
	}
	before := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
	var file string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
		t.Fatal(err)
	}
	for reopen := 0; reopen < 2; reopen++ {
		peer, err := sql.Open("sqlite", file)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = peer.Close() })
		q, err := queue.New(peer)
		if err != nil {
			t.Fatal(err)
		}
		st, err := storesqlite.New(peer)
		if err != nil {
			t.Fatal(err)
		}
		held, err := q.IsStatePinnedForPrepare(t.Context(), source)
		if err != nil || !held {
			t.Fatal("queue lost retained source reference", held, err)
		}
		held, err = st.StateProtectedByPrepare(t.Context(), source)
		if err != nil || !held {
			t.Fatal("deletion reader lost retained source reference", held, err)
		}
		if err := peer.Close(); err != nil {
			t.Fatal(err)
		}
	}
	d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
	if err != nil {
		t.Fatal(err)
	}
	result, found, err := d.DeleteState(t.Context(), source, deletion.DeleteOptions{Recurse: true, Force: true})
	if err != nil || !found || result.Outcome != deletion.OutcomeBlocked {
		t.Fatal("retained source was destructively admitted", result, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
	if err != nil || string(data) != "owned baseline\n" {
		t.Fatal("retained source bytes changed", err)
	}
	if !reflect.DeepEqual(before, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
		t.Fatal("retained-source refusal changed persistent history")
	}
}
