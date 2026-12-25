package queue_test

import (
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// B09 exercises returned-field and real read failures under intact schema
// guards. It never mutates a persisted owner to fabricate a valid history.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B/RF01.
func TestIssue171B09HistoryAuthorityRefusals(t *testing.T) {
	f := issue171SelectedFailureFixture(t)
	f.physical(t)
	handoffCheck(t, f.q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, &issue174Absence{f: f.issue174DisposalFixture}, issue174Later))
	confirmed, err := f.q.ConfirmProjectionsRemoved(t.Context(), f.intent, &issue174MatrixProjections{f: f}, issue174Later)
	handoffCheck(t, err)
	handoffCheck(t, f.q.CommitFinalization(t.Context(), confirmed, issue174Later, "2026-12-15T00:00:00Z"))
	control, found, err := f.q.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
	handoffCheck(t, err)
	if !found {
		t.Fatal("independent lawful history control missing")
	}
	issue171AssertReleasedHistory(t, control, f.intent)
	before := mainPathJournalRows(t, f.peer)
	prefix := "SELECT selection.job_id"
	for _, cut := range []struct {
		name, prefix string
		field        int
		value        driver.Value
	}{
		{"wrong-job", prefix, 0, "foreign-job"},
		{"wrong-task", prefix, 1, "foreign-task"},
		{"wrong-attempt", prefix, 2, int64(2)},
		{"wrong-session", prefix, 3, "foreign-session"},
		{"wrong-clone", prefix, 4, "foreign-clone"},
		{"wrong-generation", prefix, 5, int64(2)},
		{"wrong-execution", prefix, 6, "sha256:" + strings.Repeat("f", 64)},
		{"wrong-target", prefix, 7, strings.Repeat("f", 64)},
		{"malformed-time-or-digest", prefix, 8, "not-a-time"},
		{"wrong-release-outcome", prefix, 12, "sha256:" + strings.Repeat("f", 64)},
		{"wrong-disposal-reference", "SELECT d.reason", 1, `["foreign","one",1]`},
		{"malformed-clone-creation-time", "SELECT created_at FROM prepare_clones WHERE job_id=", 0, "not-a-time"},
	} {
		t.Run(cut.name, func(t *testing.T) {
			observed, c := issue174ObserveFields(t, f, &sqlitedriver.Driver{}, cut.prefix, map[int]driver.Value{cut.field: cut.value})
			history, found, err := observed.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
			if err == nil || found || !reflect.DeepEqual(history, queue.LiquibaseCacheSelectionHistory{}) || c.hits == 0 {
				t.Fatal("contradictory historical authority accepted", cut.name, found, err, c.hits)
			}
			if !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
				t.Fatal("refused historical read changed state")
			}
		})
	}
	for _, kind := range []string{"query", "stream"} {
		t.Run(kind, func(t *testing.T) {
			observed, c := f.readFault(t)
			c.query, c.fault = "FROM prepare_liquibase_sessions WHERE job_id=", kind
			history, found, err := observed.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
			if err == nil || found || !reflect.DeepEqual(history, queue.LiquibaseCacheSelectionHistory{}) || c.hits == 0 {
				t.Fatal("unreadable history reported absence/success", found, err, c.hits)
			}
		})
	}
	t.Run("missing-selection", func(t *testing.T) {
		history, found, err := f.q.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "missing", 1)
		if err != nil || found || !reflect.DeepEqual(history, queue.LiquibaseCacheSelectionHistory{}) {
			t.Fatal("missing selection did not remain distinct from unreadable history", found, err)
		}
	})
}
