package prepare

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	"github.com/sqlrs/engine-local/internal/store"
)

type issue171InstancePublicationJournal struct {
	*queue.SQLiteStore
	root            string
	publicationHeld bool
}

func (q *issue171InstancePublicationJournal) PublishWorkingInstanceAndBeginFinalization(ctx context.Context, session queue.LiquibaseSessionRecord, entry store.InstanceCreate, binding managedidentity.RuntimeBinding, operation instanceaccess.Operation) (queue.FinalizationSnapshot, error) {
	probe, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	err := withEvictLock(probe, q.root, func() error { return nil })
	q.publicationHeld = errors.Is(err, context.DeadlineExceeded)
	if !q.publicationHeld {
		return queue.FinalizationSnapshot{}, errors.New("test: working instance reference publication bypassed eviction exclusion")
	}
	return q.SQLiteStore.PublishWorkingInstanceAndBeginFinalization(ctx, session, entry, binding, operation)
}

// TestIssue171A04WorkingPublicationFence distinguishes the final SQL reference
// publication from credential activation. The actual descriptor must protect
// the reference transaction and must not span the native password operation.
// This focused boundary check alone does not qualify both A04 winner orders.
// Requirements: issue171 delivery section 4A, activation -> eviction -> SQLite.
func TestIssue171A04WorkingPublicationFence(t *testing.T) {
	m, p, job, _, runtime := newIssue174Workflow(t)
	q := &issue171InstancePublicationJournal{SQLiteStore: m.queue.(*queue.SQLiteStore), root: m.stateStoreRoot}
	m.queue = q
	base := m.managedAccess
	nativeOutside := false
	m.managedAccess = &issue174AccessObserver{verify: base.Verify, ensure: func(ctx context.Context, connection dbms.ManagedConnection, password string) error {
		probe, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if err := withEvictLock(probe, m.stateStoreRoot, func() error { return nil }); err != nil {
			return errors.New("test: eviction exclusion spans native credential activation")
		}
		nativeOutside = true
		return base.EnsurePassword(ctx, connection, password)
	}}
	if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Succeeded || !q.publicationHeld || !nativeOutside || runtime.invocations != 3 || runtime.passwords != 1 {
		t.Fatal("working publication violated its actual lock boundaries", outcome, q.publicationHeld, nativeOutside, runtime.invocations, runtime.passwords)
	}
	status, found := m.Get(job)
	if !found || status.Status != StatusSucceeded || status.Result == nil {
		t.Fatal("fenced publication did not complete its real result")
	}
}
