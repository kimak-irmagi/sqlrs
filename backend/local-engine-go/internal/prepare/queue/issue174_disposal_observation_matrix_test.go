package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// RF01–RF03/J02: malformed or contradictory returned metadata cannot grant
// disposal authority. Forward actual guarded SQLite history, changing only the
// named returned fields. Discharged observations of a still-owned predecessor
// are refusals, not fabricated valid transferred/released histories or proof of
// native absence. See issue174-consumer-fixture-proposal-2026-11-24.md.
type issue174FieldsObservation struct {
	handoffReplyConnector
	prefix   string
	fields   map[int]driver.Value
	hits     int
	badShape bool
}

func (c *issue174FieldsObservation) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174FieldsConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174FieldsConn struct {
	*handoffReplyConn
	control *issue174FieldsObservation
}

func (c *issue174FieldsConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.handoffReplyConn.QueryContext(ctx, query, args)
	if err != nil || c.control.prefix == "" || !strings.HasPrefix(strings.TrimSpace(query), c.control.prefix) {
		return rows, err
	}
	return &issue174FieldsRows{Rows: rows, control: c.control}, nil
}

type issue174FieldsRows struct {
	driver.Rows
	control *issue174FieldsObservation
	changed bool
}

func (r *issue174FieldsRows) Next(values []driver.Value) error {
	err := r.Rows.Next(values)
	if err == nil && !r.changed {
		r.changed = true
		r.control.hits++
		for column, value := range r.control.fields {
			if column < 0 || column >= len(values) {
				r.control.badShape = true
				return errIssue174MatrixRead
			}
			values[column] = value
		}
	}
	return err
}
func issue174ObserveFields(t *testing.T, f *issue174FailureFixture, native driver.Driver, prefix string, fields map[int]driver.Value) (*queue.SQLiteStore, *issue174FieldsObservation) {
	t.Helper()
	var path string
	handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
	c := &issue174FieldsObservation{handoffReplyConnector: handoffReplyConnector{path: path, native: native}, fields: fields}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	c.prefix = prefix
	return q, c
}

func TestIssue174ConsumerContradictoryObservation(t *testing.T) {
	const selection = "SELECT selection.job_id,selection.task_id,selection.attempt_no,"
	const disposal = "SELECT d.reason,d.authority_ref,d.requested_at,d.runner_id"
	cases := []struct {
		name, reason, prefix string
		fields               map[int]driver.Value
	}{
		{"cache-transferred-active-owner", "cache_selected", selection, map[int]driver.Value{9: issue174Later}},
		{"cache-successor-active-owner", "cache_selected", selection, map[int]driver.Value{9: issue174Later, 10: "main-path-session"}},
		{"cache-released-active-owner", "cache_selected", selection, map[int]driver.Value{11: issue174Later, 12: pgDigest("b")}},
		{"cache-invalid-transfer-time", "cache_selected", selection, map[int]driver.Value{9: "invalid"}},
		{"cache-successor-without-transfer", "cache_selected", selection, map[int]driver.Value{10: "main-path-session"}},
		{"cache-release-without-digest", "cache_selected", selection, map[int]driver.Value{11: issue174Later}},
		{"cache-digest-without-release", "cache_selected", selection, map[int]driver.Value{12: pgDigest("b")}},
		{"cache-conflicting-discharge", "cache_selected", selection, map[int]driver.Value{9: issue174Later, 11: issue174Later, 12: pgDigest("b")}},
		{"nonstart-unsupported-basis", "proven_nonstart", disposal, map[int]driver.Value{7: "session"}},
		{"nonstart-anchor-scope", "proven_nonstart", "SELECT task_id,attempt_no,scope_digest,facts_digest,observed_at", map[int]driver.Value{2: pgDigest("b")}},
		{"nonstart-anchor-child", "proven_nonstart", "SELECT task_id,attempt_no,scope_digest,facts_digest,observed_at", map[int]driver.Value{0: "foreign-child"}},
		{"unknown-anchor-child", "unknown_discard", "SELECT task_id,attempt_no FROM prepare_attempt_evidence", map[int]driver.Value{0: "foreign-child"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seed := issue174ConsumerSeed(t, tc.reason)
			positive, base := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			base.record = true
			handoffCheck(t, positive.q.SaveLiquibaseSessionFailureDisposal(t.Context(), positive.intent, positive.session, issue174Later))
			base.record = false
			(&issue174ConsumerFixture{issue174FailureFixture: positive}).assertSaved(t, before)
			limit := issue174ObservationReadLimit(base, tc.prefix)
			f, _ := seed.copy(t)
			before = issue174ConsumerInventory(t, f.peer)
			observed, c := issue174ObserveFields(t, f, base.native, tc.prefix, tc.fields)
			err := observed.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
			if err == nil || c.hits < 1 || c.hits > limit || c.badShape {
				t.Fatal("contradictory consumer observation gained disposal authority or missed its typed row", err, c.hits, c.badShape)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}

func TestIssue174FailureOwnerAssociationObservation(t *testing.T) {
	const clones = "SELECT clone_id,clone_generation,source_kind"
	const sessions = "SELECT session_id,job_id,clone_id,session_no"
	const attempts = "SELECT a.job_id,a.task_id,a.attempt_no,a.clone_id"
	const invocations = "SELECT job_id,task_id,attempt_no,session_id,invocation_ref"
	cases := []struct {
		name, phase, prefix string
		fields              map[int]driver.Value
	}{
		{"clone-association", "save", clones, map[int]driver.Value{0: "foreign-clone"}},
		{"clone-retired-before-child", "save", clones, map[int]driver.Value{7: "released"}},
		{"session-ordinal", "save", sessions, map[int]driver.Value{3: int64(2)}},
		{"session-start-source", "save", sessions, map[int]driver.Value{6: "state"}},
		{"session-created-time", "save", sessions, map[int]driver.Value{19: issue174Later}},
		{"child-executor-kind", "save", attempts, map[int]driver.Value{14: "container"}},
		{"child-generation", "save", attempts, map[int]driver.Value{5: int64(2)}},
		{"partial-child-completion", "save", invocations, map[int]driver.Value{11: nil}},
		{"operation-unretired", "logical", "SELECT operation_ref,target_path,source_ref,identity_json", map[int]driver.Value{6: "running"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seed := newIssue174MatrixSeed(t, "failure", tc.phase)
			positive, base := seed.copy(t)
			before := mainPathJournalRows(t, positive.peer)
			base.record = true
			handoffCheck(t, seed.call(t, positive, base))
			base.record = false
			seed.assertControl(t, positive, before)
			limit := issue174ObservationReadLimit(base, tc.prefix)
			probes := base.probes()
			f, calls := seed.copy(t)
			full := issue174ConsumerInventory(t, f.peer)
			observed, c := issue174ObserveFields(t, f, base.native, tc.prefix, tc.fields)
			f.q = observed
			err := seed.call(t, f, calls)
			if err == nil || c.hits < 1 || c.hits > limit || c.badShape || calls.probes() > probes {
				t.Fatal("foreign or partially retired owner gained authority", err, c.hits, c.badShape)
			}
			issue174ConsumerUnchanged(t, f.peer, full)
		})
	}
}

// Semantic contradiction can be classified after a complete consistent owner
// read. Bound observations by the normal control and forbid repeated verifiers.
func issue174ObservationReadLimit(control *issue174MatrixConnector, prefix string) int {
	count := 0
	for _, read := range control.reads {
		if strings.HasPrefix(strings.TrimSpace(read.query), prefix) {
			count++
		}
	}
	return count
}
