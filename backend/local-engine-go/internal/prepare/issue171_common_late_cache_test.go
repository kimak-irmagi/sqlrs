package prepare

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
)

type issue171LateCacheJournal struct {
	*queue.SQLiteStore
	original      string
	afterPlan     func([]queue.TaskRecord)
	beforeSuccess func() error
	writes        int
}

func (q *issue171LateCacheJournal) ReplaceTasks(ctx context.Context, job string, tasks []queue.TaskRecord) error {
	if err := q.SQLiteStore.ReplaceTasks(ctx, job, tasks); err != nil {
		return err
	}
	if q.original == "" {
		q.original = job
	}
	if job == q.original && q.afterPlan != nil {
		callback := q.afterPlan
		q.afterPlan = nil
		callback(tasks)
	}
	return nil
}
func (q *issue171LateCacheJournal) UpdateTask(ctx context.Context, job, task string, u queue.TaskUpdate) error {
	completion := job == q.original && task == "execute-0" && u.Status != nil && *u.Status == StatusSucceeded
	if completion && q.beforeSuccess != nil {
		if err := q.beforeSuccess(); err != nil {
			return err
		}
	}
	err := q.SQLiteStore.UpdateTask(ctx, job, task, u)
	if err == nil && completion {
		q.writes++
	}
	return err
}

type issue171LateCacheFS struct {
	statefs.StateFS
	target      string
	afterEnsure func()
}

func (f *issue171LateCacheFS) EnsureStateDir(ctx context.Context, path string) error {
	if err := f.StateFS.EnsureStateDir(ctx, path); err != nil {
		return err
	}
	if path == f.target && f.afterEnsure != nil {
		callback := f.afterEnsure
		f.afterEnsure = nil
		callback()
	}
	return nil
}
func (f *issue171LateCacheFS) CheckRemoval(ctx context.Context, path string) error {
	if preflight, ok := f.StateFS.(statefs.RemovalPreflight); ok {
		return preflight.CheckRemoval(ctx, path)
	}
	return nil
}

// A04 reaches both common executor hit sites with actual normal producers.
// A real miss plan is followed by a donor before execution, or after the first
// miss and before state-build locking. No unrelated goroutine owns eviction
// exclusion at the exact successful task writer: its independent descriptor
// probe must fail because this admission owns it. Planned-hit winner ordering
// is separately qualified; these cases do not claim a native SQL/race proof.
// Requirements: issue171 delivery plan section 4A, both common cache hit sites.
func TestIssue171A04CommonLatePublication(t *testing.T) {
	for _, route := range []string{"before-executor-hit", "before-build-lock-hit"} {
		t.Run(route, func(t *testing.T) {
			m, p, _, _, runtime := newIssue174Workflow(t)
			m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
			m.async = false
			sequence := 0
			m.idGen = func() (string, error) { sequence++; return fmt.Sprintf("issue171-late-cache-%d", sequence), nil }
			sql := &fakePsqlRunner{output: "SELECT 1\n"}
			m.psql = sql
			req := Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
			base := m.queue.(*queue.SQLiteStore)
			journal := &issue171LateCacheJournal{SQLiteStore: base}
			m.queue = journal
			var source string
			donors, probes := 0, 0
			publish := func() {
				donors++
				donor, err := m.Submit(t.Context(), req)
				if err != nil {
					t.Fatal(err)
				}
				status, found := m.Get(donor.JobID)
				if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.StateID != source || len(sql.runs) != 1 {
					t.Fatal("real late donor failed", status.Error)
				}
				journal.beforeSuccess = func() error {
					probes++
					probe, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
					defer cancel()
					if err := withEvictLock(probe, m.stateStoreRoot, func() error { return nil }); !errors.Is(err, context.DeadlineExceeded) {
						return fmt.Errorf("late cached completion bypassed descriptor: %v", err)
					}
					return nil
				}
			}
			journal.afterPlan = func(tasks []queue.TaskRecord) {
				for _, task := range tasks {
					if task.Type == "state_execute" {
						if task.Cached == nil || *task.Cached || task.OutputStateID == nil {
							t.Fatal("original plan was not an actual cache miss")
						}
						source = *task.OutputStateID
					}
				}
				if source == "" {
					t.Fatal("normal plan omitted state task")
				}
				if route == "before-executor-hit" {
					publish()
					return
				}
				dir, err := m.statefs.StateDir(m.stateStoreRoot, req.ImageID, source)
				if err != nil {
					t.Fatal(err)
				}
				m.statefs = &issue171LateCacheFS{StateFS: m.statefs, target: dir, afterEnsure: publish}
			}
			accepted, err := m.Submit(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			status, found := m.Get(accepted.JobID)
			if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.StateID != source || donors != 1 || probes != 1 || journal.writes != 1 || len(sql.runs) != 1 {
				t.Fatal("late hit lost admission, repeated completion or ran SQL", status.Error, donors, probes, journal.writes, len(sql.runs))
			}
			entry, found, err := m.store.GetState(t.Context(), source)
			if err != nil || !found || entry.RefCount != 2 {
				t.Fatal("normal instances did not retain the exact donor", err, entry.RefCount)
			}
			dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, source)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
			if err != nil || string(data) != "owned baseline\n" {
				t.Fatal("late hit changed independent source bytes", err)
			}
		})
	}
}
