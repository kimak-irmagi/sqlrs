package prepare

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

type issue171CachedPublicationProbe struct {
	*queue.SQLiteStore
	root string
	held bool
}

func (q *issue171CachedPublicationProbe) PublishInstanceAndBeginFinalization(ctx context.Context, job string, entry store.InstanceCreate, binding managedidentity.RuntimeBinding, op instanceaccess.Operation) (queue.FinalizationSnapshot, error) {
	probe, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	q.held = errors.Is(withEvictLock(probe, q.root, func() error { return nil }), context.DeadlineExceeded)
	if !q.held {
		return queue.FinalizationSnapshot{}, errors.New("test: cached instance publication bypassed eviction exclusion")
	}
	return q.SQLiteStore.PublishInstanceAndBeginFinalization(ctx, job, entry, binding, op)
}

// The all-cached instance path has a different actual reference writer from
// working-DB promotion. Both obey activation -> eviction -> SQLite, with native
// credentials outside the descriptor. This is a fence probe, not proof of an
// eligible removal race at an already-pinned final publication boundary.
// Requirements: issue171 delivery section 4A, A04 instance-reference admission.
func TestIssue171A04CachedPublicationFence(t *testing.T) {
	m, p, job, _, runtime := newIssue174Workflow(t)
	if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded {
		t.Fatal("normal cold prerequisite failed", outcome)
	}
	cold, found := m.Get(job)
	if !found || cold.Result == nil {
		t.Fatal("normal cold result missing")
	}
	next := job + "-cached-publication-fence"
	p = admitIssue174WorkflowAgain(t, m, p, next, "prepare")
	probe := &issue171CachedPublicationProbe{SQLiteStore: m.queue.(*queue.SQLiteStore), root: m.stateStoreRoot}
	m.queue = probe
	base := m.managedAccess
	nativeOutside := false
	m.managedAccess = &issue174AccessObserver{verify: base.Verify, ensure: func(ctx context.Context, c dbms.ManagedConnection, password string) error {
		check, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if err := withEvictLock(check, m.stateStoreRoot, func() error { return nil }); err != nil {
			return errors.New("test: cached native activation held eviction exclusion")
		}
		nativeOutside = true
		return base.EnsurePassword(ctx, c, password)
	}}
	if outcome := runIssue174Workflow(t, m, p, next); outcome != preparecost.Succeeded || !probe.held || !nativeOutside || runtime.invocations != 3 || runtime.passwords != 2 {
		t.Fatal("cached publication violated actual lock boundaries", outcome, probe.held, nativeOutside, runtime.invocations, runtime.passwords)
	}
	status, found := m.Get(next)
	if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.StateID != cold.Result.StateID {
		t.Fatal("cached publication did not preserve the independently published source", status.Status)
	}
}

type issue171CachedPublicationCount struct {
	*queue.SQLiteStore
	calls int
}

func (q *issue171CachedPublicationCount) PublishInstanceAndBeginFinalization(ctx context.Context, job string, entry store.InstanceCreate, binding managedidentity.RuntimeBinding, op instanceaccess.Operation) (queue.FinalizationSnapshot, error) {
	q.calls++
	return q.SQLiteStore.PublishInstanceAndBeginFinalization(ctx, job, entry, binding, op)
}

// A07 removes the real ready marker only after native activation of the new
// cached instance. A stale earlier source read must not publish that reference.
// The existing donor's user DB and immutable payload remain independently owned.
// Requirements: issue171 delivery section 4A, A04/A07 final readiness recheck.
func TestIssue171A07CachedPublicationRejectsUnready(t *testing.T) {
	m, p, job, _, runtime := newIssue174Workflow(t)
	if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded {
		t.Fatal("normal cold prerequisite failed", outcome)
	}
	cold, found := m.Get(job)
	if !found || cold.Result == nil {
		t.Fatal("normal donor result missing")
	}
	entry, found, err := m.store.GetState(t.Context(), cold.Result.StateID)
	if err != nil || !found || entry.RefCount != 1 {
		t.Fatal("independent donor state missing", found, err)
	}
	dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, entry.StateID)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
	if err != nil {
		t.Fatal(err)
	}
	next := job + "-cached-publication-readiness"
	p = admitIssue174WorkflowAgain(t, m, p, next, "prepare")
	q := &issue171CachedPublicationCount{SQLiteStore: m.queue.(*queue.SQLiteStore)}
	m.queue = q
	base := m.managedAccess
	revoked := false
	m.managedAccess = &issue174AccessObserver{verify: base.Verify, ensure: func(ctx context.Context, c dbms.ManagedConnection, password string) error {
		if err := base.EnsurePassword(ctx, c, password); err != nil {
			return err
		}
		if err := os.Remove(statefs.PublishedMarkerPath(dir, "copy")); err != nil {
			t.Fatal("real final ready-marker revocation failed", err)
		}
		revoked = true
		return nil
	}}
	if outcome := runIssue174Workflow(t, m, p, next); outcome != preparecost.Failed || !revoked || q.calls != 0 || runtime.invocations != 3 || runtime.passwords != 2 {
		t.Fatal("unready cached source reached reference publication", outcome, revoked, q.calls, runtime.invocations, runtime.passwords)
	}
	status, found := m.Get(next)
	if !found || status.Status != "recovery_required" || status.Result != nil {
		t.Fatal("unready cached publication advertised success", status.Status)
	}
	after, found, err := m.store.GetState(t.Context(), entry.StateID)
	if err != nil || !found || !reflect.DeepEqual(after, entry) {
		t.Fatal("failed cached publication changed the independent source metadata", found, err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "workflow-data")); err != nil || !reflect.DeepEqual(data, payload) {
		t.Fatal("failed cached publication changed donor payload", err)
	}
	if donor, found := m.Get(job); !found || donor.Result == nil || !reflect.DeepEqual(donor.Result, cold.Result) {
		t.Fatal("failed cached publication changed the independent donor instance")
	}
}
