// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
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

// J02: a complete real owner inventory must fail closed when its reader
// observes malformed or foreign authority. The native SQLite history remains
// intact: this wrapper changes only one returned observation, never schema or
// saved rows. It cannot fabricate a successful destructive cleanup proof.
type issue174OwnerObservation struct {
	handoffReplyConnector
	prefix   string
	column   int
	value    driver.Value
	hits     int
	skipRows int
}

func (c *issue174OwnerObservation) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174OwnerObservationConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174OwnerObservationConn struct {
	*handoffReplyConn
	control *issue174OwnerObservation
}

func (c *issue174OwnerObservationConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.handoffReplyConn.QueryContext(ctx, query, args)
	if err != nil || c.control.prefix == "" || !strings.HasPrefix(strings.TrimSpace(query), c.control.prefix) {
		return rows, err
	}
	return &issue174OwnerObservationRows{Rows: rows, control: c.control}, nil
}

type issue174OwnerObservationRows struct {
	driver.Rows
	control *issue174OwnerObservation
	changed bool
	seen    int
}

func (r *issue174OwnerObservationRows) Next(values []driver.Value) error {
	err := r.Rows.Next(values)
	if err == nil {
		r.seen++
	}
	if err == nil && !r.changed && r.seen > r.control.skipRows {
		r.changed = true
		r.control.hits++
		values[r.control.column] = r.control.value
	}
	return err
}

func TestIssue174FailureOwnerObservationMatrix(t *testing.T) {
	seed := newIssue174MatrixSeed(t, "failure", "save")
	positive, control := seed.copy(t)
	before := mainPathJournalRows(t, positive.peer)
	owners, err := positive.q.LoadLiquibaseFailureOwners(t.Context(), positive.intent)
	handoffCheck(t, err)
	if owners.Intent.Digest != positive.intent.Digest || len(owners.Clones) != 1 || len(owners.Sessions) != 1 || len(owners.Attempts) != 2 || len(owners.Invocations) != 1 || len(owners.Operations) != 1 {
		t.Fatal("real retained-clone failure owner control is incomplete", len(owners.Clones), len(owners.Sessions), len(owners.Attempts), len(owners.Invocations), len(owners.Operations))
	}
	positive.unchanged(t, before)
	const clones = "SELECT clone_id,clone_generation,source_kind"
	const sessions = "SELECT session_id,job_id,clone_id,session_no"
	const attempts = "SELECT a.job_id,a.task_id,a.attempt_no,a.clone_id"
	const invocations = "SELECT job_id,task_id,attempt_no,session_id,invocation_ref"
	const operations = "SELECT operation_ref,target_path,source_ref,identity_json"
	cases := []struct {
		name, prefix string
		column       int
		value        driver.Value
	}{
		{"clone-scan", clones, 0, struct{}{}}, {"clone-id", clones, 0, ""}, {"clone-generation", clones, 1, int64(0)}, {"clone-source", clones, 2, "foreign"}, {"clone-runtime", clones, 8, "foreign"},
		{"session-scan", sessions, 0, struct{}{}}, {"session-fingerprint", sessions, 5, "foreign"}, {"session-generation", sessions, 4, int64(0)}, {"session-clone", sessions, 2, "foreign"}, {"session-runner", sessions, 13, "foreign"},
		{"attempt-scan", attempts, 0, struct{}{}}, {"attempt-legacy", attempts, 13, int64(1)}, {"attempt-unbound", attempts, 15, nil}, {"attempt-binding", attempts, 15, "foreign"}, {"attempt-clone", attempts, 3, "foreign"}, {"attempt-kind", attempts, 14, "foreign"},
		{"invocation-scan", invocations, 0, struct{}{}}, {"invocation-attempt", invocations, 1, "foreign"}, {"invocation-session", invocations, 3, "foreign"}, {"invocation-helper", invocations, 8, "foreign"}, {"invocation-exit", invocations, 12, int64(256)}, {"invocation-digest", invocations, 13, nil}, {"invocation-size", invocations, 14, int64(-1)},
		{"operation-scan", operations, 0, struct{}{}}, {"operation-identity", operations, 3, "{}"}, {"operation-path", operations, 1, "relative"}, {"operation-physical", operations, 4, ""},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			f, _ := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			c := &issue174OwnerObservation{handoffReplyConnector: handoffReplyConnector{path: file, native: control.native}, column: item.column, value: item.value}
			db := sql.OpenDB(c)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { _ = db.Close() })
			q, err := queue.New(db)
			handoffCheck(t, err)
			c.prefix = item.prefix
			observed, err := q.LoadLiquibaseFailureOwners(t.Context(), f.intent)
			if err == nil || c.hits != 1 || !reflect.DeepEqual(observed, queue.LiquibaseFailureOwners{}) {
				t.Fatal("malformed owner observation escaped as authority", err, c.hits)
			}
			f.unchanged(t, before)
		})
	}
}
