// Audited F01/F02 reuse: only normal-writer owner association observations.
// The separate future-producer consumer matrix remains unimported.
package queue_test

import (
	"database/sql/driver"
	"strings"
	"testing"
)

func TestIssue174FailureOwnerAssociationObservation(t *testing.T) {
	const clones = "SELECT clone_id,clone_generation,source_kind"
	const sessions = "SELECT session_id,job_id,clone_id,session_no"
	const attempts = "SELECT a.job_id,a.task_id,a.attempt_no,a.clone_id"
	const invocations = "SELECT job_id,task_id,attempt_no,session_id,invocation_ref"
	cases := []struct {
		name, phase, prefix string
		fields              map[int]driver.Value
	}{
		{"clone-association", "save", clones, map[int]driver.Value{0: "foreign-clone"}},
		{"clone-retired-before-child", "save", clones, map[int]driver.Value{7: "released"}},
		{"session-ordinal", "save", sessions, map[int]driver.Value{3: int64(2)}},
		{"session-start-source", "save", sessions, map[int]driver.Value{6: "state"}},
		{"session-created-time", "save", sessions, map[int]driver.Value{19: issue174Later}},
		{"child-executor-kind", "save", attempts, map[int]driver.Value{14: "container"}},
		{"child-generation", "save", attempts, map[int]driver.Value{5: int64(2)}},
		{"partial-child-completion", "save", invocations, map[int]driver.Value{11: nil}},
		{"operation-unretired", "logical", "SELECT operation_ref,target_path,source_ref,identity_json", map[int]driver.Value{6: "running"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seed := newIssue174MatrixSeed(t, "failure", tc.phase)
			positive, base := seed.copy(t)
			before := mainPathJournalRows(t, positive.peer)
			base.record = true
			handoffCheck(t, seed.call(t, positive, base))
			base.record = false
			seed.assertControl(t, positive, before)
			limit := issue174ObservationReadLimit(base, tc.prefix)
			probes := base.probes()
			f, calls := seed.copy(t)
			full := issue174ConsumerInventory(t, f.peer)
			observed, c := issue174ObserveFields(t, f, base.native, tc.prefix, tc.fields)
			f.q = observed
			err := seed.call(t, f, calls)
			if err == nil || c.hits < 1 || c.hits > limit || c.badShape || calls.probes() > probes {
				t.Fatal("foreign or partially retired owner gained authority", err, c.hits, c.badShape)
			}
			issue174ConsumerUnchanged(t, f.peer, full)
		})
	}
}

// Semantic contradiction can be classified after a complete consistent owner
// read. Bound observations by the normal control and forbid repeated verifiers.
func issue174ObservationReadLimit(control *issue174MatrixConnector, prefix string) int {
	count := 0
	for _, read := range control.reads {
		if strings.HasPrefix(strings.TrimSpace(read.query), prefix) {
			count++
		}
	}
	return count
}
