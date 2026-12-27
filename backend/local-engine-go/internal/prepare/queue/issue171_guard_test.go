package queue_test

import (
	"reflect"
	"strings"
	"testing"
)

// BG3 exercises the live SQLite guards directly, independently of queue
// admission. Roll back each refusal before comparing all retained rows.
func TestIssue171BG3RetirementGuard(t *testing.T) {
	for _, cut := range []string{"no-request", "missing-runner-proof", "started", "wrong-session", "control"} {
		t.Run(cut, func(t *testing.T) {
			ctx := t.Context()
			f, dir := issue171CacheOwnerFixture(t)
			next := issue171SuffixLaunch(t, f)
			f.retireOperation(t)
			probe := &issue174Absence{f: f.issue174DisposalFixture}
			handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, f.session, probe, mainPathJournalUTC))
			handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(ctx, f.session, probe, mainPathJournalUTC))
			handoffCheck(t, f.q.CommitLiquibaseSessionCacheSupersession(ctx, f.session, f.invocation, next.Session.StartID, &next, dir, "copy", probe, issue174Later))

			// A persisted cancellation already freezes launch. Record the start first.
			if cut == "started" {
				res, err := f.db.ExecContext(ctx, "UPDATE prepare_liquibase_sessions SET runner_phase='create_requested' WHERE session_id=?", next.Session.SessionID)
				handoffCheck(t, err)
				if n, err := res.RowsAffected(); err != nil || n != 1 {
					t.Fatal("fixture", n, err)
				}
			}
			if cut != "no-request" {
				_, err := f.q.RequestJobCancellation(ctx, f.session.JobID, issue174Later)
				handoffCheck(t, err)
			}
			before := mainPathJournalRows(t, f.peer)
			tx, err := f.db.BeginTx(ctx, nil)
			handoffCheck(t, err)
			defer tx.Rollback()
			id := next.Session.SessionID
			at := issue174Later
			exec := func(query string, args ...any) {
				t.Helper()
				r, err := tx.ExecContext(ctx, query, args...)
				handoffCheck(t, err)
				n, err := r.RowsAffected()
				if err != nil || n != 1 {
					t.Fatal("fixture", n, err)
				}
			}
			digest := "sha256:" + strings.Repeat("a", 64)
			exec(`INSERT INTO prepare_liquibase_session_disposals(session_id,reason,authority_ref,requested_at,nonstart_basis,nonstart_scope_digest,nonstart_observation_digest,nonstart_observed_at) VALUES(?,'proven_nonstart',?,?,'session_uninvoked',?,?,?)`, id, id, at, digest, digest, at)
			exec("UPDATE prepare_liquibase_session_disposals SET db_absent_at=? WHERE session_id=?", at, id)
			if cut != "missing-runner-proof" {
				exec("UPDATE prepare_liquibase_session_disposals SET runner_absent_at=? WHERE session_id=?", at, id)
			}
			exec("UPDATE prepare_clones SET phase='released' WHERE clone_id=?", next.Clone.ID)
			if cut == "wrong-session" {
				id = f.session.SessionID
			}
			_, err = tx.ExecContext(ctx, "UPDATE prepare_liquibase_sessions SET runner_phase='retired',db_phase='stopped',retired_at=?,cursor_image_id=NULL,cursor_state_id=NULL WHERE session_id=?", at, id)
			if (err == nil) != (cut == "control") {
				t.Fatal("retirement", err)
			}
			handoffCheck(t, tx.Rollback())
			if !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
				t.Fatal("changed durable rows")
			}
		})
	}
}
