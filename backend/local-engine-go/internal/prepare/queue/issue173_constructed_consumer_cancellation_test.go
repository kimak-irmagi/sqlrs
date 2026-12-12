package queue_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// RF01–RF03/T02: a cancellation after the actual effectful INSERT must settle
// as rollback, preserving every original physical reason and evidence record.
func TestIssue174ConsumerCancellation(t *testing.T) {
	for _, reason := range []string{"cache_selected", "proven_nonstart", "unknown_discard"} {
		t.Run(reason, func(t *testing.T) {
			seed := issue174ConsumerSeed(t, reason)
			positive, _ := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			handoffCheck(t, positive.q.SaveLiquibaseSessionFailureDisposal(t.Context(), positive.intent, positive.session, issue174Later))
			(&issue174ConsumerFixture{issue174FailureFixture: positive}).assertSaved(t, before)
			for _, point := range []string{"before", "after-retirement-insert"} {
				t.Run(point, func(t *testing.T) {
					f, c := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					if point == "before" {
						cancel()
					} else {
						c.cancel, c.cancelAfter = cancel, "INSERT INTO prepare_liquibase_capture_retirements"
					}
					c.record = true
					err := f.q.SaveLiquibaseSessionFailureDisposal(ctx, f.intent, f.session, issue174Later)
					c.record = false
					if !errors.Is(err, context.Canceled) || errors.Is(err, queue.ErrFinalizationIndeterminate) {
						t.Fatal("cancelled consumer lost proven rollback classification", err)
					}
					if point == "before" {
						if len(c.writes) != 0 || len(c.reads) != 0 {
							t.Fatal("pre-cancelled consumer reached SQLite authority")
						}
					} else if c.cancellations != 1 || len(c.writes) != 1 || c.writes[0].affected != 1 {
						t.Fatal("cancellation did not follow the actual retirement INSERT", c.cancellations, len(c.writes))
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}
