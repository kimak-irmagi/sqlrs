package queue_test

import (
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// RF01–RF03/J02: supplement schema-rejection tests with malformed reader
// observations. The actual guarded consumer history stays valid and unchanged;
// one observed value is refused before disposal authority can advance. These
// negative observations are NOT valid transferred/released/closed histories,
// native absence, new producers or proof that the open RF histories are done.
func TestIssue174ConsumerMalformedObservations(t *testing.T) {
	const selection = "SELECT selection.job_id,selection.task_id,selection.attempt_no"
	const disposal = "SELECT d.reason,d.authority_ref,d.requested_at,d.runner_id"
	const links = "SELECT\n(SELECT count(*) FROM prepare_liquibase_invocations i WHERE"
	type refusal struct {
		name, prefix string
		column       int
		value        driver.Value
	}
	for _, reason := range []string{"cache_selected", "proven_nonstart", "unknown_discard"} {
		t.Run(reason, func(t *testing.T) {
			seed := issue174ConsumerSeed(t, reason)
			positive, native := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			handoffCheck(t, positive.q.SaveLiquibaseSessionFailureDisposal(t.Context(), positive.intent, positive.session, issue174Later))
			(&issue174ConsumerFixture{issue174FailureFixture: positive}).assertSaved(t, before)
			cases := []refusal{
				{"requested-time", disposal, 2, "invalid-time"},
				{"runner-identity", disposal, 3, "invalid-runner"},
				{"database-identity", disposal, 4, "invalid-database"},
				{"absence-time", disposal, 5, "invalid-time"},
				{"handoff-on-private-reason", disposal, 11, "foreign-job"},
				{"broken-capture-links", links, 0, int64(1)},
			}
			if reason == "cache_selected" {
				cases = append(cases,
					refusal{"selection-job", selection, 0, "foreign-job"}, refusal{"selection-task", selection, 1, "foreign-task"},
					refusal{"selection-attempt", selection, 2, int64(0)}, refusal{"selection-session", selection, 3, "foreign-session"},
					refusal{"selection-clone", selection, 4, "foreign-clone"}, refusal{"selection-generation", selection, 5, int64(0)},
					refusal{"selection-execution", selection, 6, "invalid-digest"}, refusal{"selection-target", selection, 7, ""},
					refusal{"selection-time", selection, 8, "invalid-time"}, refusal{"selection-transfer-time", selection, 9, "invalid-time"},
					refusal{"selection-successor-without-transfer", selection, 10, "foreign-session"},
					refusal{"selection-release-time", selection, 11, "invalid-time"}, refusal{"selection-release-digest-without-release", selection, 12, pgDigest("8")},
					refusal{"selection-association", selection, 13, int64(0)},
					refusal{"nonstart-on-cache-reason", disposal, 7, "attempt"})
			}
			if reason == "proven_nonstart" {
				cases = append(cases,
					refusal{"unsupported-nonstart-basis", disposal, 7, "session_uninvoked"},
					refusal{"invalid-nonstart-basis", disposal, 7, "invalid-basis"},
					refusal{"nonstart-scope", disposal, 8, "invalid-digest"},
					refusal{"nonstart-observation", disposal, 9, "invalid-digest"},
					refusal{"nonstart-time", disposal, 10, "invalid-time"})
			}
			if reason == "unknown_discard" {
				cases = append(cases,
					refusal{"anchor-zero", disposal, 1, "0"}, refusal{"anchor-noncanonical", disposal, 1, "01"},
					refusal{"anchor-invalid", disposal, 1, "invalid-anchor"},
					refusal{"cancel-reason-on-failure", disposal, 0, "accepted_cancel"})
			}
			for _, item := range cases {
				t.Run(item.name, func(t *testing.T) {
					f, _ := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					var file string
					handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
					c := &issue174OwnerObservation{handoffReplyConnector: handoffReplyConnector{path: file, native: native.native}, column: item.column, value: item.value}
					db := sql.OpenDB(c)
					db.SetMaxOpenConns(1)
					t.Cleanup(func() { _ = db.Close() })
					q, err := queue.New(db)
					handoffCheck(t, err)
					c.prefix = item.prefix
					err = q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
					if err == nil || c.hits != 1 || db.Stats().InUse != 0 {
						t.Fatal("malformed observation advanced disposal or leaked its borrower", err, c.hits)
					}
					issue174ConsumerUnchanged(t, f.peer, before)
					c.prefix = ""
					handoffCheck(t, q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later))
					(&issue174ConsumerFixture{issue174FailureFixture: f}).assertSaved(t, before)
				})
			}
		})
	}
}
