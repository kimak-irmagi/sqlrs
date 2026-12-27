package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// BQ1/BQ2/BQ6. Simulate an unusable affected-row count only after a real
// SQLite write. For a lost COMMIT response vary only the subsequent read.
type bqObservation struct {
	sqliteBoundaryConnector
	write string
	read  *issue174FieldsObservation
	hits  int
}
type bqConn struct {
	*sqliteBoundaryConn
	obs *bqObservation
}

func (o *bqObservation) Connect(ctx context.Context) (driver.Conn, error) {
	c, err := o.sqliteBoundaryConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &bqConn{c.(*sqliteBoundaryConn), o}, nil
}
func (c *bqConn) ExecContext(ctx context.Context, s string, args []driver.NamedValue) (driver.Result, error) {
	result, err := c.sqliteBoundaryConn.ExecContext(ctx, s, args)
	if err == nil && c.obs.write != "" && strings.HasPrefix(strings.TrimSpace(s), c.obs.write) {
		c.obs.hits++
		return driver.RowsAffected(0), nil
	}
	return result, err
}
func (c *bqConn) QueryContext(ctx context.Context, s string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.sqliteBoundaryConn.QueryContext(ctx, s, args)
	if err == nil && c.fault.fired && c.obs.read != nil && strings.HasPrefix(strings.TrimSpace(s), c.obs.read.prefix) {
		return &issue174FieldsRows{Rows: rows, control: c.obs.read}, nil
	}
	return rows, err
}

func bqCheckReply(t *testing.T, src *sql.DB, op func(*queue.SQLiteStore) error, write, read string, fields map[int]driver.Value) {
	t.Helper()
	fault := &sqliteBoundaryFault{}
	_, peer, path := copySQLiteFixtureWithFault(t, src, &sqliteBoundaryFault{})
	o := &bqObservation{sqliteBoundaryConnector: sqliteBoundaryConnector{path: path, fault: fault}}
	db := sql.OpenDB(o)
	defer db.Close()
	db.SetMaxOpenConns(1)
	q, err := queue.New(db)
	handoffCheck(t, err)
	before := mainPathJournalRows(t, peer)
	if read != "" {
		o.read = &issue174FieldsObservation{prefix: read, fields: fields}
		fault.kind, fault.afterSQL, fault.enabled = "commit-after", write, true
	} else {
		o.write = write
	}
	err = op(q)
	fault.enabled = false
	if err == nil {
		t.Fatal("contradictory observation accepted", write, read)
	}
	if read == "" {
		if o.hits != 1 || !reflect.DeepEqual(before, mainPathJournalRows(t, peer)) {
			t.Fatal("wrong write boundary or partial change", write, o.hits)
		}
		o.write = ""
	} else {
		if !fault.fired || o.read.hits == 0 || o.read.badShape {
			t.Fatal("lost response not reached", write, read, o.read.hits)
		}
		o.read = nil
	}
	clean, err := queue.New(peer)
	handoffCheck(t, err)
	committed := mainPathJournalRows(t, peer)
	handoffCheck(t, op(clean))
	if read != "" && !reflect.DeepEqual(committed, mainPathJournalRows(t, peer)) {
		t.Fatal("reconciliation replaced committed facts")
	}
	if reflect.DeepEqual(before, mainPathJournalRows(t, peer)) {
		t.Fatal("control did not commit")
	}
}

// BQ6. A later decision cannot replace the original transaction even if
// readback of its timestamp failed. Preserve the actual zero exit throughout.
func TestIssue171BQ6Outcome(t *testing.T) {
	f, _ := issue171CacheOwnerFixture(t)
	ctx, job := t.Context(), f.session.JobID
	op := func(q *queue.SQLiteStore) error {
		_, err := q.SelectLiquibaseJobFailure(ctx, job, handoffFailure(), issue174Later)
		return err
	}
	bqCheckReply(t, f.db, op, "INSERT INTO prepare_liquibase_job_finalizations", "SELECT f.job_id,f.format_revision", map[int]driver.Value{9: mainPathJournalUTC})
	for _, cut := range []durableSQLBoundary{
		{name: "begin", kind: "begin"}, {name: "after-write", kind: "exec-after", sql: "INSERT INTO prepare_liquibase_job_finalizations"},
		{name: "commit", kind: "commit-before"}, {name: "lost", kind: "commit-after", reconcilesCommitReply: true},
		{name: "lost-read", kind: "commit-after", next: &durableSQLBoundary{kind: "query", sql: "SELECT f.job_id,f.format_revision"}},
	} {
		t.Run(cut.name, func(t *testing.T) {
			checkDurableSQLBoundary(t, f.db, cut, op, op, func(q *queue.SQLiteStore, db *sql.DB) {
				got, ok, err := q.LoadFinalization(ctx, job)
				if err != nil || !ok || got.CreatedAt != issue174Later || !reflect.DeepEqual(got.Outcome, handoffFailure()) {
					t.Fatal("outcome changed", err)
				}
				if _, err := q.RequestJobCancellation(ctx, job, issue174Later); err == nil {
					t.Fatal("late cancellation accepted")
				}
				h, ok, err := q.LoadLiquibaseCacheSelectionHistory(ctx, job, "one", 1)
				if err != nil || !ok || h.OriginalInvocation.Completion == nil || h.OriginalInvocation.Completion.ExitCode != 0 || h.Selection.ReleasedAt != nil || h.Selection.TransferredAt != nil {
					t.Fatal("original child lost", err)
				}
			})
		})
	}
}

func TestIssue171BQ1And2WriteEvidence(t *testing.T) {
	ctx := t.Context()
	f, dir := issue171CacheOwnerFixture(t)
	next := issue171SuffixLaunch(t, f)
	f.retireOperation(t)
	probe := &issue174Absence{f: f.issue174DisposalFixture}
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, f.session, probe, mainPathJournalUTC))
	handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(ctx, f.session, probe, mainPathJournalUTC))
	op := func(q *queue.SQLiteStore) error {
		return q.CommitLiquibaseSessionCacheSupersession(ctx, f.session, f.invocation, next.Session.StartID, &next, dir, "copy", probe, issue174Later)
	}
	for _, write := range []string{"UPDATE prepare_step_attempts SET phase='closed'", "UPDATE prepare_liquibase_cache_restores SET restore_phase='stopped'", "UPDATE prepare_tasks SET status='succeeded'", "UPDATE prepare_liquibase_cache_selections SET transferred_at"} {
		t.Run(write, func(t *testing.T) { bqCheckReply(t, f.db, op, write, "", nil) })
	}
	bqCheckReply(t, f.db, op, "UPDATE prepare_liquibase_cache_selections SET transferred_at", "SELECT selection.job_id", map[int]driver.Value{8: issue174Later})
	handoffCheck(t, op(f.q))
	intent, err := f.q.SelectLiquibaseJobFailure(ctx, f.session.JobID, handoffFailure(), issue174Later)
	handoffCheck(t, err)
	s, ok, err := f.q.ReadLiquibaseSession(ctx, next.Session.SessionID)
	if err != nil || !ok {
		t.Fatal("planned successor missing", err)
	}
	retire := func(q *queue.SQLiteStore) error {
		return q.RetireUnmaterializedLiquibaseFailureSession(ctx, intent, s, func(_ context.Context, actual queue.LiquibaseSessionRecord, c queue.ClonePlan) error {
			if !reflect.DeepEqual(actual, s) || c != next.Clone {
				t.Fatal("wrong owner")
			}
			return nil
		}, issue174Later)
	}
	for _, write := range []string{"UPDATE prepare_liquibase_session_disposals SET db_absent_at", "UPDATE prepare_liquibase_session_disposals SET runner_absent_at", "UPDATE prepare_clones SET phase='released'", "UPDATE prepare_liquibase_sessions SET runner_phase='retired'"} {
		t.Run(write, func(t *testing.T) { bqCheckReply(t, f.db, retire, write, "", nil) })
	}
	bqCheckReply(t, f.db, retire, "UPDATE prepare_liquibase_sessions SET runner_phase='retired'", "SELECT json_array(reason,authority_ref", map[int]driver.Value{0: "[]"})
}
