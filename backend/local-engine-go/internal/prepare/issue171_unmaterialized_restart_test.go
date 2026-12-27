package prepare

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

type issue171UnmaterializedRetirementCut struct {
	*queue.SQLiteStore
	hits int
}

func (q *issue171UnmaterializedRetirementCut) RetireUnmaterializedLiquibaseFailureSession(context.Context, queue.FinalizationSnapshot, queue.LiquibaseSessionRecord, func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error, string) error {
	q.hits++
	return errors.New("test: unmaterialized retirement not submitted")
}

// Reopening the deployment is distinct from killed-process evidence. This B06
// case requires a real normal admitted successor and original selected failure;
// a physical obstruction survives two opens before repair without mutable inputs.
// Requirements: issue171 delivery sections 4B/4C, B06/JF05 and C01 known outcome.
func TestIssue171B06UnmaterializedRestart(t *testing.T) {
	m, p, job, db, runtime := newIssue174Workflow(t)
	truth := m.queue.(*queue.SQLiteStore)
	cut := &issue171UnmaterializedRetirementCut{SQLiteStore: truth}
	var file string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
		t.Fatal(err)
	}
	triggered := false
	runtime.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
		if triggered || id.JobID != job || id.TaskID != "execute-1" {
			return
		}
		triggered = true
		donorJob := job + "-restart-donor"
		donor := admitIssue174WorkflowAgain(t, m, p, donorJob, "prepare")
		if runIssue174Workflow(t, m, donor, donorJob) != preparecost.Succeeded {
			t.Fatal("normal donor failed")
		}
		status, found := m.Get(donorJob)
		if !found || status.Result == nil {
			t.Fatal("donor missing")
		}
		d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
		if err != nil {
			t.Fatal(err)
		}
		result, found, err := d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("donor instance removal", err)
		}
		result, found, err = d.DeleteState(t.Context(), status.Result.StateID, deletion.DeleteOptions{})
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("donor SQL3 removal", err)
		}
	}
	var selected queue.FinalizationSnapshot
	var nextClone queue.ClonePlan
	observer := &issue171RetiredHistoryObserver{SQLiteStore: truth, job: job, before: func(queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, *queue.LiquibaseSessionLaunch, string) {
	}, after: func(s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, next *queue.LiquibaseSessionLaunch, at string) {
		if next == nil || next.FirstTaskID != "execute-2" || i.Attempt.TaskID != "execute-1" {
			t.Fatal("actual planned successor missing")
		}
		var err error
		selected, err = truth.SelectLiquibaseJobFailure(t.Context(), job, finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "storage_unavailable", Message: "application storage failure"}}, at)
		if err != nil {
			t.Fatal(err)
		}
		nextClone = next.Clone
	}}
	// Compose only the normal handoff observer and pre-effect retirement cut.
	m.queue = &issue171UnmaterializedRestartQueue{issue171RetiredHistoryObserver: observer, cut: cut}
	if runIssue174Workflow(t, m, p, job) != preparecost.Failed || !triggered || cut.hits != 1 {
		t.Fatal("normal retirement cut missing", cut.hits)
	}
	status, found := m.Get(job)
	if !found || status.Status != "recovery_required" {
		t.Fatal("cut lost nonterminal owner", status.Status)
	}
	m.queue = truth
	if err := os.Remove(filepath.Join(p.request.WorkDir, "changelog.sql")); err != nil {
		t.Fatal(err)
	}
	m.containerLiquibase.Sources = inputbundle.Store{}
	m.containerLiquibase.Images, m.containerLiquibase.Drivers = nil, nil
	capacityCalls := 0
	overrideCapacitySignals(t, func(string) (int64, int64, error) { capacityCalls++; return 0, 0, errors.New("capacity unavailable") }, func(string) (int64, error) { return 0, nil })
	directory := filepath.Join(m.stateStoreRoot, filepath.FromSlash(nextClone.Ref))
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	before := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
	starts, calls, passwords := runtime.starts, runtime.invocations, runtime.passwords
	for reopen := 0; reopen < 2; reopen++ {
		fresh, _ := issue171ReopenPrepare(t, m, file)
		if err := fresh.Recover(t.Context()); err != nil {
			t.Fatal(err)
		}
		status, found := fresh.Get(job)
		if !found || status.Status != "recovery_required" || !reflect.DeepEqual(before, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
			t.Fatal("unrepaired restart changed retained owner", reopen, status.Status)
		}
		m = fresh
	}
	if err := os.Remove(directory); err != nil {
		t.Fatal(err)
	}
	fresh, _ := issue171ReopenPrepare(t, m, file)
	if err := fresh.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	status, found = fresh.Get(job)
	if !found || status.Status != StatusFailed || status.Error == nil || status.Error.Code != "storage_unavailable" || status.Result != nil {
		t.Fatal("known successor retirement did not recover original failure", status.Status, status.Error)
	}
	intent, found, err := truth.LoadFinalization(t.Context(), job)
	if err != nil || !found || intent.Digest != selected.Digest || intent.CanonicalJSON != selected.CanonicalJSON || intent.CreatedAt != selected.CreatedAt {
		t.Fatal("restart replaced selected outcome", err)
	}
	if capacityCalls != 0 || runtime.starts != starts || runtime.invocations != calls || runtime.passwords != passwords || len(runtime.databases) != 0 || len(runtime.containers) != 0 {
		t.Fatal("known cleanup used fresh preparation or retained temporary resources")
	}
	completed := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
	for reopen := 0; reopen < 2; reopen++ {
		again, _ := issue171ReopenPrepare(t, fresh, file)
		if err := again.Recover(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(completed, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
			t.Fatal("completed reopen changed terminal history")
		}
	}
}

type issue171UnmaterializedRestartQueue struct {
	*issue171RetiredHistoryObserver
	cut *issue171UnmaterializedRetirementCut
}

func (q *issue171UnmaterializedRestartQueue) RetireUnmaterializedLiquibaseFailureSession(ctx context.Context, i queue.FinalizationSnapshot, s queue.LiquibaseSessionRecord, v func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error, at string) error {
	return q.cut.RetireUnmaterializedLiquibaseFailureSession(ctx, i, s, v, at)
}
