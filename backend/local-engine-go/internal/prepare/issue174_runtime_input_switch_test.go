// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// O03, issue174-coverage-program-2026-11-18.md: the managed cleanup fence in
// managed-database-identity-internals.md prevents replacement after uncertain
// stop. This runtime observer qualifies the component protocol, not Docker.
type issue174SwitchRuntime struct {
	*issue174WorkflowRuntime
	refuse                     bool
	stops                      int
	stopCancelled, stopUnbound bool
}

func (r *issue174SwitchRuntime) Stop(ctx context.Context, id string) error {
	r.stops++
	r.stopCancelled = r.stopCancelled || ctx.Err() != nil
	deadline, bounded := ctx.Deadline()
	r.stopUnbound = r.stopUnbound || !bounded || time.Until(deadline) > 16*time.Second
	if r.refuse {
		return errIssue174WorkflowRefused
	}
	return r.issue174WorkflowRuntime.Stop(ctx, id)
}

func TestIssue174ManagedRuntimeInputSwitch(t *testing.T) {
	for _, mode := range []string{"control", "stop-refused", "cancelled"} {
		t.Run(mode, func(t *testing.T) {
			m, base, _, db, runtime := newIssue174Workflow(t)
			m.async = false
			m.idGen = func() (string, error) { return "issue174-switch-warm", nil }
			sql := &fakePsqlRunner{output: "SELECT 1\n"}
			m.psql = sql
			request := Request{PrepareKind: "psql", ImageID: base.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
			warm, err := m.Submit(t.Context(), request)
			if err != nil {
				t.Fatal(err)
			}
			published, found := m.Get(warm.JobID)
			if !found || published.Status != StatusSucceeded || published.Result == nil || len(sql.runs) != 1 || len(runtime.databases) != 1 {
				t.Fatal("actual published source control failed", published.Error)
			}
			prepared, err := m.prepareRequest(request)
			if err != nil {
				t.Fatal(err)
			}
			if err := m.bindManagedRequest(t.Context(), &prepared, nil); err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			const job = "issue174-runtime-input-switch"
			if err := m.queue.CreateJob(t.Context(), queue.JobRecord{JobID: job, Status: StatusRunning, Purpose: "prepare", PrepareKind: "psql", ImageID: request.ImageID, ResolvedImageID: prepared.effectiveImageID(), RequestJSON: strPtr(string(raw)), PrepareArgsNormalized: &prepared.argsNormalized, LineageRef: prepared.managed.LineageRef, IdentityDigest: prepared.managed.IdentityDigest, CreatedAt: m.normalTimestamp()}); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			runner := m.registerRunner(job, cancel)
			observed := &issue174SwitchRuntime{issue174WorkflowRuntime: runtime}
			m.runtime = observed
			t.Cleanup(func() {
				observed.refuse = false
				if err := m.cleanupRuntime(context.Background(), runner); err != nil {
					t.Error("fixture cleanup could not retire its exact owner", err)
				}
				close(runner.done)
				m.unregisterRunner(job)
			})
			imageInput := &TaskInput{Kind: "image", ID: prepared.managed.Key}
			owned, problem := m.executor.ensureRuntime(ctx, job, prepared, imageInput, runner)
			if problem != nil || owned == nil || runner.getRuntime() != owned || len(runtime.databases) != 2 {
				t.Fatal("valid private runtime was not allocated", problem)
			}
			operation := owned.operation
			starts, passwords := runtime.starts, runtime.passwords
			same, problem := m.executor.ensureRuntime(ctx, job, prepared, imageInput, runner)
			if problem != nil || same != owned || runtime.starts != starts || observed.stops != 0 {
				t.Fatal("same bound input failed to reuse exact runtime", problem)
			}
			if mode == "stop-refused" {
				observed.refuse = true
			}
			if mode == "cancelled" {
				cancel()
			}
			stateInput := &TaskInput{Kind: "state", ID: published.Result.StateID}
			next, problem := m.executor.ensureRuntime(ctx, job, prepared, stateInput, runner)
			if observed.stops != 1 || observed.stopCancelled || observed.stopUnbound || len(sql.runs) != 1 || runtime.passwords != passwords {
				t.Fatal("input switch lost bounded uncancelled cleanup or executed SQL/activation")
			}
			target := filepath.Join(m.stateStoreRoot, "jobs", job, "runtime_"+managedOperationRef(m.stateStoreRoot, job, stateInput.Kind, stateInput.ID))
			if mode == "control" {
				if problem != nil || next == nil || runner.getRuntime() != next || runtime.starts != starts+1 || next.operation.Source != stateInput.ID || next.operation.Ref == operation.Ref || next.operation.Target != target {
					t.Fatal("completed cleanup did not bind the new immutable source", problem)
				}
				if _, exists := runtime.databases[owned.instance.ID]; exists {
					t.Fatal("successful switch retained previous runtime")
				}
			} else {
				if next != nil || problem == nil || runtime.starts != starts {
					t.Fatal("refused switch allocated replacement", problem)
				}
				if _, err := os.Lstat(target); !os.IsNotExist(err) {
					t.Fatal("refused switch created a replacement filesystem target", err)
				}
				var assigned int
				if err := db.QueryRow("SELECT count(*) FROM managed_runtime_operations WHERE target_path=?", target).Scan(&assigned); err != nil || assigned != 0 {
					t.Fatal("refused switch assigned replacement authority", assigned, err)
				}
				if mode == "stop-refused" {
					if problem.Code != "internal_error" || problem.Message != "managed runtime cleanup uncertain" || !strings.Contains(problem.Details, errIssue174WorkflowRefused.Error()) || runner.getRuntime() != owned || owned.operation != operation {
						t.Fatal("uncertain stop lost original owner or cause", problem)
					}
					if _, err := os.Lstat(operation.Target); err != nil {
						t.Fatal("uncertain stop erased the exact owned clone", err)
					}
					if _, exists := runtime.databases[owned.instance.ID]; !exists {
						t.Fatal("refused stop fabricated physical retirement")
					}
					observed.refuse = false
					if err := m.cleanupRuntime(context.Background(), runner); err != nil || runner.getRuntime() != nil {
						t.Fatal("explicit cleanup retry lost its original locator", err)
					}
				} else if problem.Code != "cancelled" || runner.getRuntime() != nil {
					t.Fatal("cancelled switch retained runtime or lost cancellation", problem)
				}
			}
			previous, ok := m.Get(warm.JobID)
			if !ok || previous.Status != StatusSucceeded || !reflect.DeepEqual(previous.Result, published.Result) {
				t.Fatal("switch changed independent published authority")
			}
		})
	}
}
