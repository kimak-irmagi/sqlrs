// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"database/sql"
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// J02 complete owner reads: reuse the existing guarded pending-restore fixture
// from QP01. Its restore request is constructed consumer metadata under the
// current schema; this test adds no restore producer, physical absence or replay.
func TestIssue174PendingRestoreOwnerRead(t *testing.T) {
	f := issue174PublishedPendingRestore(t)
	intent, err := f.q.SelectLiquibaseJobFailure(t.Context(), f.session.JobID, handoffFailure(), issue174Later)
	handoffCheck(t, err)
	before := issue174ConsumerInventory(t, f.peer)
	want := []queue.LiquibaseCacheRestore{{JobID: f.session.JobID, TaskID: "one", SessionID: f.session.SessionID, StateID: strings.Repeat("2", 64), Phase: "requested"}}
	owners, err := f.q.LoadLiquibaseFailureOwners(t.Context(), intent)
	handoffCheck(t, err)
	if !reflect.DeepEqual(owners.Restores, want) || owners.Intent.Digest != intent.Digest {
		t.Fatal("complete owner read lost its pending immutable cache source")
	}
	issue174ConsumerUnchanged(t, f.peer, before)
	var file string
	handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
	for _, fault := range []struct {
		name   string
		column int
		value  driver.Value
	}{{"unreadable-column", 3, nil}, {"foreign-session", 2, "foreign-session"}, {"missing-state", 3, ""}} {
		t.Run(fault.name, func(t *testing.T) {
			c := &issue174OwnerObservation{handoffReplyConnector: handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}, column: fault.column, value: fault.value}
			db := sql.OpenDB(c)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { _ = db.Close() })
			q, err := queue.New(db)
			handoffCheck(t, err)
			c.prefix = "SELECT job_id,task_id,session_id,state_id,restore_phase"
			got, err := q.LoadLiquibaseFailureOwners(t.Context(), intent)
			if err == nil || c.hits != 1 || !reflect.ValueOf(got).IsZero() || db.Stats().InUse != 0 {
				t.Fatal("malformed restore observation returned partial owner authority", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			c.prefix = ""
			got, err = q.LoadLiquibaseFailureOwners(t.Context(), intent)
			handoffCheck(t, err)
			if !reflect.DeepEqual(got, owners) || db.Stats().InUse != 0 {
				t.Fatal("same-pool retry did not restore the exact complete owner observation")
			}
		})
	}
}
