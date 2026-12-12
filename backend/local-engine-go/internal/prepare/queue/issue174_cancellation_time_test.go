// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J02/T01: cancellation preserves admitted UTC bytes without normalization.
// Go's permissive RFC3339 parser also accepts shapes that the storage contract
// rejects. Validate through the public writer with real installed SQL guards.
func TestIssue174CancellationUTCLexicalContract(t *testing.T) {
	seed := newIssue174PlanningMatrix(t, "complete")
	cases := []struct {
		name, at string
		valid    bool
	}{
		{"zulu", "2026-11-08T12:00:00Z", true},
		{"zero-offset", "2026-11-08T12:00:00+00:00", true},
		{"fraction", "2026-11-08T12:00:00.1Z", true},
		{"nanoseconds", "2026-11-08T12:00:00.123456789Z", true},
		{"offset-fraction", "2026-11-08T12:00:00.123456789+00:00", true},
		{"local", "2026-11-08T12:00:00", false},
		{"nonzero-offset", "2026-11-08T12:00:00+01:00", false},
		{"too-short", "Z", false},
		{"too-long", "2026-11-08T12:00:00.1234567890Z", false},
		{"date-separator", "2026-11-08 12:00:00Z", false},
		{"hour-separator", "2026-11-08T12-00:00Z", false},
		{"minute-separator", "2026-11-08T12:00-00Z", false},
		{"one-digit-hour", "2026-11-08T2:00:00Z", false},
		{"empty-fraction", "2026-11-08T12:00:00.Z", false},
		{"comma-fraction", "2026-11-08T12:00:00,1Z", false},
		{"nondecimal-fraction", "2026-11-08T12:00:00.1aZ", false},
		{"invalid-calendar", "2026-02-30T12:00:00Z", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, _ := seed.seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			got, err := f.q.RequestJobCancellation(t.Context(), seed.p.attempt.JobID, tc.at)
			if !tc.valid {
				if err == nil || got != (queue.JobCancellation{}) {
					t.Fatal("non-contract UTC granted cancellation authority", err)
				}
				issue174ConsumerUnchanged(t, f.peer, before)
				return
			}
			if err != nil || got != (queue.JobCancellation{JobID: seed.p.attempt.JobID, RequestedAt: tc.at}) {
				t.Fatal("admitted UTC bytes changed", err)
			}
			var saved string
			handoffCheck(t, f.peer.QueryRow("SELECT requested_at FROM prepare_liquibase_job_cancellations WHERE job_id=?", got.JobID).Scan(&saved))
			if saved != tc.at {
				t.Fatal("UTC writer normalized the immutable request")
			}
			after := issue174ConsumerInventory(t, f.peer)
			for table, old := range before {
				if table != "prepare_liquibase_job_cancellations" && after[table] != old {
					t.Fatal("UTC admission changed unrelated authority", table)
				}
			}
		})
	}
}
