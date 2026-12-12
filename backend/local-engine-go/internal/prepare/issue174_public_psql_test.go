// Audited reuse: issue173-completion-program-2026-12-07.md F05 shared orchestration.
package prepare

import (
	"fmt"
	"reflect"
	"testing"
)

// O03 connects the existing managed psql path through actual admission, access,
// copy snapshots and instance publication. The observing SQL runner records
// exact invocation inputs; this is consumer evidence, not PostgreSQL execution.
func TestIssue174PublicManagedPsqlWorkflow(t *testing.T) {
	m, p, _, db, r := newIssue174Workflow(t)
	m.async = false
	sequence := 0
	m.idGen = func() (string, error) { sequence++; return fmt.Sprintf("issue174-psql-%d", sequence), nil }
	runner := &fakePsqlRunner{output: "SELECT 1\n"}
	m.psql = runner
	request := Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
	a, err := m.Submit(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	status, found := m.Get(a.JobID)
	if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.DSN == "" || status.Error != nil {
		t.Fatal("managed psql did not publish", status.Error)
	}
	if len(runner.runs) != 1 || len(runner.instances) != 1 || runner.runs[0].Secret == nil {
		t.Fatal("managed psql lost one bound invocation")
	}
	wantArgs := []string{"psql", "-h", "127.0.0.1", "-p", "5432", "-U", runner.instances[0].Binding.Username, "-d", "postgres", "-c", "SELECT 1"}
	if runner.runs[0].Secret.Purpose != "bootstrap" || !reflect.DeepEqual(runner.runs[0].Args, wantArgs) {
		t.Fatal("managed psql lost exact args/bootstrap binding")
	}
	if len(r.databases) != 1 || r.passwords != 1 || m.getRunner(a.JobID) != nil {
		t.Fatal("managed psql did not complete activation/cleanup")
	}
	var states, instances int
	if err := db.QueryRow("SELECT count(*) FROM states").Scan(&states); err != nil || states != 1 {
		t.Fatal("managed psql did not publish one snapshot", states, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil || instances != 1 {
		t.Fatal("managed psql did not publish one instance", instances, err)
	}
	// The second actual submission must reuse the exact published state,
	// independently activate a new instance and never replay the SQL effect.
	b, err := m.Submit(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	cached, found := m.Get(b.JobID)
	if !found || cached.Status != StatusSucceeded || cached.Result == nil || cached.Result.StateID != status.Result.StateID || cached.Result.InstanceID == status.Result.InstanceID || len(runner.runs) != 1 || r.passwords != 2 {
		t.Fatal("psql cache hit replayed SQL or reused instance authority", cached.Error)
	}
	if err := db.QueryRow("SELECT count(*) FROM states").Scan(&states); err != nil || states != 1 {
		t.Fatal("psql cache hit duplicated state", states, err)
	}
	if len(r.databases) != 2 || m.getRunner(b.JobID) != nil {
		t.Fatal("psql cache hit lost published runtimes or worker cleanup")
	}
}
