package prepare

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	"github.com/sqlrs/engine-local/internal/store"
)

// A04, issue171 delivery В§4A. Observe each real reference writer separately
// from the earlier output pin that can already prevent an explicit deletion.
type issue171PublicationStore struct {
	store.Store
	root              string
	states, instances int
}

func issue171CheckPublicationLock(ctx context.Context, root string) error {
	probe, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err := withEvictLock(probe, root, func() error { return nil }); !errors.Is(err, context.DeadlineExceeded) {
		return errors.New("publication outside eviction exclusion")
	}
	return nil
}

func (s *issue171PublicationStore) CreateState(ctx context.Context, entry store.StateCreate) error {
	if err := issue171CheckPublicationLock(ctx, s.root); err != nil {
		return err
	}
	s.states++
	return s.Store.CreateState(ctx, entry)
}

func (s *issue171PublicationStore) CreateInstance(ctx context.Context, entry store.InstanceCreate) error {
	if err := issue171CheckPublicationLock(ctx, s.root); err != nil {
		return err
	}
	s.instances++
	return s.Store.CreateInstance(ctx, entry)
}

type issue171PublicationQueue struct {
	*queue.SQLiteStore
	root   string
	states int
}

func (q *issue171PublicationQueue) PublishLiquibaseSessionState(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, e store.StateCreate, path, kind string, complete, quiet int64, at string) error {
	if err := issue171CheckPublicationLock(ctx, q.root); err != nil {
		return err
	}
	q.states++
	return q.SQLiteStore.PublishLiquibaseSessionState(ctx, s, i, e, path, kind, complete, quiet, at)
}

func TestIssue171A04ReferencePublication(t *testing.T) {
	t.Run("psql", func(t *testing.T) {
		m, base, _, _, runtime := newIssue174Workflow(t)
		m.async = false
		sequence := 0
		m.idGen = func() (string, error) {
			sequence++
			return fmt.Sprintf("issue171-publication-%d", sequence), nil
		}
		sql := &fakePsqlRunner{output: "SELECT 1\n"}
		m.psql = sql
		m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
		s := &issue171PublicationStore{Store: m.store, root: m.stateStoreRoot}
		m.store = s
		for n := 1; n <= 2; n++ {
			a, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: base.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
			if err != nil {
				t.Fatal(err)
			}
			status, ok := m.Get(a.JobID)
			if !ok || status.Status != StatusSucceeded || status.Result == nil || s.states != 1 || s.instances != n || len(sql.runs) != 1 {
				t.Fatal(status.Error, s.states, s.instances, len(sql.runs))
			}
		}
	})
	t.Run("lb", func(t *testing.T) {
		m, p, job, _, runtime := newIssue174Workflow(t)
		q := &issue171PublicationQueue{SQLiteStore: m.queue.(*queue.SQLiteStore), root: m.stateStoreRoot}
		m.queue = q
		if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded || q.states != 3 || runtime.invocations != 3 {
			t.Fatal(outcome, q.states, runtime.invocations)
		}
	})
}
