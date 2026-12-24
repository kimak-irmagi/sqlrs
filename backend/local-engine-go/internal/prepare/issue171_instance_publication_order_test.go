package prepare

import (
	"context"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	"github.com/sqlrs/engine-local/internal/store"
)

type issue171HeldInstancePublication struct {
	*issue171InstancePublicationJournal
	before func(context.Context, string) error
}

func (q *issue171HeldInstancePublication) PublishWorkingInstanceAndBeginFinalization(ctx context.Context, session queue.LiquibaseSessionRecord, entry store.InstanceCreate, binding managedidentity.RuntimeBinding, operation instanceaccess.Operation) (queue.FinalizationSnapshot, error) {
	if err := q.before(ctx, entry.StateID); err != nil {
		return queue.FinalizationSnapshot{}, err
	}
	return q.issue171InstancePublicationJournal.PublishWorkingInstanceAndBeginFinalization(ctx, session, entry, binding, operation)
}

// TestIssue171A04InstancePublicationAdmissionFirst exercises the actual delete
// caller at the final normal reference publication, not an earlier stale hit.
// Approved A04 clarification: the output pin already makes deletion ineligible
// here, before the descriptor. This is a negative prerequisite control, not a
// positive losing-deletion race. WorkingPublicationFence tests the descriptor.
// Requirements: issue171-publication-order-prerequisite-review-2026-12-15.md.
func TestIssue171A04InstancePublicationAdmissionFirst(t *testing.T) {
	m, p, job, _, runtime := newIssue174Workflow(t)
	entered := make(chan string, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	open := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(open)
	q := &issue171HeldInstancePublication{issue171InstancePublicationJournal: &issue171InstancePublicationJournal{SQLiteStore: m.queue.(*queue.SQLiteStore), root: m.stateStoreRoot}, before: func(ctx context.Context, target string) error {
		entered <- target
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
	m.queue = q
	worker := make(chan preparecost.Outcome, 1)
	go func() { worker <- runIssue174Workflow(t, m, p, job) }()
	var target string
	select {
	case target = <-entered:
	case <-time.After(30 * time.Second):
		t.Fatal("normal final instance-reference boundary was not reached")
	}
	fenceCalls := 0
	d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: func(ctx context.Context, id string, remove func() error) (bool, error) {
		fenceCalls++
		return m.GuardStateDeletion(ctx, id, remove)
	}})
	if err != nil {
		t.Fatal(err)
	}
	state, found, err := m.store.GetState(t.Context(), target)
	if err != nil || !found {
		t.Fatal("normal output missing", err)
	}
	dir, err := m.statefs.StateDir(m.stateStoreRoot, state.ImageID, target)
	if err != nil {
		t.Fatal(err)
	}
	before := issue171ImmutableFiles(t, dir)
	starts, invocations, passwords, databases := runtime.starts, runtime.invocations, runtime.passwords, len(runtime.databases)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	result, found, err := d.DeleteState(ctx, target, deletion.DeleteOptions{})
	if err != nil || !found {
		t.Fatal(err)
	}
	if result.Outcome != deletion.OutcomeBlocked || result.Root.Blocked != deletion.BlockActiveTasks || fenceCalls != 0 {
		t.Fatal("already protected output did not refuse before the descriptor", result.Outcome, result.Root.Blocked, fenceCalls)
	}
	if !reflect.DeepEqual(before, issue171ImmutableFiles(t, dir)) || runtime.starts != starts || runtime.invocations != invocations || runtime.passwords != passwords || len(runtime.databases) != databases {
		t.Fatal("refused deletion changed bytes or native resources")
	}
	open()
	if result := <-worker; result != preparecost.Succeeded || !q.publicationHeld {
		t.Fatal("winning normal publication failed", result, q.publicationHeld)
	}
	status, found := m.Get(job)
	if !found || status.Status != StatusSucceeded || status.Result == nil || runtime.invocations != 3 || runtime.starts != 1 || runtime.passwords != 1 || len(runtime.databases) != 1 {
		t.Fatal("publication/deletion race lost the original completed database", status.Status, runtime.invocations, runtime.starts, runtime.passwords)
	}
}
