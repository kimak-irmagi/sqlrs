package prepare

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// BC1/BC2. Intervene at the transaction boundary, after physical cleanup.
func bcObserve(q *issue171RetiredHistoryObserver, cut string, arrive func()) {
	hook := func(queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, *queue.LiquibaseSessionLaunch, string) {
		arrive()
	}
	noop := func(queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, *queue.LiquibaseSessionLaunch, string) {
	}
	q.before, q.after = hook, noop
	if cut == "transferred" {
		q.before, q.after = noop, hook
	}
}

func TestIssue171BCOutcomes(t *testing.T) {
	for _, cut := range []string{"failure", "cancel", "transferred"} {
		for _, task := range []string{"execute-1", "execute-2"} {
			t.Run(cut+"/"+task, func(t *testing.T) {
				m, p, job, db, r := newIssue174Workflow(t)
				rt := &bcRuntime{issue174WorkflowRuntime: r, namesByID: map[string]string{}, removed: map[string]int{}}
				m.runtime = rt
				base := m.queue.(*queue.SQLiteStore)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				runner := m.registerRunner(job, cancel)
				defer func() { close(runner.done); m.unregisterRunner(job) }()

				observed := 0
				observer := &issue171RetiredHistoryObserver{SQLiteStore: base, job: job}
				m.queue = observer
				want, code := preparecost.Cancelled, "cancelled"
				if cut == "failure" {
					want, code = preparecost.Failed, "storage_unavailable"
				}
				var starts, calls int
				bcObserve(observer, cut, func() {
					observed++
					starts, calls = r.starts, r.invocations
					if cut == "failure" {
						_, err := base.SelectLiquibaseJobFailure(t.Context(), job, finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "storage_unavailable", Message: "application storage failure"}}, m.normalTimestamp())
						if err != nil {
							t.Fatal(err)
						}
					} else {
						_, found, ok, err := m.Cancel(job)
						if err != nil || !ok || !found {
							t.Fatal("cancellation", err)
						}
					}
				})
				r.afterInvoke = func(id engineRuntime.StepCaptureIdentity) {
					if id.JobID != job || id.TaskID != task {
						return
					}
					donor := job + "-planned-cancel"
					req := admitIssue174WorkflowAgain(t, m, p, donor, "prepare")
					if runIssue174Workflow(t, m, req, donor) != preparecost.Succeeded {
						t.Fatal("donor failed")
					}
				}
				outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, runner, p, job)
				status, found := m.Get(job)
				var live int
				if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=? AND retired_at IS NULL", job).Scan(&live); err != nil {
					t.Fatal(err)
				}

				if observed != 1 || !found || status.Status != StatusFailed || outcome != want || live != 0 || status.Error == nil || status.Error.Code != code || status.Result != nil {
					t.Fatal("outcome", observed, status.Status, status.Error, live)
				}
				if r.starts != starts || r.invocations != calls || len(r.containers) != 0 || len(r.databases) != 1 {
					t.Fatal("new work or leaked resources")
				}
				for id, n := range rt.removed {
					if n != 1 {
						t.Fatal("duplicate removal", id, n)
					}
				}
				history, ok, err := base.LoadLiquibaseCacheSelectionHistory(t.Context(), job, task, 1)
				if err != nil || !ok || history.OriginalInvocation.Completion == nil || history.OriginalInvocation.Completion.ExitCode != 0 {
					t.Fatal("missing child", err)
				}
				choice := history.Selection
				transfer := cut == "transferred"
				suffix := transfer && task == "execute-1"
				if (choice.TransferredAt != nil) != transfer || (choice.ReleasedAt != nil) == transfer || (choice.SuccessorSessionID != nil) != suffix {
					t.Fatal("wrong disposition")
				}
				if suffix && (history.SuccessorSession == nil || history.SuccessorSession.RetiredAt == nil || history.SuccessorClone == nil || history.SuccessorClone.Phase != "released") {
					t.Fatal("still owned")
				}
				var file string
				if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
					t.Fatal(err)
				}
				for range 2 {
					peer, err := sql.Open("sqlite", file)
					if err != nil {
						t.Fatal(err)
					}
					opened, err := queue.New(peer)
					if err != nil {
						peer.Close()
						t.Fatal(err)
					}
					got, ok, err := opened.LoadLiquibaseCacheSelectionHistory(t.Context(), job, task, 1)
					if peer.Close() != nil || err != nil || !ok || !reflect.DeepEqual(got, history) {
						t.Fatal("history changed", err)
					}
				}
				entry, found, err := m.store.GetState(t.Context(), history.Selection.TargetStateID)
				if err != nil || !found {
					t.Fatal("independent SQL2 donor disappeared", err)
				}
				dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, entry.StateID)
				if err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
				if err != nil || string(data) != "owned baseline\n" {
					t.Fatal("independent donor bytes changed", err)
				}
			})
		}
	}
}

// Track the planned database namespace independently of the live donor.
type bcRuntime struct {
	*issue174WorkflowRuntime
	namesByID map[string]string
	removed   map[string]int
}

func (r *bcRuntime) StartManaged(ctx context.Context, req engineRuntime.ManagedStartRequest) (engineRuntime.Instance, error) {
	i, err := r.issue174WorkflowRuntime.StartManaged(ctx, req)
	if err == nil {
		r.namesByID[i.ID] = req.Name
	}
	return i, err
}
func (r *bcRuntime) InspectNamedDatabaseContainer(ctx context.Context, name string) (engineRuntime.ContainerInspection, bool, error) {
	for id := range r.databases {
		if name == r.namesByID[id] {
			return engineRuntime.ContainerInspection{ID: id}, true, nil
		}
	}
	return engineRuntime.ContainerInspection{}, false, ctx.Err()
}
func (r *bcRuntime) Stop(ctx context.Context, id string) error {
	r.removed[id]++
	return r.issue174WorkflowRuntime.Stop(ctx, id)
}
func (r *bcRuntime) RemoveStoppedContainer(ctx context.Context, id string) error {
	r.removed[id]++
	return r.issue174WorkflowRuntime.RemoveStoppedContainer(ctx, id)
}

func TestIssue171BC3Absence(t *testing.T) {
	m, _, job, _, r := newIssue174Workflow(t)
	s := queue.LiquibaseSessionRecord{JobID: job, PlannedRunnerName: "runner"}
	c := queue.ClonePlan{PlannedRuntimeName: "database", Ref: "jobs/" + job + "/runtime_planned"}
	dir := filepath.Join(m.stateStoreRoot, c.Ref)
	if err := os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		t.Fatal(err)
	}
	for _, cut := range []string{"runner-error", "runner-present", "database-error", "database-present", "directory", "absent"} {
		t.Run(cut, func(t *testing.T) {
			observer := &bwInspect{issue174WorkflowRuntime: r, q: &bwStartup{cut: cut}, runner: s.PlannedRunnerName, database: c.PlannedRuntimeName}
			if cut == "directory" {
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				defer os.Remove(dir)
			}
			err := m.verifyUnmaterializedSession(observer)(t.Context(), s, c)
			if (err == nil) != (cut == "absent") || cut != "directory" && cut != "absent" && !observer.q.fired {
				t.Fatal("wrong absence result", err)
			}
		})
	}
}
