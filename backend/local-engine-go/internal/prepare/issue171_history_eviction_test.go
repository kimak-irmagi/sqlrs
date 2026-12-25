package prepare

import (
	"context"
	"database/sql"
	"os"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// B08 uses two complete normal producers, accepted public cancellation and
// actual public removal. A released selection grants no new target lifetime;
// its immutable historical reader must survive legitimate target eviction.
// Requirements: issue171 delivery plan section 4B, RF01/CS08.
func TestIssue171B08HistoryAfterTargetEviction(t *testing.T) {
	m, p, job, db, r := newIssue174Workflow(t)
	base := m.queue.(*queue.SQLiteStore)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runner := m.registerRunner(job, cancel)
	defer func() { close(runner.done); m.unregisterRunner(job) }()
	accepted := 0
	m.queue = &issue171CancellationOrder{SQLiteStore: base, job: job, cut: "cancellation-before-transfer/selection", arrive: func() {
		_, found, ok, err := m.Cancel(job)
		if err != nil || !found || !ok {
			t.Fatal("public cancellation failed", err)
		}
		accepted++
	}}
	var donorResult *Result
	triggered := false
	r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
		if triggered || id.JobID != job || id.TaskID != "execute-2" {
			return
		}
		triggered = true
		donorJob := job + "-history-donor"
		donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
		if outcome := runIssue174Workflow(t, m, donor, donorJob); outcome != preparecost.Succeeded {
			t.Fatal("real donor failed", outcome)
		}
		status, found := m.Get(donorJob)
		if !found || status.Result == nil {
			t.Fatal("real donor result missing")
		}
		donorResult = status.Result
	}
	if outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, runner, p, job); outcome != preparecost.Cancelled || accepted != 1 || donorResult == nil {
		t.Fatal("real released history not established", outcome, accepted)
	}
	history, found, err := base.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-2", 1)
	if err != nil || !found || history.Selection.TargetStateID != donorResult.StateID || history.Selection.ReleasedAt == nil || history.Selection.TransferredAt != nil || history.Release == nil || history.OriginalInvocation.Completion == nil || history.OriginalInvocation.Completion.ExitCode != 0 {
		t.Fatal("real immutable history unavailable", err)
	}
	held, err := base.IsStatePinnedForPrepare(t.Context(), donorResult.StateID)
	if err != nil || held {
		t.Fatal("released history still pins target", held, err)
	}
	entry, found, err := m.store.GetState(t.Context(), donorResult.StateID)
	if err != nil || !found || entry.RefCount != 1 {
		t.Fatal("donor instance prerequisite", err, entry.RefCount)
	}
	dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, entry.StateID)
	if err != nil {
		t.Fatal(err)
	}
	d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
	if err != nil {
		t.Fatal(err)
	}
	result, found, err := d.DeleteInstance(t.Context(), donorResult.InstanceID, deletion.DeleteOptions{})
	if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
		t.Fatal("ordinary donor instance not removed", err)
	}
	result, found, err = d.DeleteState(t.Context(), donorResult.StateID, deletion.DeleteOptions{})
	if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
		t.Fatal("unowned target was not lawfully evicted", err, result)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("target bytes remain", err)
	}
	if _, found, err := m.store.GetState(t.Context(), donorResult.StateID); err != nil || found {
		t.Fatal("target metadata remains", err)
	}
	var file string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
		t.Fatal(err)
	}
	before := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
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
		observed, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, "execute-2", 1)
		if err != nil || !found || !reflect.DeepEqual(observed, history) {
			t.Fatal("eviction changed retained history", err)
		}
		if held, err := q.IsStatePinnedForPrepare(t.Context(), donorResult.StateID); err != nil || held {
			t.Fatal("historical read reactivated protection", held, err)
		}
		if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
			t.Fatal("historical read changed durable rows")
		}
		if err := peer.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
