package prepare

import (
	"context"
	"fmt"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

type issue171DisjointNativeRuntime struct {
	*mainPathNativeRuntime
	target  string
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (r *issue171DisjointNativeRuntime) StopManaged(ctx context.Context, binding managedidentity.RuntimeBinding) error {
	if binding.RuntimeRef == r.target {
		r.once.Do(func() { close(r.entered) })
		select {
		case <-r.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return r.DockerRuntime.StopManaged(ctx, binding)
}

type issue171DisjointAdmissionJournal struct {
	*queue.SQLiteStore
	target   string
	admitted chan string
	once     sync.Once
}

func (q *issue171DisjointAdmissionJournal) UpdateTask(ctx context.Context, job, task string, update queue.TaskUpdate) error {
	if err := q.SQLiteStore.UpdateTask(ctx, job, task, update); err != nil {
		return err
	}
	if update.Status == nil || *update.Status != StatusSucceeded || update.Cached == nil || !*update.Cached {
		return nil
	}
	tasks, err := q.SQLiteStore.ListTasks(ctx, job)
	if err != nil {
		return err
	}
	for _, saved := range tasks {
		if saved.TaskID == task && saved.Type == "state_execute" && valueOrEmpty(saved.OutputStateID) == q.target && saved.Status == StatusSucceeded {
			q.once.Do(func() { q.admitted <- job })
		}
	}
	return nil
}

// TestIssue171A10DisjointDeletionNative pauses the actual managed-runtime stop
// boundary of an authorized state/instance deletion. A separate normal psql
// cached task must acquire the common descriptor and commit its real output pin
// before the native stop is released. Both owners are inspected before fallback.
// Requirements: issue171 delivery section 4A, A10/DF05; no native work in eviction exclusion.
func TestIssue171A10DisjointDeletionNative(t *testing.T) {
	f := newMainPathNativeFixture(t)
	runtime := &issue171DisjointNativeRuntime{mainPathNativeRuntime: f.rt, entered: make(chan struct{}), release: make(chan struct{})}
	f.m.runtime, f.m.dbms = runtime, dbms.NewPostgres(runtime)
	request := Request{PrepareKind: "psql", ImageID: f.req.ImageID, PsqlArgs: []string{"-c", "CREATE TABLE sqlrs_disjoint_probe(id integer PRIMARY KEY); INSERT INTO sqlrs_disjoint_probe VALUES(1);"}}
	warm, err := f.m.Submit(f.ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	b, found := f.m.Get(warm.JobID)
	if !found || b.Status != StatusSucceeded || b.Result == nil {
		t.Fatal("real independent psql source prerequisite failed", b.Status, b.Error)
	}
	issue171AssertDisjointRows(t, f.ctx, b.Result.DSN)
	aJob, err := f.m.Submit(f.ctx, f.req)
	if err != nil {
		t.Fatal(err)
	}
	a, found := f.m.Get(aJob.JobID)
	if !found || a.Status != StatusSucceeded || a.Result == nil || a.Result.StateID == b.Result.StateID {
		t.Fatal("real disjoint deletion prerequisite failed", a.Status, a.Error)
	}
	mainPathAssertRows(t, f.ctx, a.Result.DSN, 3, 2)
	instance, found, err := f.st.GetInstance(f.ctx, a.Result.InstanceID)
	if err != nil || !found || instance.RuntimeID == nil {
		t.Fatal("native retirement target lacks its original instance", err)
	}
	runtime.target = *instance.RuntimeID
	journal := &issue171DisjointAdmissionJournal{SQLiteStore: f.q, target: b.Result.StateID, admitted: make(chan string, 1)}
	f.m.queue = journal
	d, err := deletion.NewManager(deletion.Options{Store: f.st, Runtime: runtime, StateFS: f.fs, Access: f.access, StateStoreRoot: f.root, StateDeletionFence: f.m.GuardStateDeletion})
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	var releaseOnce sync.Once
	open := func() { releaseOnce.Do(func() { close(runtime.release) }) }
	t.Cleanup(func() {
		open()
		done := make(chan struct{})
		go func() { workers.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(90 * time.Second):
			t.Error("disjoint native workers did not finish before fixture fallback")
		}
	})
	type deleteReply struct {
		result deletion.DeleteResult
		found  bool
		err    error
	}
	deleted := make(chan deleteReply, 1)
	workers.Add(1)
	go func() {
		defer workers.Done()
		result, found, err := d.DeleteState(f.ctx, a.Result.StateID, deletion.DeleteOptions{Recurse: true, Force: true})
		deleted <- deleteReply{result, found, err}
	}()
	select {
	case <-runtime.entered:
	case reply := <-deleted:
		t.Fatal("authorized deletion did not reach actual native retirement", reply.found, reply.result.Outcome, reply.err)
	case <-time.After(90 * time.Second):
		t.Fatal("actual native retirement boundary was not reached")
	}
	probe, cancel := context.WithTimeout(f.ctx, 10*time.Second)
	err = withEvictLock(probe, f.root, func() error { return nil })
	cancel()
	if err != nil {
		t.Fatal("native retirement holds common admission exclusion", err)
	}
	type submitReply struct {
		accepted Accepted
		err      error
	}
	submitted := make(chan submitReply, 1)
	workers.Add(1)
	go func() {
		defer workers.Done()
		accepted, err := f.m.Submit(f.ctx, request)
		submitted <- submitReply{accepted, err}
	}()
	var admittedJob string
	select {
	case admittedJob = <-journal.admitted:
	case reply := <-submitted:
		t.Fatal("independent worker finished without observed source admission", reply.accepted.JobID, reply.err)
	case <-time.After(90 * time.Second):
		t.Fatal("independent cached admission blocked behind native retirement")
	}
	open()
	removal := <-deleted
	if removal.err != nil || !removal.found || removal.result.Outcome != deletion.OutcomeDeleted {
		t.Fatal("native state retirement failed after disjoint admission", removal.found, removal.result.Outcome, removal.err)
	}
	completion := <-submitted
	if completion.err != nil || completion.accepted.JobID != admittedJob {
		t.Fatal("independent worker admission/result mismatch", completion.err)
	}
	second, found := f.m.Get(admittedJob)
	if !found || second.Status != StatusSucceeded || second.Result == nil || second.Result.StateID != b.Result.StateID {
		t.Fatal("independent cached prepare failed", second.Status, second.Error)
	}
	issue171AssertDisjointRows(t, f.ctx, b.Result.DSN)
	issue171AssertDisjointRows(t, f.ctx, second.Result.DSN)
	keep := map[string]bool{}
	for _, id := range []string{b.Result.InstanceID, second.Result.InstanceID} {
		entry, found, err := f.st.GetInstance(f.ctx, id)
		if err != nil || !found || entry.RuntimeID == nil {
			t.Fatal("disjoint admission lost a real independent instance", err)
		}
		keep[*entry.RuntimeID] = true
	}
	if _, found, err := f.st.GetState(f.ctx, a.Result.StateID); err != nil || found {
		t.Fatal("retired state metadata survived successful deletion", found, err)
	}
	for _, id := range f.rt.allocated {
		err := exec.CommandContext(f.ctx, "docker", "inspect", id).Run()
		if keep[id] != (err == nil) {
			t.Fatal("disjoint native inventory differs before fallback", id, err)
		}
	}
	for _, id := range []string{b.Result.InstanceID, second.Result.InstanceID} {
		result, found, err := d.DeleteInstance(f.ctx, id, deletion.DeleteOptions{})
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("independent native instance cleanup failed", found, result.Outcome, err)
		}
	}
	for _, id := range f.rt.allocated {
		if err := exec.CommandContext(f.ctx, "docker", "inspect", id).Run(); err == nil {
			t.Fatal("owned disjoint runtime remains before fallback", id)
		}
	}
}

func issue171AssertDisjointRows(t *testing.T, ctx context.Context, dsn string) {
	t.Helper()
	connection, err := pgconn.Connect(ctx, dsn)
	if err != nil {
		t.Fatal("native disjoint data connection unavailable")
	}
	defer connection.Close(context.WithoutCancel(ctx))
	rows, err := connection.Exec(ctx, "SELECT count(*) FROM sqlrs_disjoint_probe;").ReadAll()
	if err != nil || len(rows) != 1 || len(rows[0].Rows) != 1 || len(rows[0].Rows[0]) != 1 || string(rows[0].Rows[0][0]) != "1" {
		t.Fatal(fmt.Sprintf("native disjoint contents differ (result sets=%d)", len(rows)))
	}
}
