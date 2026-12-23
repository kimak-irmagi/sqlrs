package prepare

import (
	"context"
	"fmt"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// A02's independent lifetimes use two actual public normal psql jobs. The
// second really adopts the first output through fenced cached admission; it
// finishes while the first is still unfinished. No status/result row is forged
// and no SQL success is inferred from a missing attempt/session.
// Requirements: issue171 delivery section 4A, CC04 independent published owners.
func TestIssue171A02PublishedOutputLifetimes(t *testing.T) {
	m, p, _, db, runtime := newIssue174Workflow(t)
	m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
	m.async = false
	sql := &fakePsqlRunner{output: "SELECT 1\n"}
	m.psql = sql
	sequence := 0
	m.idGen = func() (string, error) {
		sequence++
		return fmt.Sprintf("issue171-output-owner-%d", sequence), nil
	}
	q := m.queue.(*queue.SQLiteStore)
	request := Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
	var output string
	observed := 0
	check := func(ctx context.Context, want int) {
		t.Helper()
		var owners int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM prepare_tasks t JOIN prepare_jobs j USING(job_id)
WHERE t.output_state_id=? AND t.type='state_execute' AND t.status='succeeded'
AND j.status IN ('queued','running','recovery_required') AND j.purpose='prepare' AND j.plan_only=0`, output).Scan(&owners); err != nil || owners != want {
			t.Fatal("literal independent output owners", owners, want, err)
		}
		for _, read := range []func(context.Context, string) (bool, error){q.IsStatePinnedForPrepare, func(ctx context.Context, id string) (bool, error) {
			return store.PrepareProtectsState(ctx, m.store, id)
		}} {
			if held, err := read(ctx, output); err != nil || held != (want > 0) {
				t.Fatal("one owner's completion erased another output owner", held, want, err)
			}
		}
	}
	m.queue = &issue171PsqlOwnerJournal{SQLiteStore: q, after: func(ctx context.Context, job, taskID string) {
		tasks, err := q.ListTasks(ctx, job)
		if err != nil {
			t.Fatal(err)
		}
		for _, task := range tasks {
			if task.TaskID != taskID || task.Type != "state_execute" {
				continue
			}
			if task.OutputStateID == nil || task.Status != StatusSucceeded {
				t.Fatal("actual completed output prerequisite missing")
			}
			observed++
			if output == "" {
				output = *task.OutputStateID
			} else if output != *task.OutputStateID || task.Cached == nil || !*task.Cached {
				t.Fatal("second normal owner did not adopt the same real cache entry")
			}
			if job == "issue171-output-owner-1" {
				check(ctx, 1)
				second, err := m.Submit(ctx, request)
				if err != nil {
					t.Fatal(err)
				}
				status, found := m.Get(second.JobID)
				if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.StateID != output {
					t.Fatal("second independent owner did not really finish", status.Error)
				}
				check(ctx, 1)
			} else if job == "issue171-output-owner-2" {
				check(ctx, 2)
			} else {
				t.Fatal("unexpected output owner")
			}
		}
	}}
	first, err := m.Submit(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	status, found := m.Get(first.JobID)
	if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.StateID != output || observed != 2 || len(sql.runs) != 1 {
		t.Fatal("normal output lifetime control incomplete", status.Error, observed, len(sql.runs))
	}
	check(t.Context(), 0)
	entry, found, err := m.store.GetState(t.Context(), output)
	if err != nil || !found || entry.RefCount != 2 {
		t.Fatal("completed jobs lost ordinary instance references", entry.RefCount, err)
	}
}
