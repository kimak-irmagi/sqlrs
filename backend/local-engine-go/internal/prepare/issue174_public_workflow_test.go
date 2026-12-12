// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
)

// O01 connects public submission, polling/events and deletion to the same real
// managed metadata and owned files as W01. Access hydration is public only;
// saved job/event bytes must retain logical IDs and an empty DSN.
func TestIssue174PublicConnectedWorkflow(t *testing.T) {
	m, p, _, db, r := newIssue174Workflow(t)
	m.async = false
	sequence := 0
	m.idGen = func() (string, error) { sequence++; return fmt.Sprintf("issue174-public-%d", sequence), nil }
	a, err := m.Submit(t.Context(), p.request)
	if err != nil {
		t.Fatal(err)
	}
	if a.JobID != "issue174-public-1" || a.Status != StatusQueued || a.StatusURL != "/v1/prepare-jobs/"+a.JobID || a.EventsURL != a.StatusURL+"/events" {
		t.Fatal("submission returned wrong durable reference", a)
	}
	status, found := m.Get(a.JobID)
	if !found || status.Status != StatusSucceeded || status.Result == nil || status.Result.DSN == "" || status.Error != nil {
		t.Fatal("public submitted job did not hydrate success", status.Error)
	}
	if m.getRunner(a.JobID) != nil || r.invocations != 3 || len(r.containers) != 0 || len(r.databases) != 1 {
		t.Fatal("submission did not discharge its worker resources")
	}
	events, found, done, err := m.EventsSince(a.JobID, 0)
	if err != nil || !found || !done {
		t.Fatal("terminal events unavailable", err)
	}
	results := 0
	for _, event := range events {
		if event.Result != nil {
			results++
			if !reflect.DeepEqual(event.Result, status.Result) {
				t.Fatal("event and status hydrated different access")
			}
		}
	}
	if results != 1 {
		t.Fatal("terminal result event was lost or duplicated", results)
	}
	var durableDSN string
	if err := db.QueryRow("SELECT json_extract(result_json,'$.dsn') FROM prepare_jobs WHERE job_id=?", a.JobID).Scan(&durableDSN); err != nil || durableDSN != "" {
		t.Fatal("credential entered durable result", err)
	}
	var secretEvents int
	if err := db.QueryRow("SELECT count(*) FROM prepare_events WHERE job_id=? AND result_json IS NOT NULL AND coalesce(json_extract(result_json,'$.dsn'),'')<>''", a.JobID).Scan(&secretEvents); err != nil || secretEvents != 0 {
		t.Fatal("credential entered durable events", err)
	}
	if err := m.WaitForEvent(t.Context(), a.JobID, len(events)); err != nil {
		t.Fatal("terminal event wait did not settle", err)
	}
	if _, found, accepted, err := m.Cancel(a.JobID); err != nil || !found || accepted {
		t.Fatal("terminal cancellation changed completed job", err)
	}
	// A public dry run preserves the complete event stream and active instance.
	preview, found := m.Delete(a.JobID, deletion.DeleteOptions{DryRun: true})
	if !found || preview.Outcome != deletion.OutcomeWouldDelete {
		t.Fatal("completed job dry run failed", preview)
	}
	after, _, _, err := m.EventsSince(a.JobID, 0)
	if err != nil || !reflect.DeepEqual(events, after) {
		t.Fatal("dry run changed immutable events", err)
	}
	deleted, found := m.Delete(a.JobID, deletion.DeleteOptions{})
	if !found || deleted.Outcome != deletion.OutcomeDeleted {
		t.Fatal("completed job deletion failed", deleted)
	}
	if _, found := m.Get(a.JobID); found {
		t.Fatal("deleted job stayed public")
	}
	var instances int
	if err := db.QueryRow("SELECT count(*) FROM instances WHERE instance_id=?", status.Result.InstanceID).Scan(&instances); err != nil || instances != 1 {
		t.Fatal("job deletion removed published instance", err)
	}
}
