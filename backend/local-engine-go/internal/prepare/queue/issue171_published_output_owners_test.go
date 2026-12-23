package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
	storeSQLite "github.com/sqlrs/engine-local/internal/store/sqlite"
	sqlitedriver "modernc.org/sqlite"
)

// A02/CC04: the first publication remains owned after the cursor advances to
// another state. Real normal writers create every binding and publication;
// metadata observations here do not claim native SQL/absence qualification.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md §4A.
func TestIssue171A02PublishedOutputOwners(t *testing.T) {
	for _, status := range []string{"running", "queued", "recovery_required", "terminal"} {
		t.Run(status+"-owner", func(t *testing.T) {
			f := newWorkingHandoffFixtureSteps(t, 3)
			output := strings.Repeat("5", 64)
			root := filepath.Dir(filepath.Dir(filepath.Dir(f.op.Target)))
			dir := filepath.Join(root, output)
			handoffCheck(t, statefs.VerifyPublishedMarker(dir, "copy"))
			payload := filepath.Join(dir, "independent-output")
			handoffCheck(t, os.WriteFile(payload, []byte("published prefix must survive"), 0600))
			if status == "terminal" {
				f.ready(t)
				intent, err := f.q.PublishWorkingInstanceAndBeginFinalization(t.Context(), f.session, f.entry, f.binding, f.op)
				handoffCheck(t, err)
				handoffCheck(t, f.q.RetireTransferredLiquibaseSession(t.Context(), f.session,
					&handoffAbsence{db: f.db, session: f.session, database: f.binding.RuntimeRef}, mainPathJournalUTC))
				confirmed, err := f.q.ConfirmProjectionsRemoved(t.Context(), intent, &handoffProjectionProbe{db: f.db}, mainPathJournalUTC)
				handoffCheck(t, err)
				handoffCheck(t, f.q.CommitFinalization(t.Context(), confirmed, mainPathJournalUTC, "2026-11-08T12:00:00Z"))
			} else {
				handoffCheck(t, f.q.UpdateJob(t.Context(), f.session.JobID, queue.JobUpdate{Status: &status}))
			}
			var accidentalPins int
			handoffCheck(t, f.db.QueryRow(`SELECT
 (SELECT count(*) FROM prepare_clones WHERE source_state_id=?) +
 (SELECT count(*) FROM prepare_liquibase_sessions WHERE cursor_state_id=? AND retired_at IS NULL) +
 (SELECT count(*) FROM prepare_liquibase_cache_restores WHERE state_id=?)`, output, output, output).Scan(&accidentalPins))
			if accidentalPins != 0 {
				t.Fatal("fixture masks missing output ownership with another pin", accidentalPins)
			}
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			before := mainPathJournalRows(t, f.db)
			for reopen := 0; reopen < 2; reopen++ {
				issue171ReadPublishedOwner(t, file, output, status != "terminal")
				if got, err := os.ReadFile(payload); err != nil || string(got) != "published prefix must survive" {
					t.Fatal("owner query changed published bytes", err)
				}
				handoffCheck(t, statefs.VerifyPublishedMarker(dir, "copy"))
				if !reflect.DeepEqual(before, mainPathJournalRows(t, f.db)) {
					t.Fatal("read-only ownership query changed journal")
				}
			}
		})
	}
	for _, fault := range []string{"query", "stream", "inconsistent-owner"} {
		t.Run(fault, func(t *testing.T) {
			f := newWorkingHandoffFixtureSteps(t, 3)
			output := strings.Repeat("5", 64)
			base := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, f.db, f.q, f.session)}
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			issue171ReadPublishedOwner(t, file, output, true)
			before := mainPathJournalRows(t, f.db)
			if fault == "inconsistent-owner" {
				observed, c := issue174ObserveFields(t, base, &sqlitedriver.Driver{}, "SELECT j.prepare_kind,", map[int]driver.Value{1: nil})
				held, err := observed.IsStatePinnedForPrepare(t.Context(), output)
				if err == nil || held || c.hits == 0 {
					t.Fatal("missing owner provenance permitted eviction", held, err, c.hits)
				}
			} else {
				observed, c := base.readFault(t)
				c.query, c.fault = "FROM prepare_jobs j INDEXED BY", fault
				held, err := observed.IsStatePinnedForPrepare(t.Context(), output)
				if !errors.Is(err, errIssue174FailureRead) || held || c.hits != 1 {
					t.Fatal("unreadable ownership treated as absence", held, err, c.hits)
				}
			}
			if !reflect.DeepEqual(before, mainPathJournalRows(t, f.db)) {
				t.Fatal("rejected ownership read changed journal")
			}
		})
	}
}

// Each check uses a fresh file connection and the public deletion-facing reader.
// The optional assertion keeps this first red test buildable before the queue
// acquires its approved shared-reader capability; it is not a product seam.
func issue171ReadPublishedOwner(t *testing.T, file, output string, want bool) {
	t.Helper()
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	defer peer.Close()
	s, err := storeSQLite.New(peer)
	handoffCheck(t, err)
	held, err := s.StateProtectedByPrepare(t.Context(), output)
	if err != nil || held != want {
		t.Fatalf("published output protection=%t want=%t err=%v", held, want, err)
	}
	q, err := queue.New(peer)
	handoffCheck(t, err)
	reader, ok := any(q).(interface {
		IsStatePinnedForPrepare(context.Context, string) (bool, error)
	})
	if !ok {
		t.Fatal("approved queue protection capability missing")
	}
	held, err = reader.IsStatePinnedForPrepare(t.Context(), output)
	if err != nil || held != want {
		t.Fatalf("queue protection disagrees: %t want=%t err=%v", held, want, err)
	}
}
