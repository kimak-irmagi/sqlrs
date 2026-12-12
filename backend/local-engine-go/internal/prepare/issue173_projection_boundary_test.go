package prepare

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// OA07: a valid published marker does not waive a failed repeat directory sync.
// This uses the approved native-forwarding marker port, not a journal proof.
func TestIssue173MarkedReopenSyncRefusal(t *testing.T) {
	for _, cut := range []string{"directory-sync", "directory-sync-lost"} {
		t.Run(cut, func(t *testing.T) {
			marker := &oaMarker{}
			o, a := oaOwner(t, nil, marker)
			j, err := o.OpenJob(t.Context(), a.job)
			if err != nil {
				t.Fatal("durable native marker prerequisite", err)
			}
			before := issue174ProjectionInventory(t, o.root)
			creates, writes, publishes, dirs := marker.creates, marker.writes, marker.publishes, marker.dirs
			marker.fail = cut
			if got, err := o.OpenJob(t.Context(), a.job); got != nil || !errors.Is(err, errLiquibaseProjection) {
				t.Fatal("marked reopen bypassed repeat durability refusal", err)
			}
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) || marker.creates != creates || marker.writes != writes || marker.publishes != publishes || marker.dirs != dirs+1 {
				t.Fatal("failed marked reopen rewrote ownership or lost sync")
			}
			marker.fail = ""
			got, err := o.OpenJob(t.Context(), a.job)
			if err != nil || got == nil || got.root != j.root || marker.dirs != dirs+2 {
				t.Fatal("repeat sync did not recover exact marked locator", err)
			}
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
				t.Fatal("successful marked reopen changed payload")
			}
		})
	}
}

// F05/O: actual cancellation after a completed removal is observed by the next
// checkpoint. The hook requests cancellation, never fabricates an error result.
func TestIssue173ProjectionCleanupObservesActualCancellation(t *testing.T) {
	o, j, _, a := newIssue174Projection(t)
	markerPath := filepath.Join(j.root, "owner.json")
	before, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	hits := 0
	o.hook = func(cut string) error {
		if cut == "after:payload_remove" {
			hits++
			cancel()
		}
		return nil
	}
	if err := o.CleanupJob(ctx, a.intent); !errors.Is(err, context.Canceled) || hits != 1 {
		t.Fatal("cancelled cleanup continued or lost its locator", err, hits)
	}
	if after, err := os.ReadFile(markerPath); err != nil || !reflect.DeepEqual(after, before) {
		t.Fatal("partial cancellation retired ownership marker", err)
	}
	o.hook = nil
	if err := o.CleanupJob(t.Context(), a.intent); err != nil {
		t.Fatal("cancelled cleanup could not resume its original locator", err)
	}
	if err := o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent); err != nil {
		t.Fatal("resumed filesystem cleanup did not establish absence", err)
	}
}

// Replace only an existing directory inside this test's explicit owned root.
// Native moves remain siblings and are restored before the test root cleanup.
func issue173OwnedDirectoryFile(t *testing.T, root, dir string) func() {
	t.Helper()
	saved := dir + "-retained-for-test"
	relative, err := filepath.Rel(root, dir)
	if err != nil || !filepath.IsAbs(root) || !filepath.IsAbs(dir) || !filepath.IsAbs(saved) || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.Dir(dir) != filepath.Dir(saved) {
		t.Fatal("owned move escaped its checked root", err)
	}
	if _, err := os.Lstat(saved); !os.IsNotExist(err) {
		t.Fatal("owned move destination already exists", err)
	}
	if err := os.Rename(dir, saved); err != nil {
		t.Fatal(err)
	}
	sentinel := []byte("foreign directory-replacement sentinel\n")
	if err := os.WriteFile(dir, sentinel, 0600); err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	restore := func() {
		once.Do(func() {
			data, err := os.ReadFile(dir)
			if err != nil || !reflect.DeepEqual(data, sentinel) {
				t.Error("foreign sentinel changed before restore", err)
				return
			}
			if err := os.Remove(dir); err != nil {
				t.Error(err)
				return
			}
			if err := os.Rename(saved, dir); err != nil {
				t.Error(err)
			}
		})
	}
	t.Cleanup(restore)
	return restore
}

// O/F05: a file in place of the copies directory prevents every deletion; a
// non-directory jobs parent cannot be taken as a projection-absence proof.
func TestIssue173ProjectionDirectoryKindRefusal(t *testing.T) {
	for _, part := range []string{"copies", "jobs"} {
		t.Run(part, func(t *testing.T) {
			o, j, _, a := newIssue174Projection(t)
			path := filepath.Join(j.root, "copies")
			if part == "jobs" {
				path = filepath.Join(o.root, "jobs")
			}
			restore := issue173OwnedDirectoryFile(t, o.root, path)
			before := issue174ProjectionInventory(t, o.root)
			if part == "copies" {
				if err := o.CleanupJob(t.Context(), a.intent); err == nil {
					t.Fatal("non-directory copies granted deletion")
				}
			} else {
				if err := o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent); err == nil {
					t.Fatal("non-directory parent granted absence")
				}
			}
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
				t.Fatal("kind refusal mutated foreign sentinel or retained payload")
			}
			restore()
			if err := o.CleanupJob(t.Context(), a.intent); err != nil {
				t.Fatal("restored original namespace lost cleanup locator", err)
			}
		})
	}
}

// F05/O: callers may not redirect an existing owner's installation root. A
// relative fresh configuration is refused before even a directory is created.
func TestIssue173ProjectionServiceRootRefusal(t *testing.T) {
	t.Run("relative initial root", func(t *testing.T) {
		m, _, _, db, _ := newIssue174Workflow(t)
		sandbox := t.TempDir()
		t.Chdir(sandbox)
		before := issue174ManagerInventory(t, db)
		m.containerLiquibase.MaterializedRoot = "relative-materialized"
		if owner, err := m.localLiquibaseProjectionOwner(true); owner != nil || !errors.Is(err, errLiquibaseProjection) {
			t.Fatal("relative installation root accepted", err)
		}
		if _, err := os.Lstat(filepath.Join(sandbox, "relative-materialized")); !os.IsNotExist(err) {
			t.Fatal("relative root refusal allocated a namespace", err)
		}
		if !reflect.DeepEqual(before, issue174ManagerInventory(t, db)) {
			t.Fatal("relative root refusal changed durable authority")
		}
	})
	t.Run("cached owner retains original root", func(t *testing.T) {
		m, _, job, db, _ := newIssue174Workflow(t)
		owner, err := m.localLiquibaseProjectionOwner(true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := owner.OpenJob(t.Context(), job); err != nil {
			t.Fatal("normal admitted allocation prerequisite", err)
		}
		original := m.containerLiquibase.MaterializedRoot
		replacement := filepath.Join(t.TempDir(), "replacement")
		tree := issue174ProjectionInventory(t, original)
		rows := issue174ManagerInventory(t, db)
		m.containerLiquibase.MaterializedRoot = replacement
		if got, err := m.localLiquibaseProjectionOwner(true); got != nil || !errors.Is(err, errLiquibaseProjection) {
			t.Fatal("cached owner followed changed root", err)
		}
		if _, err := os.Lstat(replacement); !os.IsNotExist(err) {
			t.Fatal("changed root was allocated", err)
		}
		if !reflect.DeepEqual(tree, issue174ProjectionInventory(t, original)) || !reflect.DeepEqual(rows, issue174ManagerInventory(t, db)) {
			t.Fatal("root change abandoned original locator or changed durable authority")
		}
		m.containerLiquibase.MaterializedRoot = original
		if got, err := m.localLiquibaseProjectionOwner(true); err != nil || got.root != original {
			t.Fatal("original owner could not be selected again", err)
		}
	})
}

// The retained owner resolves today's queue capability at each boundary. These
// facade observations qualify forwarding/refusal only, not recovery availability.
func TestIssue173ProjectionAuthorityCapabilityLoss(t *testing.T) {
	m, _, job, db, _ := newIssue174Workflow(t)
	q := m.queue.(*queue.SQLiteStore)
	owner, err := m.localLiquibaseProjectionOwner(true)
	if err != nil {
		t.Fatal(err)
	}
	expected := q.CheckLiquibaseProjectionResume(t.Context(), job)
	observed := owner.authority.CheckLiquibaseProjectionResume(t.Context(), job)
	if (expected == nil) != (observed == nil) || expected != nil && expected.Error() != observed.Error() {
		t.Fatal("projection facade changed concrete guarded resume observation")
	}
	before := issue174ManagerInventory(t, db)
	tree := issue174ProjectionInventory(t, owner.root)
	m.queue = &issue174NarrowQueue{Store: q}
	for _, check := range []func() error{
		func() error { return owner.authority.CheckLiquibaseProjectionAllocation(t.Context(), job) },
		func() error { return owner.authority.CheckLiquibaseProjectionResume(t.Context(), job) },
		func() error {
			return owner.authority.CheckLiquibaseProjectionCleanup(t.Context(), queue.FinalizationSnapshot{JobID: job})
		},
	} {
		if err := check(); !errors.Is(err, errLiquibaseProjection) {
			t.Fatal("retained owner borrowed a stale queue capability", err)
		}
	}
	if !reflect.DeepEqual(before, issue174ManagerInventory(t, db)) || !reflect.DeepEqual(tree, issue174ProjectionInventory(t, owner.root)) {
		t.Fatal("capability refusal changed authority or owned files")
	}
}

// O/F05: cancellation of a queued waiter neither enters its callback nor
// serializes a different admitted job. A cancelled acquisition must be retryable.
func TestIssue173ProjectionGateCancellation(t *testing.T) {
	m, p, job, db, _ := newIssue174Workflow(t)
	peer := "issue173-gate-peer"
	_ = admitIssue174WorkflowAgain(t, m, p, peer, "prepare")
	before := issue174ManagerInventory(t, db)
	cancelled, stop := context.WithCancel(t.Context())
	stop()
	called := false
	if err := m.withLiquibaseProjectionGate(cancelled, job, func() error { called = true; return nil }); !errors.Is(err, context.Canceled) || called {
		t.Fatal("pre-cancelled gate entered filesystem work", err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	holderDone := make(chan error, 1)
	var releaseOnce sync.Once
	unlock := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(unlock)
	go func() {
		holderDone <- m.withLiquibaseProjectionGate(t.Context(), job, func() error { close(entered); <-release; return nil })
	}()
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatal("gate holder did not enter")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	waiterDone := make(chan error, 1)
	waiterCalled := false
	go func() {
		waiterDone <- m.withLiquibaseProjectionGate(ctx, job, func() error { waiterCalled = true; return nil })
	}()
	// refs is observed only to synchronize this test at the actual waiting point;
	// the outcomes below are cancellation, isolation and successful subsequent use.
	deadline := time.Now().Add(10 * time.Second)
	for {
		m.projectionMu.Lock()
		gate := m.projectionGates[job]
		waiting := gate != nil && gate.refs == 2
		m.projectionMu.Unlock()
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("contender never reached the held job gate")
		}
		time.Sleep(time.Millisecond)
	}
	otherDone := make(chan error, 1)
	go func() { otherDone <- m.withLiquibaseProjectionGate(t.Context(), peer, func() error { return nil }) }()
	select {
	case err := <-otherDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("one job gate blocked an independent admitted job")
	}
	cancel()
	select {
	case err := <-waiterDone:
		if !errors.Is(err, context.Canceled) || waiterCalled {
			t.Fatal("cancelled waiter entered protected work", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancelled gate waiter did not leave")
	}
	unlock()
	select {
	case err := <-holderDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("gate holder did not finish")
	}
	if err := m.withLiquibaseProjectionGate(t.Context(), job, func() error { return nil }); err != nil {
		t.Fatal("cancelled waiter left the original gate unusable", err)
	}
	if !reflect.DeepEqual(before, issue174ManagerInventory(t, db)) {
		t.Fatal("in-memory gate protocol changed persistent authority")
	}
}
