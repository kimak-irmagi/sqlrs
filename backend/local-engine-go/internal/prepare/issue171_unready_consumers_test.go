package prepare

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
)

// A07 exercises actual normal psql source consumers before and after the A06
// partial-removal boundary. Runtime/SQL are explicit observations; filesystem
// bytes, marker removal, metadata and access-operation writers are real.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func TestIssue171A07UnreadyStateConsumers(t *testing.T) {
	for _, variant := range []string{"cache-lookup", "cache-explanation", "clone-admission", "instance-materialization", "retry-after-partial-removal"} {
		t.Run(variant, func(t *testing.T) {
			m, base, _, _, runtime := newIssue174Workflow(t)
			m.async = false
			sql := &fakePsqlRunner{output: "SELECT 1\n"}
			m.psql = sql
			m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
			req := Request{PrepareKind: "psql", ImageID: base.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
			accepted, err := m.Submit(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			status, found := m.Get(accepted.JobID)
			if !found || status.Status != StatusSucceeded || status.Result == nil {
				t.Fatal("normal source prerequisite", status.Error)
			}
			source := status.Result.StateID
			p, err := m.prepareRequest(req)
			if err != nil {
				t.Fatal(err)
			}
			if err := m.ensureResolvedImageID(t.Context(), "", &p, nil); err != nil {
				t.Fatal(err)
			}
			if err := m.bindManagedRequest(t.Context(), &p, nil); err != nil {
				t.Fatal(err)
			}
			manager, err := deletion.NewManager(deletion.Options{Store: m.store, Access: m.access, Runtime: m.runtime, StateFS: m.statefs, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: m.GuardStateDeletion})
			if err != nil {
				t.Fatal(err)
			}
			// Only the source snapshot is about to be retired. Remove its ordinary
			// published instance legally before attempting the controlled file cut.
			result, exists, err := manager.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
			if err != nil || !exists || result.Outcome != deletion.OutcomeDeleted {
				t.Fatal("ordinary instance retirement", err)
			}
			input := &TaskInput{Kind: "state", ID: source}
			var pending *issue171A07ParkedInstance
			if variant == "instance-materialization" {
				sequence := 0
				m.idGen = func() (string, error) {
					sequence++
					return fmt.Sprintf("issue171-a07-instance-%d", sequence), nil
				}
			}
			consume := func(healthy bool) {
				switch variant {
				case "cache-lookup", "retry-after-partial-removal":
					hit, err := m.isManagedStateCached(source, p)
					if healthy && (err != nil || !hit) {
						t.Fatal("healthy cache control", hit, err)
					}
					if !healthy && hit {
						t.Fatal("unready snapshot remained a cache hit")
					}
				case "cache-explanation":
					explanation, err := m.CacheExplain(t.Context(), req)
					if healthy && (err != nil || explanation.Decision != "hit") {
						t.Fatal("healthy explanation control", explanation.Decision, err)
					}
					if !healthy && err == nil && explanation.Decision == "hit" {
						t.Fatal("explanation advertised an unready snapshot")
					}
				case "clone-admission":
					job := "issue171-clone-unready"
					if healthy {
						job = "issue171-clone-healthy"
					}
					rt, resp := m.executor.startRuntime(t.Context(), job, p, input)
					if healthy {
						if resp != nil || rt == nil {
							t.Fatal("healthy clone admission control", resp)
						}
						runner := &jobRunner{}
						runner.setRuntime(rt)
						if err := m.cleanupRuntime(t.Context(), runner); err != nil {
							t.Fatal(err)
						}
					} else if resp == nil || rt != nil {
						t.Fatal("clone materialized unready source", resp)
					}
				case "instance-materialization":
					if healthy {
						control := issue171A07ParkInstance(t, m, req)
						instance := control.finish(t)
						if instance.Status != StatusSucceeded || instance.Result == nil || instance.Result.StateID != source {
							t.Fatal("healthy instance materialization control", instance.Error)
						}
						result, found, err := manager.DeleteInstance(t.Context(), instance.Result.InstanceID, deletion.DeleteOptions{})
						if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
							t.Fatal("healthy instance cleanup", err)
						}
					} else {
						starts, calls := runtime.starts, len(sql.runs)
						instance := pending.finish(t)
						if instance.Error == nil || instance.Result != nil || instance.Status != StatusFailed || instance.Error.Code != "internal_error" {
							t.Fatal("instance materialized unready source", instance.Error)
						}
						if runtime.starts != starts || len(sql.runs) != calls || pending.runner.getRuntime() != nil {
							t.Fatal("unready source allocated a DB or repeated SQL")
						}
					}
				}
			}
			consume(true)
			if variant == "instance-materialization" {
				// Actual cached admission precedes the source-removal cut. The
				// ordinary worker rechecks readiness only after being released.
				pending = issue171A07ParkInstance(t, m, req)
			}
			entry, found, err := m.store.GetState(t.Context(), source)
			if err != nil || !found || entry.RefCount != 0 {
				t.Fatal("controlled removal source has a live ordinary reference", entry.RefCount, err)
			}
			dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, source)
			if err != nil {
				t.Fatal(err)
			}
			first, second := filepath.Join(dir, "first-payload"), filepath.Join(dir, "retained-payload")
			for _, path := range []string{first, second} {
				if err := os.WriteFile(path, []byte("owned source payload"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			refused := errors.New("actual partial file removal")
			fs := &issue171PartialSourceFS{StateFS: m.statefs, first: first, err: refused}
			started, err := statefs.RemovePublishedState(t.Context(), fs, dir)
			if !started || !errors.Is(err, refused) {
				t.Fatal("partial removal cut not reached", started, err)
			}
			if _, err := os.Stat(first); !os.IsNotExist(err) {
				t.Fatal("first payload was not actually removed", err)
			}
			consume(false)
			if data, err := os.ReadFile(second); err != nil || string(data) != "owned source payload" {
				t.Fatal("consumer changed residual bytes", err)
			}
			if err := statefs.VerifyPublishedMarker(dir, "copy"); err == nil {
				t.Fatal("consumer restored stale readiness")
			}
			if _, found, err := m.store.GetState(t.Context(), source); err != nil || !found {
				t.Fatal("consumer changed retained metadata", err)
			}
			if variant == "retry-after-partial-removal" {
				for retry := 0; retry < 2; retry++ {
					started, err := statefs.RemovePublishedState(t.Context(), m.statefs, dir)
					if !started || err != nil {
						t.Fatal("authorized unready retry did not converge", started, err)
					}
					consume(false)
				}
			}
		})
	}
}

// MP10 changes scheduling only after the actual running-task write. Every
// admission, cached completion and instance owner is produced by public Submit.
type issue171A07InstanceGate struct {
	*queue.SQLiteStore
	ready   chan struct{}
	release chan struct{}
	once    sync.Once
}

func (q *issue171A07InstanceGate) UpdateTask(ctx context.Context, job, task string, update queue.TaskUpdate) error {
	if err := q.SQLiteStore.UpdateTask(ctx, job, task, update); err != nil {
		return err
	}
	if update.Status == nil || *update.Status != StatusRunning {
		return nil
	}
	tasks, err := q.SQLiteStore.ListTasks(ctx, job)
	if err != nil {
		return err
	}
	for _, saved := range tasks {
		if saved.TaskID == task && saved.Type == "prepare_instance" {
			q.once.Do(func() { close(q.ready) })
			select {
			case <-q.release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	return nil
}

type issue171A07ParkedInstance struct {
	m       *PrepareService
	job     string
	gate    *issue171A07InstanceGate
	runner  *jobRunner
	release sync.Once
}

func issue171A07ParkInstance(t *testing.T, m *PrepareService, request Request) *issue171A07ParkedInstance {
	t.Helper()
	var storage *queue.SQLiteStore
	switch prior := m.queue.(type) {
	case *queue.SQLiteStore:
		storage = prior
	case *issue171A07InstanceGate:
		storage = prior.SQLiteStore
	default:
		t.Fatal("actual queue prerequisite missing")
	}
	gate := &issue171A07InstanceGate{SQLiteStore: storage, ready: make(chan struct{}), release: make(chan struct{})}
	m.queue, m.async = gate, true
	accepted, err := m.Submit(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	control := &issue171A07ParkedInstance{m: m, job: accepted.JobID, gate: gate}
	t.Cleanup(func() {
		control.release.Do(func() { close(gate.release) })
		if runner := control.runner; runner != nil {
			select {
			case <-runner.done:
			case <-time.After(30 * time.Second):
				runner.cancel()
				t.Error("actual instance worker did not join before fixture cleanup")
			}
		}
	})
	select {
	case <-gate.ready:
	case <-time.After(30 * time.Second):
		control.runner = m.getRunner(accepted.JobID)
		t.Fatal("normal instance admission did not reach committed running task")
	}
	control.runner = m.getRunner(accepted.JobID)
	if control.runner == nil {
		t.Fatal("actual instance worker missing at pause")
	}
	tasks, err := storage.ListTasks(t.Context(), accepted.JobID)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range tasks {
		if task.Type == "state_execute" && (task.Status != StatusSucceeded || task.Cached == nil || !*task.Cached) {
			t.Fatal("normal instance control did not actually adopt the cache")
		}
	}
	return control
}

func (p *issue171A07ParkedInstance) finish(t *testing.T) Status {
	t.Helper()
	p.release.Do(func() { close(p.gate.release) })
	select {
	case <-p.runner.done:
	case <-time.After(30 * time.Second):
		p.runner.cancel()
		t.Fatal("actual instance worker did not finish")
	}
	status, found := p.m.Get(p.job)
	if !found {
		t.Fatal("actual instance control job disappeared")
	}
	return status
}

type issue171PartialSourceFS struct {
	statefs.StateFS
	first string
	err   error
}

func (f *issue171PartialSourceFS) RemovePath(ctx context.Context, dir string) error {
	if err := statefs.VerifyPublishedMarker(dir, f.Kind()); err == nil {
		return errors.New("backend entered before readiness revocation")
	}
	if err := os.Remove(f.first); err != nil {
		return err
	}
	return f.err
}
