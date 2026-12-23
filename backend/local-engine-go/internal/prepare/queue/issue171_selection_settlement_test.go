package queue_test

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// B02 distinguishes rollback, committed reply loss and unreadable settlement on
// real SQLite. The approved #174 connection owner performs no business retry.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func TestIssue171B02SelectionSettlement(t *testing.T) {
	f := issue171NewSelectionFixture(t)
	_, err := f.q.CompleteLiquibaseSessionInvocation(t.Context(), f.session, f.invocation, queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: "sha256:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", ManifestBytes: 500}, mainPathJournalUTC)
	handoffCheck(t, err)
	handoffCheck(t, f.q.RequestLiquibaseSessionRunnerStop(t.Context(), f.session))
	handoffCheck(t, f.q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), f.session))
	handoffCheck(t, f.q.MarkLiquibaseSessionRunnerStopped(t.Context(), f.session))
	f.session.RunnerPhase = "stopped"
	before := mainPathJournalRows(t, f.db)
	for _, point := range []durableSQLBoundary{
		{name: "control"},
		{name: "begin-refusal", kind: "begin"},
		{name: "authority-read-refusal", kind: "query", sql: "SELECT EXISTS(SELECT 1 FROM prepare_liquibase_sessions"},
		{name: "stream-refusal", kind: "rows", sql: "SELECT selection.job_id"},
		{name: "before-write", kind: "exec", sql: "INSERT INTO prepare_liquibase_cache_selections"},
		{name: "after-write-before-commit", kind: "exec-after", sql: "INSERT INTO prepare_liquibase_cache_selections"},
		{name: "commit-rejected", kind: "commit-before"},
		{name: "commit-reply-lost-readable", kind: "commit-after", reconcilesCommitReply: true},
		{name: "commit-reply-lost-unreadable", kind: "commit-after", next: &durableSQLBoundary{kind: "query", sql: "SELECT selection.job_id"}},
	} {
		t.Run(point.name, func(t *testing.T) {
			submit := func(q *queue.SQLiteStore) error {
				_, err := q.SelectLiquibaseCacheTarget(t.Context(), f.session, f.invocation, f.target, f.dir, "copy", mainPathJournalUTC)
				return err
			}
			operation := func(q *queue.SQLiteStore) error {
				err := submit(q)
				if point.next != nil && !errors.Is(err, queue.ErrLiquibaseCacheSelectionIndeterminate) {
					t.Fatal("unreadable committed selection did not preserve uncertainty", err)
				}
				return err
			}
			verify := func(q *queue.SQLiteStore, db *sql.DB) {
				after := mainPathJournalRows(t, db)
				for table, rows := range before {
					if table != "prepare_liquibase_cache_selections" && after[table] != rows {
						t.Fatal("selection changed another authority", table)
					}
				}
				selection, found, err := q.LoadLiquibaseCacheTarget(t.Context(), "main-path-job", "execute", 1)
				handoffCheck(t, err)
				want := queue.LiquibaseCacheSelection{JobID: "main-path-job", TaskID: "execute", AttemptNo: 1, SessionID: "main-path-session", CloneID: "main-path-clone", WorkerGeneration: 1, ExecutionDigest: "sha256:9999999999999999999999999999999999999999999999999999999999999999", TargetStateID: "2222222222222222222222222222222222222222222222222222222222222222", SelectedAt: mainPathJournalUTC}
				if !found || !reflect.DeepEqual(selection, want) {
					t.Fatal("settlement lost literal original selection")
				}
			}
			checkDurableSQLBoundary(t, f.db, point, operation, submit, verify)
		})
	}
}
