package queue_test

import (
	"strings"
	"testing"
)

// F02/F03 audit the five normal-writer cases from #174's typed observation
// matrix. Its stopped-unknown consumer case requires unavailable #170 producer
// authority and is not imported or treated as a successful test here.
func TestIssue173NormalFinalizationTypedMetadataRefusal(t *testing.T) {
	cases := []struct{ name, kind, phase, prefix string }{
		{"capture-intent-targets", "failure", "save", "SELECT slot.job_id,slot.task_id,slot.attempt_no FROM prepare_liquibase_capture_slots slot"},
		{"owned-operation-inventory", "plan", "begin", "SELECT operation_ref,target_path,stage,CASE WHEN"},
		{"terminal-event-proof", "plan", "commit", "SELECT type,ts,status,result_json,error_json FROM prepare_events"},
		{"capture-slot-owner", "failure", "database", "SELECT slot_no,job_id,task_id,attempt_no,reserved_at,prior_retirement_ref"},
		{"capture-retirement-owner", "failure", "database", "SELECT retirement_ref,job_id,task_id,attempt_no,reason,requested_at,verified_at,absence_kind"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seed := newIssue174MatrixSeed(t, tc.kind, tc.phase)
			positive, control := seed.copy(t)
			before := mainPathJournalRows(t, positive.peer)
			control.record = true
			err := seed.call(t, positive, control)
			control.record = false
			handoffCheck(t, err)
			seed.assertControl(t, positive, before)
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
			err = seed.call(t, f, base)
			if err == nil || observations.hits != 1 {
				t.Fatal("unreadable typed metadata granted authority or missed its exact conversion", err, observations.hits)
			}
			if base.probes == nil || base.probes() != target.probes {
				t.Fatal("typed conversion refusal repeated native observation")
			}
			issue174ConsumerUnchanged(t, f.peer, full)
			// seed.call also checks complete zero results from Begin/Confirm refusals.
		})
	}
}
