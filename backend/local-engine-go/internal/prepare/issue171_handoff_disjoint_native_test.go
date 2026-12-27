package prepare

import (
	"context"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// B03 / CS05. Pause the real predecessor removal while public deletion of a
// separate leaf completes. A broad eviction lock here would deadlock deletion.
type issue171RetirementRuntime struct {
	*issue171HandoffNativeRuntime
	beforeRemove func()
}

func (r *issue171RetirementRuntime) RemoveStoppedContainer(ctx context.Context, id string) error {
	if r.beforeRemove != nil {
		run := r.beforeRemove
		r.beforeRemove = nil
		run()
	}
	return r.issue171HandoffNativeRuntime.RemoveStoppedContainer(ctx, id)
}

func TestIssue171B03DisjointRemovalNative(t *testing.T) {
	f := newMainPathNativeFixture(t)
	r := &issue171RetirementRuntime{issue171HandoffNativeRuntime: &issue171HandoffNativeRuntime{mainPathNativeRuntime: f.rt}}
	f.m.runtime = r
	d, err := deletion.NewManager(deletion.Options{Store: f.st, Runtime: r, StateFS: f.fs, Access: f.access, StateStoreRoot: f.root, StateDeletionFence: f.m.GuardStateDeletion})
	if err != nil {
		t.Fatal(err)
	}
	var job, target, leaf string
	removed := false
	r.after = func(ctx context.Context, id engineRuntime.StepCaptureIdentity) {
		if len(r.trace) != 2 {
			return
		}
		job = id.JobID
		donor, err := f.m.Submit(ctx, f.req)
		if err != nil {
			t.Fatal(err)
		}
		st, ok := f.m.Get(donor.JobID)
		if !ok || st.Result == nil || st.Status != StatusSucceeded {
			t.Fatal("donor", st.Error)
		}
		mainPathAssertRows(t, ctx, st.Result.DSN, 3, 2)
		leaf = st.Result.StateID
		tasks, err := f.q.ListTasks(ctx, donor.JobID)
		if err != nil {
			t.Fatal(err)
		}
		for _, task := range tasks {
			if task.TaskID == id.TaskID {
				target = *task.OutputStateID
			}
		}
		if target == "" || target == leaf {
			t.Fatal("need separate donor leaf")
		}
		if res, ok, err := d.DeleteInstance(ctx, st.Result.InstanceID, deletion.DeleteOptions{}); err != nil || !ok || res.Outcome != deletion.OutcomeDeleted {
			t.Fatal("donor instance", err)
		}
		r.beforeRemove = func() {
			probe, stop := context.WithTimeout(ctx, 30*time.Second)
			defer stop()
			choice, found, err := f.q.LoadLiquibaseCacheTarget(probe, job, id.TaskID, 1)
			if err != nil || !found || choice.TargetStateID != target || choice.TransferredAt != nil || choice.ReleasedAt != nil {
				t.Fatal("no active selection during removal", err)
			}
			if res, ok, err := d.DeleteState(probe, leaf, deletion.DeleteOptions{}); err != nil || !ok || res.Outcome != deletion.OutcomeDeleted {
				t.Fatal("unrelated leaf blocked", res.Outcome, err)
			}
			if _, ok, err := f.st.GetState(probe, leaf); err != nil || ok {
				t.Fatal("leaf survived", err)
			}
			if res, ok, err := d.DeleteState(probe, target, deletion.DeleteOptions{}); err != nil || !ok || res.Outcome != deletion.OutcomeBlocked {
				t.Fatal("lost selection pin", res.Outcome, err)
			}
			removed = true
		}
	}
	accepted, err := f.m.Submit(f.ctx, f.req)
	if err != nil {
		t.Fatal(err)
	}
	st, ok := f.m.Get(accepted.JobID)
	if !removed || accepted.JobID != job || !ok || st.Status != StatusSucceeded || st.Result == nil || st.Result.StateID != leaf {
		t.Fatal("suffix after retirement", removed, st.Error)
	}
	mainPathAssertRows(t, f.ctx, st.Result.DSN, 3, 2)
	if len(r.trace) != 5 || r.trace[4].identity.JobID != job || r.trace[4].identity.TaskID == r.trace[1].identity.TaskID || r.trace[4].database == r.trace[1].database {
		t.Fatal("unexpected successor trace", len(r.trace))
	}
	if res, ok, err := d.DeleteInstance(f.ctx, st.Result.InstanceID, deletion.DeleteOptions{}); err != nil || !ok || res.Outcome != deletion.OutcomeDeleted {
		t.Fatal("instance cleanup", err)
	}
	for _, runtimeID := range r.allocated {
		if err := r.VerifyContainerAbsent(f.ctx, runtimeID); err != nil {
			t.Fatal("temporary resource survived", err)
		}
	}
}
