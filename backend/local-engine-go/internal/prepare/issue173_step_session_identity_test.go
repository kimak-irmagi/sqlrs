package prepare

import (
	"context"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// F05: an unreadable or substituted saved session must preserve the last exact
// cleanup locator before any invocation. Missing/unreadable controls are the
// unchanged imported NW06 test; these cover foreign and retired observations.
// Requirements: issue173-completion-program-2026-12-07.md.
type issue173ChangedStepSession struct {
	*issue174StepJournal
	change string
}

func (q *issue173ChangedStepSession) ReadLiquibaseSession(ctx context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	s, found, err := q.issue174StepJournal.ReadLiquibaseSession(ctx, id)
	if err != nil || !found {
		return s, found, err
	}
	switch q.change {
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

func TestIssue173StepSessionIdentityPreservesLocator(t *testing.T) {
	for _, change := range []string{"retired", "generation", "clone", "runner"} {
		t.Run(change, func(t *testing.T) {
			m, p, _, _, _ := managedExecutionFixture(t)
			_, journal, runtime := sessionCoordinatorFixture()
			journal.session.RunnerPhase = "running"
			journal.session.RunnerID = runtime.id
			q := &issue173ChangedStepSession{issue174StepJournal: &issue174StepJournal{sessionCoordinatorJournal: journal, t: t}, change: change}
			r := &issue174StepRuntime{sessionCoordinatorRuntime: runtime}
			adapter := &fakeDBMS{}
			m.dbms = adapter
			before := journal.session
			w := &normalLiquibaseWorking{session: before, coordinator: &liquibaseSessionCoordinator{journal: q, runtime: r}, rt: &jobRuntime{}}
			err := m.executeNormalLiquibaseStep(t.Context(), q, r, p, taskState{PlanTask: PlanTask{TaskID: "one"}}, queue.ExecutionBinding{Digest: "execution"}, w)
			if err == nil || w.session != before {
				t.Fatal("substituted read lost exact cleanup locator", err)
			}
			if q.reads != 1 || q.restarts != 0 || q.ready != 0 || journal.pending || runtime.calls != 0 || adapter.resumeCalls != 0 || adapter.prepareCalls != 0 {
				t.Fatal("substituted session reached effects", q.reads, runtime.calls)
			}
		})
	}
}
