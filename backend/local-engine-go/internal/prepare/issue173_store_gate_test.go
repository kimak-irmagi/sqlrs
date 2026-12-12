// F05: normal worker refuses an unavailable store before any runtime effect.
package prepare

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

// The fixture is a normally admitted job with active SQLite guards. Only the
// existing validation capability fails; no planning/session authority is made.
// See issue173-completion-program-2026-12-07.md F05.
func TestIssue173NormalWorkerStoreValidationRefusal(t *testing.T) {
	m, p, job, db, r := newIssue174Workflow(t)
	q := m.queue.(*queue.SQLiteStore)
	before, found, err := q.GetJob(t.Context(), job)
	if err != nil || !found {
		t.Fatal(err)
	}
	inventory := issue174ManagerInventory(t, db)
	var calls int
	private := errors.New("private owned store unavailable")
	m.validateStore = func(root string) error {
		calls++
		if root != m.stateStoreRoot {
			t.Fatal("wrong validation root")
		}
		return private
	}
	if got := runIssue174Workflow(t, m, p, job); got != preparecost.Failed {
		t.Fatal("unavailable store became worker success", got)
	}
	saved, found, err := q.GetJob(t.Context(), job)
	if err != nil || !found || saved.Status != "recovery_required" || saved.ErrorJSON == nil {
		t.Fatal("validation refusal lost nonterminal owner", saved, err)
	}
	var problem ErrorResponse
	if err := json.Unmarshal([]byte(*saved.ErrorJSON), &problem); err != nil || problem.Code != "recovery_required" || problem.Details != "" || strings.Contains(*saved.ErrorJSON, private.Error()) {
		t.Fatal("public pause lost error shape or leaked cause", problem, err)
	}
	before.Status = saved.Status
	before.ErrorJSON = saved.ErrorJSON
	if !reflect.DeepEqual(before, saved) {
		t.Fatal("pre-running refusal changed unrelated job fields")
	}
	after := issue174ManagerInventory(t, db)
	for table, rows := range inventory {
		if table == "prepare_jobs" || table == "prepare_events" || table == "sqlite_sequence" {
			continue
		}
		if !reflect.DeepEqual(rows, after[table]) {
			t.Fatal("store refusal changed durable authority", table)
		}
	}
	if calls != 1 || r.starts != 0 || r.invocations != 0 || r.verifications != 0 || r.passwords != 0 || len(r.containers) != 0 || len(r.databases) != 0 {
		t.Fatal("store refusal reached runtime or access", calls, r.starts, r.invocations)
	}
	events, err := q.ListEventsSince(t.Context(), job, 0)
	if err != nil || len(events) != 1 || events[0].Type != "error" || events[0].Status == nil || *events[0].Status != "recovery_required" || events[0].ErrorJSON == nil || *events[0].ErrorJSON != *saved.ErrorJSON || events[0].ResultJSON != nil {
		t.Fatal("wrong pre-running public event sequence", events, err)
	}
}
