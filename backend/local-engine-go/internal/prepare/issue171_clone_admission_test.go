package prepare

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

type issue171CloneReader struct {
	store.Store
	onRead func() error
}

func (s *issue171CloneReader) GetState(ctx context.Context, id string) (store.StateEntry, bool, error) {
	entry, ok, err := s.Store.GetState(ctx, id)
	if ok && err == nil && s.onRead != nil {
		if err := s.onRead(); err != nil {
			return store.StateEntry{}, false, err
		}
	}
	return entry, ok, err
}

type issue171CloneFS struct {
	statefs.StateFS
	calls int
}

func (f *issue171CloneFS) Clone(ctx context.Context, src, dst string) (statefs.CloneResult, error) {
	f.calls++
	return f.StateFS.Clone(ctx, src, dst)
}

// A04 in issue171-delivery-plan-2026-12-13.md, section 4A. The real
// assignment must take over source protection before the filesystem copy.
func TestIssue171A04CloneAdmission(t *testing.T) {
	for _, order := range []string{"admission-first", "removal-first"} {
		t.Run(order, func(t *testing.T) {
			m, base, _, _, runtime := newIssue174Workflow(t)
			waiting := &issue171AdmissionWaitContext{Context: t.Context(), wait: make(chan struct{})}
			var beforeRemoval func() error
			fence := func(ctx context.Context, id string, remove func() error) (bool, error) {
				if order == "admission-first" {
					waiting.armed.Store(true)
					return m.GuardStateDeletion(waiting, id, remove)
				}
				if remove == nil {
					return m.GuardStateDeletion(ctx, id, nil)
				}
				return m.GuardStateDeletion(ctx, id, func() error {
					if err := beforeRemoval(); err != nil {
						return err
					}
					return remove()
				})
			}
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
			manager, err := deletion.NewManager(deletion.Options{Store: m.store, Access: m.access, Runtime: m.runtime, StateFS: m.statefs, StateStoreRoot: m.stateStoreRoot, StateDeletionFence: fence})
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

			reader := &issue171CloneReader{Store: m.store}
			fs := &issue171CloneFS{StateFS: m.statefs}
			m.store = reader
			m.statefs = fs
			starts, calls := runtime.starts, len(sql.runs)
			start := func(ctx context.Context) (*jobRuntime, *ErrorResponse) {
				return (&taskExecutor{m: m}).startManagedRuntime(ctx, "issue171-clone", p, input)
			}
			remove := func(want string) error {
				r, ok, err := manager.DeleteState(t.Context(), source, deletion.DeleteOptions{Force: true})
				if err != nil {
					return err
				}
				if !ok || string(r.Outcome) != want {
					return errors.New("unexpected deletion outcome: " + string(r.Outcome))
				}
				return nil
			}
			if order == "removal-first" {
				reads := 0
				reader.onRead = func() error { reads++; return nil }
				observed := false
				beforeRemoval = func() error {
					ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
					defer cancel()
					owned, problem := start(ctx)
					if owned != nil || problem == nil || problem.Details != context.DeadlineExceeded.Error() || reads != 0 {
						return errors.New("clone did not wait before reading the source")
					}
					observed = true
					return nil
				}
				if err := remove(string(deletion.OutcomeDeleted)); err != nil {
					t.Fatal(err)
				}
				owned, problem := start(t.Context())
				if !observed || owned != nil || problem == nil || fs.calls != 0 || runtime.starts != starts || len(sql.runs) != calls {
					t.Fatal("removed source admitted", problem)
				}
				return
			}
			done := make(chan error, 1)
			reader.onRead = func() error {
				reader.onRead = nil
				probe, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
				defer cancel()
				if err := withEvictLock(probe, m.stateStoreRoot, func() error { return nil }); !errors.Is(err, context.DeadlineExceeded) {
					return errors.New("source read outside exclusion")
				}
				go func() { done <- remove(string(deletion.OutcomeBlocked)) }()
				select {
				case <-waiting.wait:
					return nil
				case <-time.After(10 * time.Second):
					return errors.New("deletion did not wait")
				}
			}
			owned, problem := start(t.Context())
			if problem != nil {
				t.Fatal(problem)
			}
			cleanup := &jobRunner{}
			cleanup.setRuntime(owned)
			defer m.cleanupRuntime(context.WithoutCancel(t.Context()), cleanup)
			if reader.onRead != nil {
				t.Fatal("missing source read")
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if fs.calls != 1 || len(sql.runs) != calls {
				t.Fatal("unexpected clone or SQL count")
			}
		})
	}
}
