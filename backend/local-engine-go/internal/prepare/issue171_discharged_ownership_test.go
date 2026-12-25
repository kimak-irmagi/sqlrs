package prepare

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

type issue171ActiveHistoryCut struct {
	*queue.SQLiteStore
	job string
}

func (q *issue171ActiveHistoryCut) SaveLiquibaseSessionCacheDisposal(ctx context.Context, session queue.LiquibaseSessionRecord, invocation queue.LiquibaseInvocationRecord, at string) error {
	if err := q.SQLiteStore.SaveLiquibaseSessionCacheDisposal(ctx, session, invocation, at); err != nil {
		return err
	}
	if session.JobID == q.job {
		return errors.New("test: retain real active selection before physical disposal")
	}
	return nil
}

type issue171DischargedFixture struct {
	m             *PrepareService
	p             preparedRequest
	db            *sql.DB
	q             *queue.SQLiteStore
	job, donorJob string
	selectionTask string
	target, dir   string
	history       queue.LiquibaseCacheSelectionHistory
	donor, result *Result
	d             *deletion.Manager
}

// Every fixture starts two complete ordinary producers. Only the exact active
// selection cut or accepted cancellation is observed; no ownership/state/history
// row is manufactured. The runtime double supplies ordinary, not native proof.
func newIssue171DischargedFixture(t *testing.T, mode string) *issue171DischargedFixture {
	t.Helper()
	m, p, job, db, runtime := newIssue174Workflow(t)
	f := &issue171DischargedFixture{m: m, p: p, db: db, q: m.queue.(*queue.SQLiteStore), job: job, donorJob: job + "-discharged-donor"}
	f.selectionTask = "execute-2"
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runner := m.registerRunner(job, cancel)
	defer func() { close(runner.done); m.unregisterRunner(job) }()
	if mode == "released" {
		m.queue = &issue171CancellationOrder{SQLiteStore: f.q, job: job, cut: "cancellation-before-transfer/selection", arrive: func() {
			_, found, accepted, err := m.Cancel(job)
			if err != nil || !found || !accepted {
				t.Fatal("real history cancellation admission failed", found, accepted, err)
			}
		}}
	} else if mode == "active" {
		m.queue = &issue171ActiveHistoryCut{SQLiteStore: f.q, job: job}
	}
	triggered := false
	runtime.afterInvoke = func(identity engineRuntime.StepCaptureIdentity) {
		if triggered || identity.JobID != job || identity.TaskID != f.selectionTask {
			return
		}
		triggered = true
		donor := admitIssue174WorkflowAgain(t, m, p, f.donorJob, "prepare")
		if outcome := runIssue174Workflow(t, m, donor, f.donorJob); outcome != preparecost.Succeeded {
			t.Fatal("independent history donor failed", outcome)
		}
		status, found := m.Get(f.donorJob)
		if !found || status.Result == nil {
			t.Fatal("independent history donor has no genuine result")
		}
		f.donor = status.Result
	}
	outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, runner, p, job)
	want := preparecost.Succeeded
	if mode == "released" {
		want = preparecost.Cancelled
	} else if mode == "active" {
		want = preparecost.Failed
	}
	if outcome != want || f.donor == nil {
		t.Fatal("real selection lifecycle prerequisite failed", mode, outcome)
	}
	m.queue = f.q
	status, found := m.Get(job)
	if !found {
		t.Fatal("original job missing")
	}
	f.result, f.target = status.Result, f.donor.StateID
	var err error
	f.history, found, err = f.q.LoadLiquibaseCacheSelectionHistory(t.Context(), job, f.selectionTask, 1)
	if err != nil || !found || f.history.Selection.TargetStateID != f.target {
		t.Fatal("real selection history missing", found, err)
	}
	entry, found, err := m.store.GetState(t.Context(), f.target)
	if err != nil || !found {
		t.Fatal("real immutable target missing", found, err)
	}
	f.dir, err = m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, f.target)
	if err != nil {
		t.Fatal(err)
	}
	f.d, err = deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *issue171DischargedFixture) removeInstances(t *testing.T, keepDonor bool) {
	t.Helper()
	var instances []string
	if f.result != nil {
		instances = append(instances, f.result.InstanceID)
	}
	if !keepDonor {
		instances = append(instances, f.donor.InstanceID)
	}
	for _, id := range instances {
		result, found, err := f.d.DeleteInstance(t.Context(), id, deletion.DeleteOptions{})
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("ordinary instance retirement failed", found, result.Outcome, err)
		}
	}
}

// TestIssue171B10DischargedOwnership distinguishes retained selection history
// from independently live ownership. Actual guards reject active mutation;
// authorized terminal history deletion must preserve cache and another owner.
// Remaining task/clone/restore isolation cases are separate programme obligations.
// Requirements: issue171 delivery section 4B, B10/CS08/LC19.
func TestIssue171B10DischargedOwnership(t *testing.T) {
	for _, variant := range []string{"transferred-restore-owner-retained", "released-history-alone", "independent-instance-owner", "independent-assigned-source-owner", "retarget-active-rejected", "delete-active-row-rejected", "delete-active-job-rejected", "delete-discharged-history", "unrelated-owner-preserved"} {
		t.Run(variant, func(t *testing.T) {
			mode := "released"
			if variant == "transferred-restore-owner-retained" {
				mode = "transferred"
			} else if variant == "retarget-active-rejected" || variant == "delete-active-row-rejected" || variant == "delete-active-job-rejected" {
				mode = "active"
			}
			f := newIssue171DischargedFixture(t, mode)
			bytes := issue171ImmutableFiles(t, f.dir)
			if mode == "active" {
				before := issue174ManagerInventory(t, issue174ManagerPeer(t, f.db))
				var err error
				switch variant {
				case "retarget-active-rejected":
					var another string
					if err := f.db.QueryRow("SELECT output_state_id FROM prepare_tasks WHERE job_id=? AND type='state_execute' AND output_state_id<>? ORDER BY position LIMIT 1", f.donorJob, f.target).Scan(&another); err != nil {
						t.Fatal(err)
					}
					_, err = f.db.Exec("UPDATE prepare_liquibase_cache_selections SET target_state_id=? WHERE job_id=?", another, f.job)
				case "delete-active-row-rejected":
					_, err = f.db.Exec("DELETE FROM prepare_liquibase_cache_selections WHERE job_id=?", f.job)
				case "delete-active-job-rejected":
					err = f.q.DeleteJob(t.Context(), f.job)
				}
				if err == nil || !reflect.DeepEqual(before, issue174ManagerInventory(t, issue174ManagerPeer(t, f.db))) || !reflect.DeepEqual(bytes, issue171ImmutableFiles(t, f.dir)) {
					t.Fatal("active selection mutation changed authority or bytes", variant, err)
				}
				return
			}
			keepDonor := variant == "independent-instance-owner" || variant == "unrelated-owner-preserved"
			f.removeInstances(t, keepDonor)
			assigned := variant == "independent-assigned-source-owner"
			if assigned {
				ref := managedOperationRef("runtime", "issue171-independent-owner")
				if _, err := f.m.access.Assign(t.Context(), ref, filepath.Join(f.m.stateStoreRoot, "jobs", "issue171-independent-owner", ref), f.target, f.p.managed.IdentityBinding); err != nil {
					t.Fatal("real independent source assignment failed", err)
				}
			}
			pinned, err := f.q.IsStatePinnedForPrepare(t.Context(), f.target)
			restoreOwner := mode == "transferred"
			if restoreOwner {
				var restores, active, instances int
				if err := f.db.QueryRow(`SELECT (SELECT count(*) FROM prepare_liquibase_cache_restores WHERE job_id=?1 AND state_id=?2 AND restore_phase='abandoned'),(SELECT count(*) FROM prepare_liquibase_cache_selections WHERE job_id=?1 AND transferred_at IS NULL AND released_at IS NULL),(SELECT count(*) FROM instances WHERE state_id=?2)`, f.job, f.target).Scan(&restores, &active, &instances); err != nil || restores != 1 || active != 0 || instances != 0 {
					t.Fatal("independent retained restore prerequisite absent", restores, active, instances, err)
				}
			}
			if err != nil || pinned != (assigned || restoreOwner) {
				t.Fatal("historical selection changed source ownership", pinned, assigned, err)
			}
			entry, found, err := f.m.store.GetState(t.Context(), f.target)
			wantRefs := 0
			if keepDonor {
				wantRefs = 1
			}
			if err != nil || !found || entry.RefCount != wantRefs {
				t.Fatal("ordinary instance ownership was conflated with unfinished prepare", entry.RefCount, wantRefs, err)
			}
			deleteHistory := variant == "delete-discharged-history" || variant == "unrelated-owner-preserved"
			if deleteHistory {
				if err := f.q.DeleteJob(t.Context(), f.job); err != nil {
					t.Fatal("authorized terminal history deletion failed", err)
				}
				if _, found, err := f.q.GetJob(t.Context(), f.donorJob); err != nil || !found {
					t.Fatal("history deletion removed an independent job", found, err)
				}
				if !reflect.DeepEqual(bytes, issue171ImmutableFiles(t, f.dir)) {
					t.Fatal("history deletion removed immutable target bytes")
				}
			}
			beforeDelete := issue174ManagerInventory(t, issue174ManagerPeer(t, f.db))
			result, found, err := f.d.DeleteState(t.Context(), f.target, deletion.DeleteOptions{})
			wantOutcome := deletion.OutcomeDeleted
			if keepDonor || assigned || restoreOwner {
				wantOutcome = deletion.OutcomeBlocked
			}
			if err != nil || !found || result.Outcome != wantOutcome {
				t.Fatal("selection history or another owner produced the wrong deletion outcome", found, result.Outcome, wantOutcome, err)
			}
			if wantOutcome == deletion.OutcomeBlocked && !reflect.DeepEqual(bytes, issue171ImmutableFiles(t, f.dir)) {
				t.Fatal("independent owner lost its immutable target bytes")
			}
			if restoreOwner && !reflect.DeepEqual(beforeDelete, issue174ManagerInventory(t, issue174ManagerPeer(t, f.db))) {
				t.Fatal("refused deletion changed independent restore ownership/history")
			}
			if !deleteHistory {
				observed, found, err := f.q.LoadLiquibaseCacheSelectionHistory(t.Context(), f.job, f.selectionTask, 1)
				if err != nil || !found || !reflect.DeepEqual(observed, f.history) {
					t.Fatal("retired history changed or vanished with physical target lifetime", found, err)
				}
			}
		})
	}
}
