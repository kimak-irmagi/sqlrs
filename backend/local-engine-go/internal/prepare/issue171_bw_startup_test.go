package prepare

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

var bwUnavailable = errors.New("test: observation unavailable")

type bwStartup struct {
	*queue.SQLiteStore
	cut           string
	reads, checks int
	fired         bool
}

func (q *bwStartup) LoadFinalization(ctx context.Context, id string) (queue.FinalizationSnapshot, bool, error) {
	q.reads++
	v, ok, err := q.SQLiteStore.LoadFinalization(ctx, id)
	if q.reads == 1 && q.cut == "first-read" || q.reads == 2 && q.cut == "second-read" {
		q.fired = true
		return queue.FinalizationSnapshot{}, false, bwUnavailable
	}
	if q.reads == 2 && q.cut == "changed" {
		q.fired = true
		v.Digest = "changed"
	}
	return v, ok, err
}
func (q *bwStartup) GetJob(ctx context.Context, id string) (queue.JobRecord, bool, error) {
	if q.cut == "job-read" {
		q.fired = true
		return queue.JobRecord{}, false, bwUnavailable
	}
	if q.cut == "missing-job" {
		q.fired = true
		return queue.JobRecord{}, false, nil
	}
	return q.SQLiteStore.GetJob(ctx, id)
}
func (q *bwStartup) CheckLiquibaseProjectionCleanup(ctx context.Context, i queue.FinalizationSnapshot) error {
	q.checks++
	if q.cut == "last-check" && q.checks == 2 {
		q.fired = true
		return bwUnavailable
	}
	return q.SQLiteStore.CheckLiquibaseProjectionCleanup(ctx, i)
}
func (q *bwStartup) LoadLiquibaseFailureOwners(ctx context.Context, i queue.FinalizationSnapshot) (queue.LiquibaseFailureOwners, error) {
	if q.cut == "owners" {
		q.fired = true
		return queue.LiquibaseFailureOwners{}, bwUnavailable
	}
	return q.SQLiteStore.LoadLiquibaseFailureOwners(ctx, i)
}

type bwInspect struct {
	*issue174WorkflowRuntime
	q                *bwStartup
	runner, database string
}

func (r *bwInspect) InspectNamedContainer(ctx context.Context, name string) (engineRuntime.ContainerInspection, bool, error) {
	if name != r.runner {
		return engineRuntime.ContainerInspection{}, false, errors.New("wrong runner")
	}
	if r.q.cut == "runner-error" || r.q.cut == "runner-present" {
		r.q.fired = true
		return bwPresence(r.q.cut == "runner-present")
	}
	return r.issue174WorkflowRuntime.InspectNamedContainer(ctx, name)
}
func (r *bwInspect) InspectNamedDatabaseContainer(ctx context.Context, name string) (engineRuntime.ContainerInspection, bool, error) {
	if name != r.database {
		return engineRuntime.ContainerInspection{}, false, errors.New("wrong DB")
	}
	if r.q.cut == "database-error" || r.q.cut == "database-present" {
		r.q.fired = true
		return bwPresence(r.q.cut == "database-present")
	}
	return r.issue174WorkflowRuntime.InspectNamedDatabaseContainer(ctx, name)
}
func bwPresence(present bool) (engineRuntime.ContainerInspection, bool, error) {
	if present {
		return engineRuntime.ContainerInspection{ID: "observed", Status: "running"}, true, nil
	}
	return engineRuntime.ContainerInspection{}, false, bwUnavailable
}

// BW3, issue171-b-coverage-2026-12-25. Each refusal before retirement
// preserves the complete journal. A refused final check leaves a durable
// retirement and the same pending failure for the next service.
func TestIssue171BW3Startup(t *testing.T) {
	m, p, job, db, r := newIssue174FreshWorkflow(t)
	base := m.queue.(*queue.SQLiteStore)
	inject := &issue171FirstOwnerFailure{SQLiteStore: base, planned: true}
	m.queue = inject
	if runIssue174Workflow(t, m, p, job) != preparecost.Failed || inject.hits != 1 {
		t.Fatal("missing planned owner")
	}
	m.queue = base
	owners, err := base.LoadLiquibaseFailureOwners(t.Context(), inject.intent)
	if err != nil || len(owners.Sessions) != 1 {
		t.Fatal("owner", err)
	}
	s := owners.Sessions[0]
	var clone queue.ClonePlan
	for _, c := range owners.Clones {
		if c.Plan.ID == s.CloneID {
			clone = c.Plan
		}
	}
	if clone.ID == "" {
		t.Fatal("no clone")
	}
	path := filepath.Join(m.stateStoreRoot, filepath.FromSlash(clone.Ref))
	starts, calls := r.starts, r.invocations
	peer := issue174ManagerPeer(t, db)
	before := issue174ManagerInventory(t, peer)
	var file string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
		t.Fatal(err)
	}
	for _, cut := range []string{"live", "first-read", "second-read", "changed", "job-read", "missing-job", "owners", "runner-error", "runner-present", "database-error", "database-present", "directory", "last-check"} {
		t.Run(cut, func(t *testing.T) {
			fresh, _ := issue171ReopenPrepare(t, m, file)
			q := &bwStartup{SQLiteStore: fresh.queue.(*queue.SQLiteStore), cut: cut}
			fresh.queue = q
			fresh.runtime = &bwInspect{issue174WorkflowRuntime: r, q: q, runner: s.PlannedRunnerName, database: clone.PlannedRuntimeName}
			if cut == "live" {
				runner := fresh.registerRunner(job, func() {})
				defer func() { close(runner.done); fresh.unregisterRunner(job) }()
				if err := fresh.Recover(t.Context()); err != nil || q.reads != 0 {
					t.Fatal("active job inspected", err)
				}
			} else {
				if cut == "directory" {
					if err := os.Mkdir(path, 0700); err != nil {
						t.Fatal(err)
					}
					defer func() {
						if err := os.Remove(path); err != nil {
							t.Fatal("directory lost", err)
						}
					}()
				}
				handled, err := fresh.recoverSelectedLiquibaseFailure(t.Context(), job)
				if !handled || err == nil || !q.fired && cut != "directory" {
					t.Fatal("recovery refusal missed", handled, err, q.fired)
				}
			}
			if cut != "last-check" && !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
				t.Fatal("premature retirement")
			}
			status, found := m.Get(job)
			if !found || status.Status != "recovery_required" || status.Result != nil || starts != r.starts || calls != r.invocations {
				t.Fatal("work after uncertainty", status.Status)
			}
		})
	}
	saved, found, err := base.ReadLiquibaseSession(t.Context(), s.SessionID)
	if err != nil || !found || saved.RetiredAt == nil {
		t.Fatal("lost retirement", err)
	}
	fresh, _ := issue171ReopenPrepare(t, m, file)
	if err := fresh.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	status, found := fresh.Get(job)
	if !found || status.Status != StatusFailed || status.Error == nil || status.Error.Code != "storage_unavailable" || starts != r.starts || calls != r.invocations {
		t.Fatal("repair", status.Status, status.Error)
	}
	after := issue174ManagerInventory(t, peer)
	if handled, err := fresh.recoverSelectedLiquibaseFailure(t.Context(), job); !handled || err != nil || !reflect.DeepEqual(after, issue174ManagerInventory(t, peer)) {
		t.Fatal("terminal retry", err)
	}
}
