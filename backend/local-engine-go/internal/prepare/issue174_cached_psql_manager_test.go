// Audited reuse: issue173-completion-program-2026-12-07.md F05 shared orchestration.
package prepare

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// O01/O03: existing queue/store ports forward all successful operations to
// actual SQLite. Arm one refusal only after a real cached plan is committed.
type issue174CachedPsqlQueue struct {
	*queue.SQLiteStore
	afterPlan       func(string, []queue.TaskRecord)
	failCachedWrite bool
	writeHits       int
}

func (q *issue174CachedPsqlQueue) ReplaceTasks(ctx context.Context, id string, tasks []queue.TaskRecord) error {
	if err := q.SQLiteStore.ReplaceTasks(ctx, id, tasks); err != nil {
		return err
	}
	if q.afterPlan != nil {
		q.afterPlan(id, tasks)
	}
	return nil
}
func (q *issue174CachedPsqlQueue) UpdateTask(ctx context.Context, id, task string, u queue.TaskUpdate) error {
	if q.failCachedWrite && task == "execute-0" && u.Status != nil && *u.Status == StatusSucceeded {
		q.writeHits++
		return errIssue174WorkflowRefused
	}
	return q.SQLiteStore.UpdateTask(ctx, id, task, u)
}

type issue174CachedPsqlStore struct {
	store.Store
	armed bool
	hits  int
}

func (s *issue174CachedPsqlStore) GetState(ctx context.Context, id string) (store.StateEntry, bool, error) {
	if s.armed {
		s.hits++
		return store.StateEntry{}, false, errIssue174WorkflowRefused
	}
	return s.Store.GetState(ctx, id)
}

func TestIssue174CachedPsqlManagerBoundaryRefusals(t *testing.T) {
	for _, mode := range []string{"control", "cancel-after-plan", "cache-read", "cached-task-write"} {
		t.Run(mode, func(t *testing.T) {
			m, p, _, db, r := newIssue174Workflow(t)
			m.async = false
			sequence := 0
			m.idGen = func() (string, error) { sequence++; return fmt.Sprintf("issue174-cache-boundary-%d", sequence), nil }
			sql := &fakePsqlRunner{output: "SELECT 1\n"}
			m.psql = sql
			request := Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
			warm, err := m.Submit(t.Context(), request)
			if err != nil {
				t.Fatal(err)
			}
			warmStatus, ok := m.Get(warm.JobID)
			if !ok || warmStatus.Status != StatusSucceeded || warmStatus.Result == nil || len(sql.runs) != 1 || len(r.databases) != 1 {
				t.Fatal("real warm-up failed", warmStatus.Error)
			}
			peer := issue174ManagerPeer(t, db)
			starts, passwords, databases := r.starts, r.passwords, len(r.databases)
			native := m.queue.(*queue.SQLiteStore)
			q := &issue174CachedPsqlQueue{SQLiteStore: native}
			st := &issue174CachedPsqlStore{Store: m.store}
			m.queue, m.store = q, st
			plans := 0
			var atCut map[string][]string
			q.afterPlan = func(job string, tasks []queue.TaskRecord) {
				plans++
				if job == warm.JobID {
					t.Fatal("new admission reused warm owner")
				}
				cached := false
				for _, task := range tasks {
					if task.Type == "state_execute" && task.Cached != nil && *task.Cached && task.OutputStateID != nil && *task.OutputStateID == warmStatus.Result.StateID {
						cached = true
					}
				}
				if !cached {
					t.Fatal("refusal did not reach an actually published cache hit")
				}
				atCut = issue174ManagerInventory(t, peer)
				switch mode {
				case "cancel-after-plan":
					runner := m.getRunner(job)
					if runner == nil {
						t.Fatal("cancellation missed owning worker")
					}
					runner.cancel()
				case "cache-read":
					st.armed = true
				case "cached-task-write":
					q.failCachedWrite = true
				}
			}
			accepted, err := m.Submit(t.Context(), request)
			if err != nil {
				t.Fatal("cached admission failed before tested boundary", err)
			}
			result, found := m.Get(accepted.JobID)
			if !found || plans != 1 || atCut == nil || m.getRunner(accepted.JobID) != nil || len(sql.runs) != 1 {
				t.Fatal("cache boundary lost plan, leaked worker or replayed SQL", plans)
			}
			if mode == "control" {
				if result.Status != StatusSucceeded || result.Result == nil || result.Result.StateID != warmStatus.Result.StateID || result.Result.InstanceID == warmStatus.Result.InstanceID || r.passwords != passwords+1 || len(r.databases) != databases+1 {
					t.Fatal("cached control did not publish independent instance", result.Error)
				}
				return
			}
			if result.Status != StatusFailed || result.Result != nil || result.Error == nil {
				t.Fatal("reached refusal became terminal success", result.Error)
			}
			code, message := "internal_error", map[string]string{"cache-read": "cannot check state cache", "cached-task-write": "cannot update task status"}[mode]
			if mode == "cancel-after-plan" {
				code, message = "cancelled", "job cancelled"
			}
			if result.Error.Code != code || result.Error.Message != message {
				t.Fatal("cache refusal changed selected cause", result.Error)
			}
			if mode == "cache-read" && st.hits != 1 || mode == "cached-task-write" && q.writeHits != 1 {
				t.Fatal("refusal missed reached port", st.hits, q.writeHits)
			}
			if r.starts != starts || r.passwords != passwords || len(r.databases) != databases {
				t.Fatal("cache refusal started or activated a replacement runtime")
			}
			after := issue174ManagerInventory(t, peer)
			for table, rows := range atCut {
				if table == "prepare_jobs" || table == "prepare_tasks" || table == "prepare_events" || table == "sqlite_sequence" {
					continue
				}
				if !reflect.DeepEqual(rows, after[table]) {
					t.Fatal("refusal changed independent persistent ownership", table)
				}
			}
			previous, exists := m.Get(warm.JobID)
			if !exists || previous.Status != StatusSucceeded || !reflect.DeepEqual(previous.Result, warmStatus.Result) {
				t.Fatal("refusal changed previous published result")
			}
		})
	}
}
