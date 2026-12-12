// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T01/J02: archived outcome and active deletion fence must use the same exact,
// checksummed owner. Refuse corrupt observations without rewriting any history.
// See issue174-coverage-program-2026-11-18.md and the projection cleanup design.
func issue174FinalizationObserver(t *testing.T, f *issue174FailureFixture, native driver.Driver, prefix string, column int, value driver.Value) (*queue.SQLiteStore, *issue174OwnerObservation) {
	t.Helper()
	var file string
	handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
	c := &issue174OwnerObservation{handoffReplyConnector: handoffReplyConnector{path: file, native: native}, column: column, value: value}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	c.prefix = prefix
	return q, c
}

func TestIssue174FinalizationObservation(t *testing.T) {
	const prefix = "SELECT f.job_id,f.format_revision,f.outcome_kind,f.event_profile,"
	for _, kind := range []string{"plan", "prepare-success"} {
		t.Run(kind, func(t *testing.T) {
			var seed *issue174MatrixSeed
			if kind == "plan" {
				seed = newIssue174MatrixSeed(t, "plan", "confirm")
			} else {
				seed = newIssue174MatrixPublished(t, "confirm")
			}
			f, control := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			got, found, err := f.q.LoadFinalization(t.Context(), f.intent.JobID)
			handoffCheck(t, err)
			if !found || !reflect.DeepEqual(got, f.intent) {
				t.Fatal("saved outcome changed on read")
			}
			pin := "foreign-instance"
			if got.Outcome.Prepare != nil {
				pin = got.Outcome.Prepare.InstanceID
			}
			pinned, err := f.q.HasPublicationPin(t.Context(), pin)
			handoffCheck(t, err)
			if pinned != (kind == "prepare-success") {
				t.Fatal("wrong active publication fence")
			}
			f.unchanged(t, before)
			cases := []struct {
				name   string
				column int
				value  driver.Value
			}{
				{"scan", 1, "private-canary-invalid-revision"}, {"job", 0, "foreign"}, {"revision", 1, int64(0)},
				{"kind", 2, "foreign"}, {"profile", 3, "foreign"}, {"json", 7, "private-canary-invalid-json"},
				{"checksum", 8, "sha256:" + strings.Repeat("f", 64)}, {"created", 9, "invalid"}, {"removed", 10, "invalid"},
				{"job-kind", 11, "psql"}, {"binding", 12, nil},
			}
			if kind == "prepare-success" {
				cases = append(cases, struct {
					name   string
					column int
					value  driver.Value
				}{"instance", 4, "foreign"}, struct {
					name   string
					column int
					value  driver.Value
				}{"state", 5, "foreign"}, struct {
					name   string
					column int
					value  driver.Value
				}{"pin", 6, "foreign"})
			} else {
				cases = append(cases, struct {
					name   string
					column int
					value  driver.Value
				}{"unexpected-instance", 4, "foreign"})
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					q, c := issue174FinalizationObserver(t, f, control.native, prefix, tc.column, tc.value)
					got, found, err := q.LoadFinalization(t.Context(), f.intent.JobID)
					if !errors.Is(err, queue.ErrLiquibaseFinalization) || found || c.hits != 1 || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) || strings.Contains(err.Error(), "private-canary") {
						t.Fatal("corrupt archive escaped as authority", err, c.hits)
					}
					if kind == "prepare-success" {
						c.hits = 0
						pinned, err := q.HasPublicationPin(t.Context(), pin)
						if !errors.Is(err, queue.ErrLiquibaseFinalization) || pinned || c.hits != 1 {
							t.Fatal("corrupt outcome opened deletion fence", err, c.hits)
						}
					}
					f.unchanged(t, before)
				})
			}
			// No archive is an observation, not permission to resume the missing job.
			missing, found, err := f.q.LoadFinalization(t.Context(), "absent-job")
			handoffCheck(t, err)
			if found || !reflect.DeepEqual(missing, queue.FinalizationSnapshot{}) {
				t.Fatal("missing archive returned partial outcome")
			}
			f.unchanged(t, before)
		})
	}
}

func TestIssue174PublicationPinObservation(t *testing.T) {
	seed := newIssue174MatrixPublished(t, "confirm")
	f, control := seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	instance := f.intent.Outcome.Prepare.InstanceID
	cases := []struct {
		name, prefix string
		column       int
		value        driver.Value
	}{
		{"format-scan", "SELECT count(*),coalesce(max(format_version),0)", 0, "private-canary"},
		{"format-missing", "SELECT count(*),coalesce(max(format_version),0)", 0, int64(0)},
		{"format-old", "SELECT count(*),coalesce(max(format_version),0)", 1, int64(1)},
		{"pin-scan", "SELECT count(*),coalesce(min(job_id),'')", 0, "private-canary"},
		{"pin-ambiguous", "SELECT count(*),coalesce(min(job_id),'')", 0, int64(2)},
		{"pin-owner-missing", "SELECT count(*),coalesce(min(job_id),'')", 1, "absent-job"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q, c := issue174FinalizationObserver(t, f, control.native, tc.prefix, tc.column, tc.value)
			pinned, err := q.HasPublicationPin(t.Context(), instance)
			if !errors.Is(err, queue.ErrLiquibaseFinalization) || pinned || c.hits != 1 || strings.Contains(err.Error(), "private-canary") {
				t.Fatal("unreadable pin granted retirement permission", err, c.hits)
			}
			f.unchanged(t, before)
		})
	}
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "query", true: "stream"}[stream], func(t *testing.T) {
			for index := 1; index <= 3; index++ {
				f, c := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				c.record, c.failAt, c.stream = true, index, stream
				pinned, err := f.q.HasPublicationPin(t.Context(), f.intent.Outcome.Prepare.InstanceID)
				c.record = false
				if !errors.Is(err, queue.ErrLiquibaseFinalization) || pinned || c.hits != 1 {
					t.Fatal("pin read refusal granted retirement permission", err, c.hits)
				}
				f.unchanged(t, before)
			}
		})
	}
}
