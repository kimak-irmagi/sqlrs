package queue_test

import (
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// BQ1/BQ4. These are inconsistent observations of real catalog data, not
// reachable writes through the protected schema (issue171-b-coverage §BQ4).
func TestIssue171BQ4OwnershipObservations(t *testing.T) {
	ctx := t.Context()
	f, dir := issue171CacheOwnerFixture(t)
	next := issue171SuffixLaunch(t, f)
	probe := &issue174Absence{f: f.issue174DisposalFixture}
	f.retireOperation(t)
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, f.session, probe, mainPathJournalUTC))
	handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(ctx, f.session, probe, mainPathJournalUTC))
	transfer := func(q *queue.SQLiteStore) error {
		return q.CommitLiquibaseSessionCacheSupersession(ctx, f.session, f.invocation, next.Session.StartID, &next, dir, "copy", probe, issue174Later)
	}
	check := func(name, prefix string, fields map[int]driver.Value, op func(*queue.SQLiteStore) error) {
		t.Run(name, func(t *testing.T) {
			before := mainPathJournalRows(t, f.peer)
			q, c := issue174ObserveFields(t, f, &sqlitedriver.Driver{}, prefix, fields)
			if err := op(q); err == nil || c.hits == 0 || c.badShape {
				t.Fatal("unproved observation", err, c.hits, c.badShape)
			}
			if !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
				t.Fatal("changed owner")
			}
		})
	}
	check("pending-output", "SELECT retirement_ref", map[int]driver.Value{6: nil, 7: nil}, transfer)
	check("changed-database", "SELECT d.reason", map[int]driver.Value{4: strings.Repeat("a", 64)}, transfer)
	check("wrong-clone", "SELECT clone_id,clone_generation", map[int]driver.Value{0: "foreign"}, transfer)
	check("child-ineligible", "SELECT EXISTS(SELECT 1 FROM prepare_liquibase_invocations child", map[int]driver.Value{0: int64(0)}, transfer)
	handoffCheck(t, transfer(f.q))
	read := func(q *queue.SQLiteStore) error {
		h, found, err := q.LoadLiquibaseCacheSelectionHistory(ctx, f.session.JobID, "one", 1)
		if err != nil && (found || !reflect.DeepEqual(h, queue.LiquibaseCacheSelectionHistory{})) {
			t.Fatal("partial history")
		}
		return err
	}
	check("read-after-commit", "SELECT execution_fingerprint FROM liquibase_job_bindings", map[int]driver.Value{0: "invalid"}, transfer)
	check("missing-successor", "SELECT selection.job_id", map[int]driver.Value{10: "foreign"}, read)
	check("missing-db-proof", "SELECT d.reason", map[int]driver.Value{5: nil}, read)
	check("invalid-output-time", "SELECT retirement_ref", map[int]driver.Value{5: "bad"}, read)
	check("lost-output-proof", "SELECT retirement_ref", map[int]driver.Value{6: nil, 7: nil}, read)
	check("wrong-termination", "SELECT d.reason", map[int]driver.Value{0: "selected_failure"}, read)
	check("wrong-cancellation", "SELECT d.reason", map[int]driver.Value{0: "accepted_cancel"}, read)
	bqRefusals(t, f.db, read, bqContains("SELECT EXISTS(SELECT 1 FROM prepare_tasks t JOIN prepare_step_bindings"), "query")
	if _, ok, err := f.q.LoadLiquibaseCacheSelectionHistory(ctx, f.session.JobID, "one", 0); err == nil || ok {
		t.Fatal("no attempt")
	}
	handoffCheck(t, read(f.q))
}

// BQ3. A missing job is different from a failed read transaction.
func TestIssue171BQ3UnavailablePlan(t *testing.T) {
	p := newPlanningDBFixture(t, 0)
	ctx := t.Context()
	if _, ok, err := p.q.LoadLiquibaseFirstLaunch(ctx, ""); err == nil || ok {
		t.Fatal("empty identity accepted")
	}
	if _, ok, err := p.q.LoadLiquibaseFirstLaunch(ctx, "unrelated"); err != nil || ok {
		t.Fatal("absent history", err)
	}
	fault := &sqliteBoundaryFault{kind: "begin"}
	reader, _, _ := copySQLiteFixtureWithFault(t, p.db, fault)
	fault.enabled = true
	if _, ok, err := reader.LoadLiquibaseFirstLaunch(ctx, p.attempt.JobID); err == nil || ok || !fault.fired {
		t.Fatal("unavailable transaction")
	}
}
