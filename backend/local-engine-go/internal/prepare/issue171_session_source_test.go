package prepare

import (
	"context"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

// A04, issue171 delivery §4A. A real admitted prefix already owns its
// output. Verify the separate durable clone/cursor reference at session plan.
type issue171SessionSource struct {
	*queue.SQLiteStore
	root   string
	source string
}

func (q *issue171SessionSource) PlanLiquibaseSession(ctx context.Context, launch queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	if err := issue171CheckPublicationLock(ctx, q.root); err != nil {
		return queue.LiquibaseSessionRecord{}, err
	}
	q.source = launch.Clone.SourceStateID
	return q.SQLiteStore.PlanLiquibaseSession(ctx, launch)
}

func TestIssue171A04SessionSource(t *testing.T) {
	m, p, job, _, runtime := newIssue174FreshWorkflow(t)
	q := &issue171SessionSource{SQLiteStore: m.queue.(*queue.SQLiteStore), root: m.stateStoreRoot}
	m.queue = q
	outcome := runIssue174Workflow(t, m, p, job)
	tasks, err := q.ListTasks(t.Context(), job)
	if err != nil {
		t.Fatal(err)
	}
	var prefix string
	for _, task := range tasks {
		if task.TaskID == "execute-1" && task.Status == StatusSucceeded && task.OutputStateID != nil {
			prefix = *task.OutputStateID
		}
	}
	if outcome != preparecost.Succeeded || prefix == "" || q.source != prefix || runtime.invocations != 4 || runtime.starts != 3 {
		t.Fatal("session did not retain the admitted prefix", outcome, q.source, prefix, runtime.invocations, runtime.starts)
	}
}
