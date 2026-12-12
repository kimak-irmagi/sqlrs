// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P02: only a genuinely committed operation may survive a lost reply. This
// decorator forwards the real autocommit write before hiding its response.
type issue174ReleaseReply struct {
	handoffReplyConnector
	update string
	hits   int
}

func (c *issue174ReleaseReply) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174ReleaseReplyConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174ReleaseReplyConn struct {
	*handoffReplyConn
	control *issue174ReleaseReply
}

func (c *issue174ReleaseReplyConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	result, err := c.handoffReplyConn.ExecContext(ctx, q, args)
	if err == nil && c.control.update != "" && strings.HasPrefix(strings.TrimSpace(q), c.control.update) {
		c.control.hits++
		c.control.update = ""
		return nil, errHandoffLostReply
	}
	return result, err
}

func TestIssue174PlanningReleaseSettlement(t *testing.T) {
	for _, phase := range []string{"save", "capture", "input", "release"} {
		t.Run(phase, func(t *testing.T) {
			s := newIssue174PlanningRelease(t, phase)
			probe := func(f *issue174FailureFixture) *issue174ReleaseProbe {
				return &issue174ReleaseProbe{mainPathPreviewAbsence: &mainPathPreviewAbsence{db: f.peer, attempt: s.s.p.attempt, clone: s.s.p.clone, dbID: s.s.p.op.RuntimeRef, input: s.s.p.capture.ProtectedInput}}
			}
			t.Run("committed-lost-reply", func(t *testing.T) {
				f, native := s.s.seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				var file string
				handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
				c := &issue174ReleaseReply{handoffReplyConnector: handoffReplyConnector{path: file, native: native.native}}
				db := sql.OpenDB(c)
				db.SetMaxOpenConns(1)
				t.Cleanup(func() { _ = db.Close() })
				q, err := queue.New(db)
				handoffCheck(t, err)
				f.q = q
				if phase == "save" {
					c.armed = true
				} else if phase == "release" {
					c.update = "UPDATE prepare_clones SET phase='released'"
				} else {
					c.update = "UPDATE prepare_planning_attempt_artifacts SET"
				}
				v := probe(f)
				err = s.call(t, f, v)
				if phase == "save" || phase == "capture" {
					handoffCheck(t, err)
				} else if err == nil {
					t.Fatal("legacy single-write API hid lost reply")
				}
				if phase == "save" && c.commits != 1 || phase != "save" && c.hits != 1 {
					t.Fatal("lost reply did not follow exactly one real publication", c.commits, c.hits)
				}
				s.assertControl(t, f, before)
				committed := mainPathJournalRows(t, f.peer)
				// Resume from the committed milestones, without another write or replay.
				handoffCheck(t, s.call(t, f, probe(f)))
				f.unchanged(t, committed)
			})
			t.Run("real-busy", func(t *testing.T) {
				f, _ := s.s.seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				// A separate RESERVED lock permits all authority reads and refuses the
				// reached writer. No fabricated SQLITE_BUSY or synthetic history is used.
				lock, err := f.peer.Conn(t.Context())
				handoffCheck(t, err)
				_, err = lock.ExecContext(t.Context(), "BEGIN IMMEDIATE")
				handoffCheck(t, err)
				v := probe(f)
				err = s.call(t, f, v)
				_, rollback := lock.ExecContext(context.Background(), "ROLLBACK")
				handoffCheck(t, rollback)
				handoffCheck(t, lock.Close())
				if err == nil {
					t.Fatal("busy writer certified uncommitted retirement")
				}
				f.unchanged(t, before)
				handoffCheck(t, s.call(t, f, probe(f)))
				s.assertControl(t, f, before)
			})
		})
	}
}

// Context cancellation at a reached external observation cannot become a
// durable absence milestone. The original exact owner remains retryable.
type issue174CancelledReleaseProbe struct{ cancel context.CancelFunc }

func (v issue174CancelledReleaseProbe) VerifyPlanningArtifactAbsent(context.Context, string, string, string) error {
	v.cancel()
	return context.Canceled
}
func TestIssue174PlanningCaptureCancellation(t *testing.T) {
	s := newIssue174PlanningRelease(t, "capture")
	f, _ := s.s.seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := f.q.RetirePrivatePlanningCapture(ctx, s.s.p.attempt, 1, issue174CancelledReleaseProbe{cancel}, issue174Later)
	if err == nil || !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal("cancelled absence became retirement", err)
	}
	f.unchanged(t, before)
}
