// Audited reuse: issue173-completion-program-2026-12-07.md F05 shared orchestration.
package prepare

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// O01/O03: persist the actual coordinator's cold plan before a separate normal
// request publishes its cache. Resume the unexecuted/interrupted owner through
// the existing worker. No future recovery dispatcher or forged success is used.
type issue174RecoveredPsqlQueue struct {
	*queue.SQLiteStore
	mode, target string
	hits         int
}

func (q *issue174RecoveredPsqlQueue) ListTasks(ctx context.Context, id string) ([]queue.TaskRecord, error) {
	rows, err := q.SQLiteStore.ListTasks(ctx, id)
	if err == nil && id == q.target && q.mode == "task-observation" && q.hits == 0 {
		for i := range rows {
			if rows[i].Type == "state_execute" {
				foreign := "foreign-managed-input"
				rows[i].InputID = &foreign
				q.hits++
				break
			}
		}
	}
	return rows, err
}
func (q *issue174RecoveredPsqlQueue) UpdateJob(ctx context.Context, id string, u queue.JobUpdate) error {
	if id == q.target && q.mode == "drift-signature" && u.Signature != nil {
		q.hits++
		return errIssue174WorkflowRefused
	}
	return q.SQLiteStore.UpdateJob(ctx, id, u)
}
func (q *issue174RecoveredPsqlQueue) ReplaceTasks(ctx context.Context, id string, tasks []queue.TaskRecord) error {
	if id == q.target && q.mode == "drift-save" {
		q.hits++
		return errIssue174WorkflowRefused
	}
	return q.SQLiteStore.ReplaceTasks(ctx, id, tasks)
}
func TestIssue174RecoveredPsqlManagerBoundaryRefusals(t *testing.T) {
	for _, mode := range []string{"cached-control", "drift-control", "task-observation", "cache-read", "source-unavailable", "drift-cache-read", "drift-signature", "drift-save"} {
		t.Run(mode, func(t *testing.T) {
			m, base, _, db, r := newIssue174Workflow(t)
			m.async = false
			sequence := 0
			m.idGen = func() (string, error) { sequence++; return fmt.Sprintf("issue174-recovery-warm-%d", sequence), nil }
			sql := &fakePsqlRunner{output: "SELECT 1\n"}
			m.psql = sql
			file := filepath.Join(m.stateStoreRoot, "owned-recovery-input.sql")
			if err := os.WriteFile(file, []byte("SELECT 1;\n"), 0600); err != nil {
				t.Fatal(err)
			}
			request := Request{PrepareKind: "psql", ImageID: base.request.ImageID, WorkDir: filepath.Dir(file), PsqlArgs: []string{"-f", file}}
			prepared, err := m.prepareRequest(request)
			if err != nil {
				t.Fatal(err)
			}
			if err = m.bindManagedRequest(t.Context(), &prepared, nil); err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			native := m.queue.(*queue.SQLiteStore)
			const job = "issue174-persisted-psql-plan"
			record := queue.JobRecord{JobID: job, Status: StatusQueued, Purpose: "prepare", PrepareKind: "psql", ImageID: request.ImageID, ResolvedImageID: prepared.effectiveImageID(), SnapshotMode: "always", PrepareArgsNormalized: &prepared.argsNormalized, RequestJSON: strPtr(string(raw)), LineageRef: prepared.managed.LineageRef, IdentityDigest: prepared.managed.IdentityDigest, CreatedAt: m.normalTimestamp()}
			if err = native.CreateJob(t.Context(), record); err != nil {
				t.Fatal(err)
			}
			running := StatusRunning
			if err = native.UpdateJob(t.Context(), job, queue.JobUpdate{Status: &running}); err != nil {
				t.Fatal(err)
			}
			tasks, oldState, problem := (&jobCoordinator{m: m}).loadOrPlanTasks(t.Context(), job, prepared)
			if problem != nil || len(tasks) == 0 || oldState == "" {
				t.Fatal("actual cold plan failed", problem)
			}
			if !strings.HasPrefix(mode, "drift") && mode != "source-unavailable" {
				if err = native.UpdateTask(t.Context(), job, "execute-0", queue.TaskUpdate{Status: &running, StartedAt: strPtr(m.normalTimestamp())}); err != nil {
					t.Fatal(err)
				}
			}
			warm, err := m.Submit(t.Context(), request)
			if err != nil {
				t.Fatal(err)
			}
			published, found := m.Get(warm.JobID)
			if !found || published.Status != StatusSucceeded || published.Result == nil || published.Result.StateID != oldState || len(sql.runs) != 1 || len(r.databases) != 1 {
				t.Fatal("normal warm publisher did not establish actual cache", published.Error)
			}
			if strings.HasPrefix(mode, "drift") {
				if err = os.WriteFile(file, []byte("SELECT 2;\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "source-unavailable" {
				if err = os.Remove(file); err != nil {
					t.Fatal(err)
				}
			}
			q := &issue174RecoveredPsqlQueue{SQLiteStore: native, mode: mode, target: job}
			st := &issue174CachedPsqlStore{Store: m.store, armed: mode == "cache-read" || mode == "drift-cache-read"}
			m.queue, m.store = q, st
			peer := issue174ManagerPeer(t, db)
			inventory := issue174ManagerInventory(t, peer)
			starts, passwords, databases := r.starts, r.passwords, len(r.databases)
			m.runJob(prepared, job)
			result, ok := m.Get(job)
			if !ok || m.getRunner(job) != nil {
				t.Fatal("recovered worker lost projection or leaked owner")
			}
			if mode == "cached-control" || mode == "drift-control" {
				wantSQL, wantStates := 1, 1
				if mode == "drift-control" {
					wantSQL, wantStates = 2, 2
				}
				if result.Status != StatusSucceeded || result.Result == nil || result.Result.InstanceID == published.Result.InstanceID || len(sql.runs) != wantSQL || r.passwords != passwords+1 || len(r.databases) != databases+1 {
					t.Fatal("complete recovered control did not publish exact new instance", result.Error)
				}
				if (mode == "cached-control") != (result.Result.StateID == oldState) {
					t.Fatal("recovery used wrong content fingerprint")
				}
				var states int
				if err = db.QueryRow("SELECT count(*) FROM states").Scan(&states); err != nil || states != wantStates {
					t.Fatal("recovery published incorrect state inventory", states, err)
				}
			} else {
				if result.Status != StatusFailed || result.Result != nil || result.Error == nil {
					t.Fatal("reached recovery refusal became success", result.Error)
				}
				messages := map[string]string{"task-observation": "invalid managed task chain", "cache-read": "cannot check recovered state cache", "source-unavailable": "cannot compute psql content hash", "drift-cache-read": "cannot check state cache", "drift-signature": "cannot update job signature", "drift-save": "cannot store tasks"}
				if result.Error.Message != messages[mode] {
					t.Fatal("recovery selected wrong cause", mode, result.Error)
				}
				if (mode == "cache-read" || mode == "drift-cache-read") && st.hits != 1 {
					t.Fatal("missed store refusal", st.hits)
				}
				if (mode == "task-observation" || mode == "drift-signature" || mode == "drift-save") && q.hits != 1 {
					t.Fatal("missed queue refusal", q.hits)
				}
				if len(sql.runs) != 1 || r.starts != starts || r.passwords != passwords || len(r.databases) != databases {
					t.Fatal("recovery refusal replayed SQL or activated replacement")
				}
				after := issue174ManagerInventory(t, peer)
				for table, rows := range inventory {
					if table == "prepare_jobs" || table == "prepare_tasks" || table == "prepare_events" || table == "sqlite_sequence" {
						continue
					}
					if !reflect.DeepEqual(rows, after[table]) {
						t.Fatal("recovery refusal changed private ownership", table)
					}
				}
			}
			previous, exists := m.Get(warm.JobID)
			if !exists || previous.Status != StatusSucceeded || !reflect.DeepEqual(previous.Result, published.Result) {
				t.Fatal("recovery changed unrelated published result")
			}
		})
	}
}
