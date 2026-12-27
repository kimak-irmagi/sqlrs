package prepare

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

type issue171FirstLaunchCut struct {
	*queue.SQLiteStore
	job string
	hit bool
}

func (q *issue171FirstLaunchCut) PlanLiquibaseSession(ctx context.Context, launch queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	if launch.Session.JobID == q.job {
		q.hit = true
		return queue.LiquibaseSessionRecord{}, errors.New("test: first session admission unavailable before effect")
	}
	return q.SQLiteStore.PlanLiquibaseSession(ctx, launch)
}

// Positive control for B11 / RH02. A genuinely cached prefix with no
// working session is distinguishable from a retired predecessor. The reader
// must leave every row unchanged even after opening independent connections.
func TestIssue171B11CachedPrefixFirstLaunch(t *testing.T) {
	m, p, job, db, r := newIssue174FreshWorkflow(t)
	base := m.queue.(*queue.SQLiteStore)
	cut := &issue171FirstLaunchCut{SQLiteStore: base, job: job}
	m.queue = cut
	if outcome := runIssue174Workflow(t, m, p, job); outcome != preparecost.Failed || !cut.hit {
		t.Fatal("missing pre-admission cut", outcome)
	}
	var file string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
		t.Fatal(err)
	}
	before := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
	starts, calls := r.starts, r.invocations
	point, found, err := base.LoadLiquibaseFirstLaunch(t.Context(), job)
	if err != nil || !found || point.Job.JobID != job || point.Task.TaskID != "execute-2" || point.Task.StartedAt == nil || point.Retained != nil {
		t.Fatal("no eligible first launch", found, err)
	}
	var prefix []string
	for _, task := range point.Tasks {
		if task.Type == "state_execute" && task.Status == StatusSucceeded && task.Cached != nil && *task.Cached {
			prefix = append(prefix, task.TaskID)
		}
	}
	if !reflect.DeepEqual(prefix, []string{"execute-0", "execute-1"}) {
		t.Fatal("prefix", prefix)
	}
	for range 2 {
		fresh, _ := issue171ReopenPrepare(t, m, file)
		next, ok, err := fresh.queue.(*queue.SQLiteStore).LoadLiquibaseFirstLaunch(t.Context(), job)
		if err != nil || !ok || !reflect.DeepEqual(next, point) {
			t.Fatal("saved first launch changed", err)
		}
	}
	if r.starts != starts || r.invocations != calls || !reflect.DeepEqual(before, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
		t.Fatal("read changed runtime or journal")
	}
}
