// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P02/J02: a caller that no longer owns the planning generation, has cancelled,
// or cannot borrow a connection cannot authorize physical cleanup. Reuse the
// normal planning histories and metadata observers from the approved release
// matrix; no observer here supplies evidence of native Docker absence.
func TestIssue174PlanningCleanupAdmission(t *testing.T) {
	for _, phase := range []string{"save", "capture", "input", "release"} {
		t.Run(phase, func(t *testing.T) {
			s := newIssue174PlanningRelease(t, phase)
			for _, mode := range []string{"generation", "cancelled", "exhausted-pool"} {
				t.Run(mode, func(t *testing.T) {
					f, c := s.s.seed.copy(t)
					p := s.s.p
					before := issue174ConsumerInventory(t, f.peer)
					controlBefore := mainPathJournalRows(t, f.peer)
					v := &issue174ReleaseProbe{mainPathPreviewAbsence: &mainPathPreviewAbsence{
						db: f.db, attempt: p.attempt, clone: p.clone, dbID: p.op.RuntimeRef, input: p.capture.ProtectedInput,
					}}
					ctx, generation := t.Context(), 1
					if mode == "generation" {
						generation = 0
					}
					var release func()
					if mode == "cancelled" {
						var cancel context.CancelFunc
						ctx, cancel = context.WithCancel(t.Context())
						cancel()
					}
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
					var err error
					switch phase {
					case "save":
						var got queue.PlanningCaptureDisposal
						got, err = f.q.SavePrivatePlanningCaptureDisposal(ctx, p.attempt, generation, "plan_saved", p.planDigest, issue174Later)
						if !reflect.ValueOf(got).IsZero() {
							t.Fatal("refused planning disposal returned partial authority")
						}
					case "capture":
						err = f.q.RetirePrivatePlanningCapture(ctx, p.attempt, generation, v, issue174Later)
					case "input":
						err = f.q.RetirePlanningArtifact(ctx, p.attempt, generation, "input", v, issue174Later)
					case "release":
						err = f.q.ReleasePlanningClone(ctx, p.attempt, generation, v)
					}
					c.record = false
					if release != nil {
						release()
					}
					if err == nil || v.calls != 0 || len(c.reads) != 0 || len(c.writes) != 0 || f.db.Stats().InUse != 0 {
						t.Fatal("refused planning owner advanced to an observation or leaked a borrower", err, v.calls)
					}
					issue174ConsumerUnchanged(t, f.peer, before)
					// The same original owner remains usable after connection release.
					handoffCheck(t, s.call(t, f, v))
					s.assertControl(t, f, controlBefore)
				})
			}
		})
	}
}
