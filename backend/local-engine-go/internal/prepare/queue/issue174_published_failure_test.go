// Audited reuse for approved issue173-completion-program-2026-12-07.md F01.
// Historical identifiers preserve original assertions and provenance.
package queue_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// PF01–PF03 qualify the existing storage contract described in
// issue174-published-failure-iteration-2026-11-18.md. The physical publication
// reason survives a later failure; this fixture does not activate a worker path.
func newIssue174PublishedFailure(t *testing.T) *issue174FailureFixture {
	t.Helper()
	w := newWorkingHandoffFixtureSteps(t, 3)
	f := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, w.db, w.q, w.session)}
	var published int
	handoffCheck(t, f.peer.QueryRow(`SELECT count(*) FROM prepare_liquibase_invocations i JOIN prepare_step_attempts a USING(job_id,task_id,attempt_no) WHERE i.session_id=? AND a.resolution='published' AND a.phase='closed' AND i.exit_code=0`, f.session.SessionID).Scan(&published))
	if published != 3 {
		t.Fatal("fixture lost complete publication history", published)
	}
	before := mainPathJournalRows(t, f.peer)
	handoffCheck(t, f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC))
	assertIssue174PublishedSave(t, f.issue174DisposalFixture, before)
	var err error
	f.intent, err = f.q.SelectLiquibaseJobFailure(t.Context(), f.session.JobID, handoffFailure(), issue174Later)
	handoffCheck(t, err)
	f.retireOperation = func(t *testing.T) {
		t.Helper()
		handoffCheck(t, w.access.RetireOperation(t.Context(), w.op))
	}
	return f
}

func TestIssue174FailureAfterPublishedDisposalAuthority(t *testing.T) {
	for _, variant := range []string{"valid", "intent", "session", "generation"} {
		t.Run(variant, func(t *testing.T) {
			f := newIssue174PublishedFailure(t)
			before := mainPathJournalRows(t, f.peer)
			s, intent := f.session, f.intent
			switch variant {
			case "intent":
				intent.Digest = "sha256:" + strings.Repeat("f", 64)
			case "session":
				s.SessionID = "foreign"
			case "generation":
				s.WorkerGeneration++
			}
			err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), intent, s, issue174Later)
			if variant == "valid" {
				handoffCheck(t, err)
				handoffCheck(t, f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), intent, s, issue174Later))
			} else if err == nil {
				t.Fatal("foreign failure granted original publication authority")
			}
			f.unchanged(t, before)
		})
	}
	for name, query := range map[string]string{
		"publication": "WHERE s.session_id=? AND s.cursor_state_id=? AND s.retired_at IS NULL",
		"provenance":  "SELECT json_array(state.state_id,state.state_fingerprint",
	} {
		for _, mode := range []string{"query", "stream"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				f := newIssue174PublishedFailure(t)
				before := mainPathJournalRows(t, f.peer)
				q, c := f.readFault(t)
				c.query = query
				// This exact writer first reaches and accepts the real proof.
				handoffCheck(t, q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later))
				f.unchanged(t, before)
				c.fault = mode
				err := q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
				if !errors.Is(err, queue.ErrLiquibaseFinalization) || c.hits != 1 || strings.Contains(err.Error(), errIssue174FailureRead.Error()) {
					t.Fatal("unreadable publication granted authority or leaked detail", err, c.hits)
				}
				f.unchanged(t, before)
			})
		}
	}
}

// Published children already have complete immutable evidence. Logical failure
// retirement must preserve it byte for byte, adding no discarded-child proof.
func assertIssue174PublishedFailureRetired(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	after := mainPathJournalRows(t, f.peer)
	changes := map[string]map[string]any{
		"prepare_clones":                {"phase": "released"},
		"prepare_liquibase_sessions":    {"runner_phase": "retired", "db_phase": "stopped", "retired_at": issue174Later, "cursor_image_id": nil, "cursor_state_id": nil},
		"prepare_liquibase_invocations": {"retired_at": issue174Later},
	}
	for table, raw := range before {
		fields, changed := changes[table]
		if !changed {
			if after[table] != raw {
				t.Fatal("retirement changed immutable publication/failure/history", table)
			}
			continue
		}
		oldRows := f.namedRows(t, table, raw)
		for _, row := range oldRows {
			if row["job_id"] == f.session.JobID {
				for field, value := range fields {
					row[field] = value
				}
			}
		}
		if !reflect.DeepEqual(oldRows, f.namedRows(t, table, after[table])) {
			t.Fatal("incomplete retirement or foreign owner changed", table)
		}
	}
	// Check all retained evidence checksums independently, including the links
	// already established by the genuine three-publication fixture.
	for _, row := range f.namedRows(t, "prepare_attempt_evidence", after["prepare_attempt_evidence"]) {
		facts := row["facts_json"].(string)
		digest := sha256.Sum256([]byte(facts))
		if row["facts_digest"] != "sha256:"+hex.EncodeToString(digest[:]) {
			t.Fatal("retained evidence checksum mismatch", row)
		}
	}
	rows, err := f.peer.Query("PRAGMA foreign_key_check")
	handoffCheck(t, err)
	defer rows.Close()
	if rows.Next() {
		t.Fatal("broken persisted evidence/owner link")
	}
	handoffCheck(t, rows.Err())
	if !reflect.DeepEqual(after, mainPathJournalRows(t, f.db)) {
		t.Fatal("retirement not independently visible")
	}
}

func TestIssue174FailureAfterPublishedDisposalRetirement(t *testing.T) {
	f := newIssue174PublishedFailure(t)
	beforeSave := mainPathJournalRows(t, f.peer)
	f.save(t)
	f.unchanged(t, beforeSave)
	f.retireOperation(t)
	v := &issue174Absence{f: f.issue174DisposalFixture}
	denied := errors.New("PF absence refused")
	beforeDB := mainPathJournalRows(t, f.peer)
	if err := f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, v, mainPathJournalUTC); err == nil || v.calls != 0 {
		t.Fatal("runner observed before database absence", err, v.calls)
	}
	f.unchanged(t, beforeDB)
	for _, stage := range []string{"database", "capture", "logical"} {
		t.Run(stage, func(t *testing.T) {
			before := mainPathJournalRows(t, f.peer)
			call := func(ctx context.Context, s queue.LiquibaseSessionRecord) error {
				switch stage {
				case "database":
					return f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, s, v, mainPathJournalUTC)
				case "capture":
					return f.q.RetireLiquibaseSessionPrivateCapture(ctx, s, v, mainPathJournalUTC)
				default:
					return f.q.DiscardSelectedLiquibaseFailureSession(ctx, f.intent, s, v, issue174Later)
				}
			}
			bad := f.session
			bad.WorkerGeneration++
			v.calls = 0
			if err := call(t.Context(), bad); err == nil || v.calls != 0 {
				t.Fatal("stale owner reached absence verifier", err, v.calls)
			}
			f.unchanged(t, before)
			v.err = denied
			if err := call(t.Context(), f.session); !errors.Is(err, denied) || v.calls != 1 {
				t.Fatal("refusal advanced retirement", err, v.calls)
			}
			f.unchanged(t, before)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			v.err, v.cancel = nil, cancel
			if err := call(ctx, f.session); !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled absence advanced retirement", err)
			}
			f.unchanged(t, before)
			v.cancel = nil
			handoffCheck(t, call(t.Context(), f.session))
			if stage == "logical" {
				assertIssue174PublishedFailureRetired(t, f, before)
				after, calls := mainPathJournalRows(t, f.peer), v.calls
				handoffCheck(t, call(t.Context(), f.session))
				if v.calls != calls {
					t.Fatal("completed retirement repeated native probe")
				}
				f.unchanged(t, after)
			} else {
				want := f.expectedPhase(t, before, stage == "capture", mainPathJournalUTC)
				f.unchanged(t, want)
			}
		})
	}
}

func TestIssue174FailureAfterPublishedDisposalSettlement(t *testing.T) {
	for _, fault := range []string{"statement", "busy", "lost-reply", "unreadable", "contradictory"} {
		t.Run(fault, func(t *testing.T) {
			f := newIssue174PublishedFailure(t)
			f.physical(t)
			before := mainPathJournalRows(t, f.peer)
			q := f.q
			var control *handoffReplyConnector
			var release func()
			switch fault {
			case "statement":
				_, err := f.db.Exec(`CREATE TRIGGER pf_refuse BEFORE UPDATE OF runner_phase ON prepare_liquibase_sessions WHEN NEW.runner_phase='retired' BEGIN SELECT RAISE(ABORT,'PF statement refusal'); END`)
				handoffCheck(t, err)
			case "busy":
				tx, err := f.peer.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
				handoffCheck(t, err)
				defer tx.Rollback()
				var n int
				handoffCheck(t, tx.QueryRow("SELECT count(*) FROM prepare_liquibase_sessions").Scan(&n))
				release = func() { handoffCheck(t, tx.Rollback()) }
			default:
				var file string
				handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
				control = &handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}
				if fault == "unreadable" {
					control.field = "unavailable"
				}
				if fault == "contradictory" {
					control.field = "runner_id"
				}
				db := sql.OpenDB(control)
				db.SetMaxOpenConns(1)
				defer db.Close()
				var err error
				q, err = queue.New(db)
				handoffCheck(t, err)
			}
			v := &issue174Absence{f: f.issue174DisposalFixture}
			probe := &issue174FailureSettlementProbe{issue174Absence: v, arm: control}
			err := q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, probe, issue174Later)
			if release != nil {
				release()
			}
			if v.calls != 1 {
				t.Fatal("settlement repeated absence verifier", v.calls)
			}
			switch fault {
			case "statement":
				if err == nil {
					t.Fatal("statement refusal became success")
				}
				f.unchanged(t, before)
			case "busy":
				var coded interface{ Code() int }
				if !errors.As(err, &coded) || coded.Code() != 5 {
					t.Fatal("not a real COMMIT BUSY", err)
				}
				f.unchanged(t, before)
			default:
				if control.commits != 1 {
					t.Fatal("did not lose exactly one real commit reply", control.commits, err)
				}
				if fault == "lost-reply" {
					handoffCheck(t, err)
				} else if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || control.reads == 0 {
					t.Fatal("unknown settlement lost original cause", err, control.reads)
				}
				assertIssue174PublishedFailureRetired(t, f, before)
			}
		})
	}
}
