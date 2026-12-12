package prepare

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// F05: observing the stopped session cannot replace the exact local cleanup
// locator with a missing, retired or foreign owner. Stopping the proved runner
// remains allowed; disposal and all later effects must wait for a valid read.
type issue173FinishSessionJournal struct {
	*issue174WorkerJournal
	change string
	saves  int
}

func (q *issue173FinishSessionJournal) ReadLiquibaseSession(ctx context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	s, found, err := q.issue174WorkerJournal.ReadLiquibaseSession(ctx, id)
	if err != nil || !found || q.readCount != 2 {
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
	}
	return s, true, nil
}
func (q *issue173FinishSessionJournal) SaveLiquibaseSessionFailureDisposal(context.Context, queue.FinalizationSnapshot, queue.LiquibaseSessionRecord, string) error {
	q.saves++
	return errIssue174Worker
}
func (q *issue173FinishSessionJournal) SaveLiquibaseSessionCancellationDisposal(context.Context, queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, string) error {
	q.saves++
	return errIssue174Worker
}

func TestIssue173StoppedSessionRefusalPreservesLocator(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		for _, change := range []string{"missing", "unreadable", "retired", "generation", "clone", "runner"} {
			t.Run(fmt.Sprintf("cancel_%t/%s", cancelled, change), func(t *testing.T) {
				m, base, r, w := issue174WorkerFixture(t)
				q := &issue173FinishSessionJournal{issue174WorkerJournal: base, change: change}
				w.coordinator.journal = q
				before := w.session
				first := "select-failure"
				ctx := t.Context()
				if cancelled {
					first = "request-cancel"
					child, cancel := context.WithCancel(ctx)
					cancel()
					ctx = child
					q.trace.independent = true
				}
				var err error
				if cancelled {
					err = m.finishNormalLiquibaseCancellation(ctx, q, r, w)
				} else {
					err = m.finishNormalLiquibaseFailure(ctx, q, r, w)
				}
				want := []string{first, "read:1", "stop-request", "inspect:running", "signal:runner", "stop-ack", "inspect:exited", "stop-observed", "inspect:exited", "read:2"}
				if !errors.Is(err, queue.ErrCommonAttempt) || w.session != before || q.saves != 0 || !reflect.DeepEqual(q.trace.calls, want) {
					t.Fatal("invalid stopped observation lost locator or granted disposal", err, w.session, q.saves, q.trace.calls)
				}
			})
		}
	}
}
