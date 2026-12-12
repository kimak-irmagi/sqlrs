package prepare

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// F05 isolates publication's observation gates using the existing worker
// protocol fixture. This is consumer evidence, not SQLite/native publication.
type issue173PublicationSessionJournal struct {
	*issue174WorkerJournal
	change                                  string
	target, restarts, readies, publications int
}

func (q *issue173PublicationSessionJournal) ReadLiquibaseSession(ctx context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	s, found, err := q.issue174WorkerJournal.ReadLiquibaseSession(ctx, id)
	if err != nil || !found || q.readCount != q.target {
		return s, found, err
	}
	switch q.change {
	case "missing":
		return queue.LiquibaseSessionRecord{}, false, nil
	case "unreadable":
		return queue.LiquibaseSessionRecord{}, false, errIssue174Worker
	case "retired":
		at := "2026-12-08T00:00:00Z"
		s.RetiredAt = &at
	case "generation":
		s.WorkerGeneration++
	case "clone":
		s.CloneID = "foreign"
	case "runner":
		s.RunnerID = "foreign"
	case "cursor":
		s.CursorID = "foreign-state"
	}
	return s, true, nil
}
func (q *issue173PublicationSessionJournal) UpdateTask(context.Context, string, string, queue.TaskUpdate) error {
	return nil
}
func (q *issue173PublicationSessionJournal) AppendEvent(context.Context, queue.EventRecord) (int64, error) {
	return 1, nil
}
func (q *issue173PublicationSessionJournal) RequestLiquibaseSessionDBRestart(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	q.exact(s)
	q.restarts++
	q.session.DBPhase = "restart_requested"
	return nil
}
func (q *issue173PublicationSessionJournal) MarkLiquibaseSessionDBReady(ctx context.Context, s queue.LiquibaseSessionRecord, _, _ string) error {
	q.exact(s)
	q.readies++
	q.session.DBPhase = "running"
	return nil
}
func (q *issue173PublicationSessionJournal) PublishWorkingInstanceAndBeginFinalization(context.Context, queue.LiquibaseSessionRecord, store.InstanceCreate, managedidentity.RuntimeBinding, instanceaccess.Operation) (queue.FinalizationSnapshot, error) {
	q.publications++
	return queue.FinalizationSnapshot{}, errIssue174Worker
}

func TestIssue173PublicationSessionRefusalPreservesLocator(t *testing.T) {
	for _, afterResume := range []bool{false, true} {
		for _, change := range []string{"missing", "unreadable", "retired", "generation", "clone", "runner", "cursor"} {
			t.Run(fmt.Sprintf("after_resume_%t/%s", afterResume, change), func(t *testing.T) {
				m, base, r, w := issue174WorkerFixture(t)
				base.session.CursorKind, base.session.CursorID, base.session.DBPhase = "state", "state", "running"
				if afterResume {
					base.session.DBPhase = "stopped"
				}
				w.session = base.session
				r.session = base.session
				want := w.session
				q := &issue173PublicationSessionJournal{issue174WorkerJournal: base, change: change, target: 2}
				if afterResume {
					q.target = 3
					want.RunnerPhase = "stopped"
				}
				m.queue = q
				w.coordinator.journal = q
				// Publication emits an in-memory running heartbeat before observing
				// the session. Teardown owns that timer, not a terminal journal result.
				jobID := base.session.JobID
				t.Cleanup(func() { m.updateHeartbeat(jobID, Event{Type: "status", Status: StatusFailed}) })
				w.rt.instance.Binding.IdentityBinding = w.rt.operation.Identity
				w.rt.instance.Binding.RuntimeRef = w.rt.instance.ID
				w.rt.instance.Binding.PhysicalIdentity = w.rt.operation.PhysicalIdentity
				if _, _, err := m.access.Bootstrap(t.Context(), w.rt.operation.Identity, true); err != nil {
					t.Fatal(err)
				}
				adapter := &fakeDBMS{}
				m.dbms = adapter
				verified, passwords := 0, 0
				m.managedAccess = &issue174AccessObserver{verify: func(ctx context.Context, c dbms.ManagedConnection) (dbms.ManagedAccessProof, error) {
					verified++
					if c.Binding != w.rt.instance.Binding || c.Password == "" {
						t.Fatal("resume lost exact access binding")
					}
					return dbms.ManagedAccessProof{Binding: c.Binding}, nil
				}, ensure: func(context.Context, dbms.ManagedConnection, string) error { passwords++; return errIssue174Worker }}
				err := m.publishNormalLiquibaseWorkingInstance(t.Context(), q, r, &jobRunner{}, base.session.JobID, preparedRequest{}, "state", w)
				calls := 0
				if afterResume {
					calls = 1
				}
				if !errors.Is(err, queue.ErrLiquibaseFinalization) || w.session != want || q.readCount != q.target || q.publications != 0 || passwords != 0 || q.restarts != calls || q.readies != calls || adapter.resumeCalls != calls || verified != calls {
					t.Fatal("publication observation lost locator or granted downstream authority", err, w.session, q.readCount, q.publications, passwords, q.restarts, q.readies, adapter.resumeCalls, verified)
				}
			})
		}
	}
}
