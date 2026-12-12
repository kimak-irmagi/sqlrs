// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"sync"
	"testing"
	"time"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// O01/W03: synchronize with the actual child boundary rather than sleeping.
// Accepted cancellation is durable and idempotent while the registered worker
// owns the invocation; releasing it must settle cleanup before runner.done.
func TestIssue174PublicConnectedCancellation(t *testing.T) {
	m, p, _, db, r := newIssue174Workflow(t)
	m.async = true
	m.idGen = func() (string, error) { return "issue174-public-cancel", nil }
	reached, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	r.afterInvoke = func(engineRuntime.StepCaptureIdentity) { close(reached); <-release }
	a, err := m.Submit(t.Context(), p.request)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-reached:
	case <-time.After(30 * time.Second):
		t.Fatal("submitted worker did not reach child boundary")
	}
	runner := m.getRunner(a.JobID)
	if runner == nil {
		t.Fatal("running child lost registered owner")
	}
	for count := 0; count < 2; count++ {
		_, found, accepted, err := m.Cancel(a.JobID)
		if err != nil || !found || !accepted {
			t.Fatal("live cancellation was not accepted", err)
		}
	}
	var requests int
	if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_job_cancellations WHERE job_id=?", a.JobID).Scan(&requests); err != nil || requests != 1 {
		t.Fatal("repeat cancellation changed immutable request", requests, err)
	}
	unblock()
	select {
	case <-runner.done:
	case <-time.After(30 * time.Second):
		t.Fatal("accepted cancellation did not settle worker")
	}
	status, found := m.Get(a.JobID)
	if !found || status.Status != StatusFailed || status.Error == nil || status.Error.Code != "cancelled" || status.Result != nil {
		t.Fatal("public cancellation lost exact terminal outcome", status.Error)
	}
	if m.getRunner(a.JobID) != nil || r.invocations != 1 || len(r.containers) != 0 || len(r.databases) != 0 {
		t.Fatal("cancelled submitted worker retained resources or executed another child")
	}
	for _, table := range []string{"prepare_liquibase_sessions", "prepare_liquibase_capture_slots"} {
		query := "SELECT count(*) FROM " + table
		if table == "prepare_liquibase_sessions" {
			query += " WHERE retired_at IS NULL"
		}
		var live int
		if err := db.QueryRow(query).Scan(&live); err != nil || live != 0 {
			t.Fatal("cancelled public workflow retained live ownership", table, live, err)
		}
	}
	_, found, done, err := m.EventsSince(a.JobID, 0)
	if err != nil || !found || !done {
		t.Fatal("cancelled terminal stream did not settle", err)
	}
}
