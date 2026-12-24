package prepare

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// A04, issue171 delivery section 4A. Attempt public deletion at the last
// possible instant before the successful task becomes a durable owner.
type coldPublicationJournal struct {
	*queue.SQLiteStore
	before func(context.Context, string, string)
}

func (q *coldPublicationJournal) UpdateTask(ctx context.Context, job, task string, u queue.TaskUpdate) error {
	if u.Status != nil && *u.Status == StatusSucceeded && task == "execute-0" {
		q.before(ctx, job, task)
	}
	return q.SQLiteStore.UpdateTask(ctx, job, task, u)
}
func TestIssue171A04ColdPublication(t *testing.T) {
	m, base, _, _, r := newIssue174Workflow(t)
	m.async = false
	m.psql = &fakePsqlRunner{output: "SELECT 1\n"}
	m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: r, stopped: map[string]bool{}}
	d, err := deletion.NewManager(deletion.Options{Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
	if err != nil {
		t.Fatal(err)
	}
	q := &coldPublicationJournal{SQLiteStore: m.queue.(*queue.SQLiteStore)}
	m.queue = q
	var waited bool
	q.before = func(ctx context.Context, job, task string) {
		tasks, err := q.ListTasks(ctx, job)
		if err != nil {
			t.Fatal(err)
		}
		for _, tr := range tasks {
			if tr.TaskID != task || tr.OutputStateID == nil {
				continue
			}
			c, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
			defer cancel()
			result, found, err := d.DeleteState(c, *tr.OutputStateID, deletion.DeleteOptions{})
			t.Log("before commit", tr.Status, "deletion", result.Outcome, found, err)
			waited = found && errors.Is(err, context.DeadlineExceeded) && tr.Status == StatusRunning
		}
	}
	a, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: base.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := m.Get(a.JobID)

	if !waited || s.Status != StatusSucceeded || s.Result == nil {
		t.Fatal("lost published output", waited, s.Status, s.Error)
	}
}

// A11, issue171 delivery section 4C. Fail only after metadata publication.
type coldCapacitySettings struct {
	*fakeConfigStore
	committed atomic.Bool
	observed  atomic.Int32
}

func (c *coldCapacitySettings) Get(path string, effective bool) (any, error) {
	if path == "cache.capacity.maxBytes" && c.committed.Load() {
		c.observed.Add(1)
		return nil, errors.New("maxBytes unavailable")
	}
	return c.fakeConfigStore.Get(path, effective)
}

type coldPublicationStore struct {
	store.Store
	cfg *coldCapacitySettings
}

func (s *coldPublicationStore) CreateState(ctx context.Context, e store.StateCreate) error {
	err := s.Store.CreateState(ctx, e)
	if err == nil {
		s.cfg.committed.Store(true)
	}
	return err
}
func TestIssue171A11Capacity(t *testing.T) {
	m, base, _, _, r := newIssue174Workflow(t)
	m.async = false
	m.psql = &fakePsqlRunner{output: "SELECT 1\n"}
	m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: r, stopped: map[string]bool{}}
	c := &coldCapacitySettings{fakeConfigStore: &fakeConfigStore{values: map[string]any{"cache.capacity.maxBytes": int64(0), "cache.capacity.reserveBytes": int64(0), "cache.capacity.highWatermark": 0.9, "cache.capacity.lowWatermark": 0.8, "cache.capacity.minStateAge": "0s"}}}
	m.store = &coldPublicationStore{Store: m.store, cfg: c}
	m.config = c
	a, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: base.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := m.Get(a.JobID)
	t.Log("failed reads", c.observed.Load(), "status", s.Status, "instance delivered", s.Result != nil)
	if c.observed.Load() != 1 || s.Result != nil || s.Status != StatusFailed || s.Error == nil || s.Error.Code != "cache_enforcement_unavailable" || r.passwords != 0 {
		t.Fatal("capacity refusal was not enforced", s.Error)
	}
	tasks, err := m.queue.ListTasks(t.Context(), a.JobID)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range tasks {
		if task.TaskID == "execute-0" && task.Status == StatusSucceeded && task.OutputStateID != nil {
			if _, found, err := m.store.GetState(t.Context(), *task.OutputStateID); !found || err != nil {
				t.Fatal("published state lost", err)
			}
			return
		}
	}
	t.Fatal("completed SQL was not retained")
}
