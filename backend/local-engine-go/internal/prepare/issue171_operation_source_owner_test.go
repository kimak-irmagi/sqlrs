package prepare

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// Current common materialization owns a real managed operation, not a fictional
// psql container/session attempt. A published instance uses its ordinary state
// reference instead, preserving the approved recursive-force distinction.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func issue171TestManagedOperationSourceOwner(t *testing.T) {
	t.Run("clone-source/common-managed-operation", func(t *testing.T) {
		m, p, job, _, _ := newIssue174FreshWorkflow(t)
		q := m.queue.(*queue.SQLiteStore)
		tasks, err := q.ListTasks(t.Context(), "issue174-workflow")
		if err != nil {
			t.Fatal(err)
		}
		var source string
		ordinal := 0
		for _, task := range tasks {
			if task.Type == "state_execute" {
				ordinal++
				if ordinal == 2 {
					source = *task.OutputStateID
					break
				}
			}
		}
		if source == "" {
			t.Fatal("normal source prerequisite missing")
		}
		if held, err := q.IsStatePinnedForPrepare(t.Context(), source); err != nil || held {
			t.Fatal("another prepare owner masks common clone source", held, err)
		}
		owned, problem := (&taskExecutor{m: m}).startManagedRuntime(t.Context(), job, p, &TaskInput{Kind: "state", ID: source})
		if problem != nil {
			t.Fatal("common source clone failed", problem.Code)
		}
		cleanup := &jobRunner{}
		cleanup.setRuntime(owned)
		t.Cleanup(func() {
			if cleanup.getRuntime() != nil {
				_ = m.cleanupRuntime(context.WithoutCancel(t.Context()), cleanup)
			}
		})
		if held, err := q.IsStatePinnedForPrepare(t.Context(), source); err != nil || !held {
			t.Fatal("common operation lost its independent source", held, err)
		}
		if held, err := store.PrepareProtectsState(t.Context(), m.store, source); err != nil || !held {
			t.Fatal("deletion reader lost common source owner", held, err)
		}
		d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
		if err != nil {
			t.Fatal(err)
		}
		result, found, err := d.DeleteState(t.Context(), source, deletion.DeleteOptions{Force: true})
		if err != nil || !found || result.Outcome != deletion.OutcomeBlocked {
			t.Fatal("common source was removable while clone assignment lived", result, err)
		}
		entry, found, err := m.store.GetState(t.Context(), source)
		if err != nil || !found {
			t.Fatal(err)
		}
		dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, source)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
		if err != nil || string(data) != "owned baseline\n" {
			t.Fatal("common source bytes changed", err)
		}
		if err := m.cleanupRuntime(t.Context(), cleanup); err != nil {
			t.Fatal(err)
		}
		if held, err := q.IsStatePinnedForPrepare(t.Context(), source); err != nil || held {
			t.Fatal("retired common operation retained a permanent pin", held, err)
		}
		result, found, err = d.DeleteState(t.Context(), source, deletion.DeleteOptions{})
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("source removal did not converge after retirement", result, err)
		}
	})
	t.Run("published-instance/cached-managed-operation", func(t *testing.T) {
		m, p, _, _, runtime := newIssue174Workflow(t)
		m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
		m.async = false
		sequence := 0
		m.idGen = func() (string, error) {
			sequence++
			return fmt.Sprintf("issue171-operation-instance-%d", sequence), nil
		}
		m.psql = &fakePsqlRunner{output: "SELECT 1\n"}
		req := Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
		var source string
		for repeat := 0; repeat < 2; repeat++ {
			accepted, err := m.Submit(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			status, found := m.Get(accepted.JobID)
			if !found || status.Status != StatusSucceeded || status.Result == nil {
				t.Fatal("ordinary cached instance prerequisite", status.Error)
			}
			source = status.Result.StateID
		}
		var actual int
		q := m.queue.(*queue.SQLiteStore)
		entry, found, err := m.store.GetState(t.Context(), source)
		if err != nil || !found || entry.RefCount != 2 {
			t.Fatal("two ordinary instance references missing", entry.RefCount, err)
		}
		instances, err := m.store.ListInstances(t.Context(), store.InstanceFilters{StateID: source})
		if err != nil {
			t.Fatal(err)
		}
		actual = len(instances)
		if actual != 2 {
			t.Fatal("ordinary cached instances missing", actual)
		}
		if held, err := q.IsStatePinnedForPrepare(t.Context(), source); err != nil || held {
			t.Fatal("published common instance became unfinished prepare", held, err)
		}
		d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
		if err != nil {
			t.Fatal(err)
		}
		result, found, err := d.DeleteState(t.Context(), source, deletion.DeleteOptions{Recurse: true, Force: true})
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("cached ordinary instance changed approved recursive force", result, err)
		}
	})
}
