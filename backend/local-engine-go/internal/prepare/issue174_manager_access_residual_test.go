package prepare

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/store"
)

// O01/O02, issue174-coverage-program-2026-11-18 and WH06/WH08: admission,
// execution, publication and transfer use real normal-history writers. Only
// the reached metadata/runtime read refuses; no new access authority is made.
type issue174ManagerInspectRefusal struct {
	*issue174WorkflowRuntime
	calls int
}

func (r *issue174ManagerInspectRefusal) InspectManaged(context.Context, managedidentity.RuntimeBinding) (engineRuntime.Instance, error) {
	r.calls++
	return engineRuntime.Instance{}, errIssue174WorkflowRefused
}

func TestIssue174ManagerPublishedAccessUnavailable(t *testing.T) {
	m, prepared, job, db, runtime := newIssue174Workflow(t)
	m.runJob(prepared, job)
	status, found := m.Get(job)
	if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.DSN == "" {
		t.Fatal("published access positive control failed")
	}
	events, found, done, err := m.EventsSince(job, 0)
	if err != nil || !found || !done {
		t.Fatal("published event positive control failed", err)
	}
	results := 0
	for _, event := range events {
		if event.Result != nil {
			results++
			if event.Result.InstanceID != status.Result.InstanceID || event.Result.DSN == "" {
				t.Fatal("published event lost its exact access binding")
			}
		}
	}
	if results != 1 {
		t.Fatal("published control lacks one result event")
	}
	peer := issue174ManagerPeer(t, db)
	before := issue174ManagerInventory(t, peer)
	starts, invocations, passwords := runtime.starts, runtime.invocations, runtime.passwords
	refused := &issue174ManagerInspectRefusal{issue174WorkflowRuntime: runtime}
	m.runtime = refused
	status, found = m.Get(job)
	if !found || status.Status != StatusSucceeded || status.Result != nil || status.Error != nil {
		t.Fatal("unavailable access fabricated credentials or changed committed success")
	}
	events, found, done, err = m.EventsSince(job, 0)
	if err != errIssue174WorkflowRefused || !found || done || len(events) != 0 || refused.calls != 2 {
		t.Fatal("unavailable access published a partial event stream")
	}
	if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) || runtime.starts != starts || runtime.invocations != invocations || runtime.passwords != passwords {
		t.Fatal("access read mutated authority or resumed work")
	}
}

type issue174ManagerOwnerReadRefusal struct{ store.Store }

func (s issue174ManagerOwnerReadRefusal) ListInstances(context.Context, store.InstanceFilters) ([]store.InstanceEntry, error) {
	return nil, errIssue174WorkflowRefused
}

func TestIssue174ManagerDeletePreservesUnconfirmedLiveOwner(t *testing.T) {
	for _, refuse := range []bool{false, true} {
		name := "confirmed-live-owner"
		if refuse {
			name = "owner-read-refused"
		}
		t.Run(name, func(t *testing.T) {
			m, prepared, job, _, runtime := newIssue174Workflow(t)
			m.runJob(prepared, job)
			status, found := m.Get(job)
			if !found || status.Status != StatusSucceeded || status.Result == nil {
				t.Fatal("working instance publication control failed")
			}
			base := m.store
			instances, err := base.ListInstances(t.Context(), store.InstanceFilters{})
			if err != nil || len(instances) != 1 || instances[0].RuntimeDir == nil || instances[0].InstanceID != status.Result.InstanceID {
				t.Fatal("normal transfer did not retain its exact live owner", err)
			}
			binding, err := m.access.Lookup(t.Context(), status.Result.InstanceID)
			if err != nil {
				t.Fatal(err)
			}
			marker := filepath.Join(*instances[0].RuntimeDir, "issue174-live-owner-marker")
			if err := os.WriteFile(marker, []byte("retained live owner"), 0600); err != nil {
				t.Fatal(err)
			}
			starts, invocations, passwords := runtime.starts, runtime.invocations, runtime.passwords
			if refuse {
				m.store = issue174ManagerOwnerReadRefusal{Store: base}
			}
			result, found := m.Delete(job, deletion.DeleteOptions{})
			if refuse {
				if found || !reflect.DeepEqual(result, deletion.DeleteResult{}) {
					t.Fatal("unconfirmed owner read reported complete deletion")
				}
			} else if !found || result.Outcome != deletion.OutcomeDeleted {
				t.Fatal("confirmed live-owner deletion control failed")
			}
			if _, found, err := m.queue.GetJob(t.Context(), job); err != nil || found {
				t.Fatal("history deletion did not reach the directory ownership boundary", err)
			}
			retained, err := base.ListInstances(t.Context(), store.InstanceFilters{})
			if err != nil || !reflect.DeepEqual(instances, retained) {
				t.Fatal("job deletion changed the public instance owner", err)
			}
			retainedBinding, err := m.access.Lookup(t.Context(), status.Result.InstanceID)
			if err != nil || !reflect.DeepEqual(binding, retainedBinding) {
				t.Fatal("job deletion changed live access authority", err)
			}
			data, err := os.ReadFile(marker)
			if err != nil || string(data) != "retained live owner" || runtime.starts != starts || runtime.invocations != invocations || runtime.passwords != passwords || len(runtime.databases) != 1 {
				t.Fatal("job deletion touched transferred live data or replayed work", err)
			}
		})
	}
}
