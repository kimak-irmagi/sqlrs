// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"database/sql"
	"database/sql/driver"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// J01/J02: ordered persisted observations may describe a proved exit without
// quiescence; they must never infer absence from missing or foreign facts.
// Exercise the existing reader, without installing recovery dispatch.
func TestIssue174AttemptObservation(t *testing.T) {
	for _, quiet := range []bool{false, true} {
		name := "exit-only"
		if quiet {
			name = "exit-and-quiescence"
		}
		t.Run(name, func(t *testing.T) {
			p := newPlanningDBFixture(t, 7)
			binding, err := queue.ProjectLiquibasePlanningBinding(p.record, `["updateSQL"]`, p.capture.HelperDigest)
			handoffCheck(t, err)
			bound := queue.BoundAttempt{Attempt: p.attempt, Binding: binding, Clone: p.clone, DBRuntimeID: p.op.RuntimeRef}
			var quiescence int64
			if quiet {
				handoffCheck(t, p.access.RetireOperation(t.Context(), p.op))
				quiescence, err = p.q.RecordPlanningCloneQuiescence(t.Context(), p.attempt, 1, p.clone.PlannedRuntimeName, p.op.RuntimeRef, mainPathJournalUTC)
				handoffCheck(t, err)
			}
			before := mainPathJournalRows(t, p.db)
			want := queue.AttemptObservation{ExitEvidenceID: p.exit, ExitCode: 7, QuiescenceEvidenceID: quiescence}
			got, err := p.q.ReadAttemptObservation(t.Context(), bound)
			handoffCheck(t, err)
			if got != want {
				t.Fatal("persisted observation changed", got, want)
			}
			p.unchanged(t, before)
			for _, stream := range []bool{false, true} {
				name := "query-refused"
				if stream {
					name = "stream-refused"
				}
				t.Run(name, func(t *testing.T) {
					var file string
					handoffCheck(t, p.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
					c := &issue174MatrixConnector{handoffReplyConnector: handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}}
					db := sql.OpenDB(c)
					db.SetMaxOpenConns(1)
					t.Cleanup(func() { _ = db.Close() })
					q, err := queue.New(db)
					handoffCheck(t, err)
					c.record, c.failAt, c.stream = true, 1, stream
					got, err := q.ReadAttemptObservation(t.Context(), bound)
					c.record = false
					if err == nil || c.hits != 1 || got != (queue.AttemptObservation{}) {
						t.Fatal("unreadable observation became evidence", err, c.hits)
					}
					p.unchanged(t, before)
				})
			}
			cases := []struct {
				name        string
				row, column int
				value       driver.Value
			}{
				{"scan", 0, 0, struct{}{}}, {"unknown-kind", 0, 1, "foreign"},
				{"wrong-executor", 0, 2, "foreign"}, {"missing-exit", 0, 3, nil},
				{"negative-exit", 0, 3, int64(-1)}, {"oversize-exit", 0, 3, int64(256)},
			}
			if quiet {
				cases = append(cases, []struct {
					name        string
					row, column int
					value       driver.Value
				}{
					{"duplicate-exit", 1, 1, "executor_inspection"},
					{"missing-absence", 1, 4, nil}, {"not-absent", 1, 4, int64(0)},
					{"foreign-runtime-name", 1, 5, "foreign"}, {"foreign-runtime-id", 1, 6, "foreign"},
				}...)
			}
			for _, item := range cases {
				t.Run(item.name, func(t *testing.T) {
					var file string
					handoffCheck(t, p.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
					c := &issue174OwnerObservation{handoffReplyConnector: handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}, prefix: "SELECT evidence_id,kind,", column: item.column, value: item.value, skipRows: item.row}
					db := sql.OpenDB(c)
					db.SetMaxOpenConns(1)
					t.Cleanup(func() { _ = db.Close() })
					q, err := queue.New(db)
					handoffCheck(t, err)
					got, err := q.ReadAttemptObservation(t.Context(), bound)
					if err == nil || c.hits != 1 || !reflect.DeepEqual(got, queue.AttemptObservation{}) {
						t.Fatal("malformed observation became evidence", err, c.hits)
					}
					p.unchanged(t, before)
				})
			}
		})
	}
}
