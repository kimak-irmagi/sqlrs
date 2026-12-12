package queue_test

import (
	"database/sql/driver"
	"testing"
)

// R: guarded constructed consumers; existing field observer and inventory helpers.
func TestIssue174ConsumerContradictoryObservation(t *testing.T) {
	const selection = "SELECT selection.job_id,selection.task_id,selection.attempt_no,"
	const disposal = "SELECT d.reason,d.authority_ref,d.requested_at,d.runner_id"
	cases := []struct {
		name, reason, prefix string
		fields               map[int]driver.Value
	}{
		{"cache-transferred-active-owner", "cache_selected", selection, map[int]driver.Value{9: issue174Later}},
		{"cache-successor-active-owner", "cache_selected", selection, map[int]driver.Value{9: issue174Later, 10: "main-path-session"}},
		{"cache-released-active-owner", "cache_selected", selection, map[int]driver.Value{11: issue174Later, 12: pgDigest("b")}},
		{"cache-invalid-transfer-time", "cache_selected", selection, map[int]driver.Value{9: "invalid"}},
		{"cache-successor-without-transfer", "cache_selected", selection, map[int]driver.Value{10: "main-path-session"}},
		{"cache-release-without-digest", "cache_selected", selection, map[int]driver.Value{11: issue174Later}},
		{"cache-digest-without-release", "cache_selected", selection, map[int]driver.Value{12: pgDigest("b")}},
		{"cache-conflicting-discharge", "cache_selected", selection, map[int]driver.Value{9: issue174Later, 11: issue174Later, 12: pgDigest("b")}},
		{"nonstart-unsupported-basis", "proven_nonstart", disposal, map[int]driver.Value{7: "session"}},
		{"nonstart-anchor-scope", "proven_nonstart", "SELECT task_id,attempt_no,scope_digest,facts_digest,observed_at", map[int]driver.Value{2: pgDigest("b")}},
		{"nonstart-anchor-child", "proven_nonstart", "SELECT task_id,attempt_no,scope_digest,facts_digest,observed_at", map[int]driver.Value{0: "foreign-child"}},
		{"unknown-anchor-child", "unknown_discard", "SELECT task_id,attempt_no FROM prepare_attempt_evidence", map[int]driver.Value{0: "foreign-child"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seed := issue174ConsumerSeed(t, tc.reason)
			positive, base := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			base.record = true
			handoffCheck(t, positive.q.SaveLiquibaseSessionFailureDisposal(t.Context(), positive.intent, positive.session, issue174Later))
			base.record = false
			(&issue174ConsumerFixture{issue174FailureFixture: positive}).assertSaved(t, before)
			limit := issue174ObservationReadLimit(base, tc.prefix)
			f, _ := seed.copy(t)
			before = issue174ConsumerInventory(t, f.peer)
			observed, c := issue174ObserveFields(t, f, base.native, tc.prefix, tc.fields)
			err := observed.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
			if err == nil || c.hits < 1 || c.hits > limit || c.badShape {
				t.Fatal("contradictory consumer observation gained disposal authority or missed its typed row", err, c.hits, c.badShape)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}
