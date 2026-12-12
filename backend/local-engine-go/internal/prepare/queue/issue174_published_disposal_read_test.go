// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T02/J02 in issue174-coverage-program-2026-11-18.md: final_published
// disposal must retain the entire published history when any prerequisite
// read is unavailable. The seed contains only normal publication writers;
// these observations qualify SQLite authority, not physical resource absence.
func issue174PublishedDisposalSeed(t *testing.T) *issue174MatrixSeed {
	t.Helper()
	f := newIssue174Published(t, 3)
	file := filepath.Join(t.TempDir(), "published-disposal.db")
	_, err := f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: &issue174FailureFixture{issue174DisposalFixture: f}, snapshot: file}
}

func TestIssue174PublishedDisposalReadRefusals(t *testing.T) {
	seed := issue174PublishedDisposalSeed(t)
	f, control := seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	control.record = true
	handoffCheck(t, f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC))
	control.record = false
	assertIssue174PublishedSave(t, f.issue174DisposalFixture, before)
	reads := append([]issue174MatrixRead(nil), control.reads...)
	if len(reads) < 4 || f.db.Stats().InUse != 0 {
		t.Fatal("control did not release a complete authority read")
	}
	for index, read := range reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
				f, c := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				c.record, c.failAt, c.stream = true, index+1, stream
				err := f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC)
				c.record = false
				if err == nil || c.hits != 1 || len(c.reads) < index+1 || c.reads[index] != read || c.commits != 0 {
					t.Fatal("unreadable authority advanced or missed its native control boundary", err)
				}
				if f.db.Stats().InUse != 0 {
					t.Fatal("read refusal leaked a borrower")
				}
				f.unchanged(t, before)
				// Retrying on the same real pool must see the original exact owner.
				handoffCheck(t, f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC))
				assertIssue174PublishedSave(t, f.issue174DisposalFixture, before)
			})
		}
	}
}

// Validate caller-supplied timestamp/runner syntax before borrowing; a real
// exhausted single-connection pool must return the caller deadline without
// writing disposal intent. Every refusal retains a same-pool positive control.
func TestIssue174PublishedDisposalAdmissionRefusals(t *testing.T) {
	seed := issue174PublishedDisposalSeed(t)
	for _, mode := range []string{"timestamp", "runner", "exhausted-pool"} {
		t.Run(mode, func(t *testing.T) {
			f, c := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			session, at := f.session, mainPathJournalUTC
			ctx := t.Context()
			if mode == "timestamp" {
				at = "2026-11-26T01:00:00+07:00"
			}
			if mode == "runner" {
				session.RunnerID = "unresolved-runner"
			}
			var release func()
			if mode == "exhausted-pool" {
				conn, err := f.db.Conn(t.Context())
				handoffCheck(t, err)
				t.Cleanup(func() { _ = conn.Close() })
				release = func() { handoffCheck(t, conn.Close()) }
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(t.Context(), 50*time.Millisecond)
				defer cancel()
			}
			c.record = true
			err := f.q.SaveLiquibaseSessionPublishedDisposal(ctx, session, at)
			c.record = false
			if release != nil {
				release()
			}
			want := queue.ErrCommonAttempt
			if mode == "exhausted-pool" {
				want = context.DeadlineExceeded
			}
			if !errors.Is(err, want) || len(c.reads) != 0 || len(c.writes) != 0 || c.commits != 0 || f.db.Stats().InUse != 0 {
				t.Fatal("admission refusal borrowed, wrote or lost its cause", err)
			}
			f.unchanged(t, before)
			handoffCheck(t, f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC))
			assertIssue174PublishedSave(t, f.issue174DisposalFixture, before)
		})
	}
}
