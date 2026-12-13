package queue_test

import (
	"strings"
	"testing"
)

// T01/T02/J02: the six remaining typed metadata conversion contracts after
// comparison with the existing observation matrices. Normal writers establish
// every row and active schema guard. The existing observer corrupts only a
// returned scalar, never persistent history or a successful native proof.
// See issue174-coverage-program-2026-11-18.md. The wider development matrix is
// retained as diagnosis; equivalent existing tests are not duplicated here.
func TestIssue174FinalizationTypedMetadataRefusal(t *testing.T) {
	cases := []struct{ name, kind, phase, prefix string }{
		{"stopped-tail-facts", "consumer", "save", "SELECT json_array(e.evidence_id,e.job_id,e.task_id,e.attempt_no,e.kind"},
		{"capture-intent-targets", "failure", "save", "SELECT slot.job_id,slot.task_id,slot.attempt_no FROM prepare_liquibase_capture_slots slot"},
		{"owned-operation-inventory", "plan", "begin", "SELECT operation_ref,target_path,stage,CASE WHEN"},
		{"terminal-event-proof", "plan", "commit", "SELECT type,ts,status,result_json,error_json FROM prepare_events"},
		{"capture-slot-owner", "failure", "database", "SELECT slot_no,job_id,task_id,attempt_no,reserved_at,prior_retirement_ref"},
		{"capture-retirement-owner", "failure", "database", "SELECT retirement_ref,job_id,task_id,attempt_no,reason,requested_at,verified_at,absence_kind"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var seed *issue174MatrixSeed
			if tc.kind == "consumer" {
				seed = issue174ConsumerSeed(t, "unknown_discard")
				seed.phase = "save"
			} else {
				seed = newIssue174MatrixSeed(t, tc.kind, tc.phase)
			}
			positive, control := seed.copy(t)
			call := func(f *issue174FailureFixture, c *issue174MatrixConnector) error {
				if tc.kind == "consumer" {
					c.probes = func() int { return 0 }
					return f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
				}
				return seed.call(t, f, c)
			}
			before := mainPathJournalRows(t, positive.peer)
			control.record = true
			err := call(positive, control)
			control.record = false
			handoffCheck(t, err)
			if tc.kind == "consumer" {
				(&issue174ConsumerFixture{issue174FailureFixture: positive}).assertSaved(t, before)
			} else {
				seed.assertControl(t, positive, before)
			}
			var target *issue174MatrixRead
			for _, read := range control.reads {
				if strings.HasPrefix(strings.TrimSpace(read.query), tc.prefix) {
					copy := read
					target = &copy
					break
				}
			}
			if target == nil {
				t.Fatal("normal positive control missed its typed authority read")
			}
			f, base := seed.copy(t)
			full := issue174ConsumerInventory(t, f.peer)
			observer, observations := issue174FinalizationObserver(t, f, base.native, tc.prefix, 0, struct{}{})
			f.q = observer
			err = call(f, base)
			if err == nil || observations.hits != 1 {
				t.Fatal("unreadable typed metadata granted authority or missed its exact conversion", err, observations.hits)
			}
			if base.probes == nil || base.probes() != target.probes {
				t.Fatal("typed conversion refusal repeated native observation")
			}
			issue174ConsumerUnchanged(t, f.peer, full)
			// Refusal cannot return new intent from Begin/Confirm: seed.call checks
			// those APIs' complete zero results in addition to their returned error.
		})
	}
}
