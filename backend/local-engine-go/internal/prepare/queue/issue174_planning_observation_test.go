// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"database/sql/driver"
	"fmt"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P02/J02: the saved plan and complete launch identity are untrusted until
// their canonical bytes, ordered children and ownership have been checked.
// Normal-history copies retain every schema guard and unrelated job.
func TestIssue174PlanningObservation(t *testing.T) {
	s := newIssue174PlanningMatrix(t, "complete")
	f, control := s.seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	plan, found, err := f.q.LoadPlanningResult(t.Context(), s.p.attempt.JobID)
	handoffCheck(t, err)
	if !found || plan.AttemptNo != 1 || plan.ExecutionDigest != s.p.attempt.ExecutionDigest || plan.PlanDigest != s.p.planDigest || !reflect.DeepEqual(plan.Changesets, s.p.changes) {
		t.Fatal("saved plan control lost exact identity")
	}
	attempt, found, err := f.q.LoadPlanningAttempt(t.Context(), s.p.attempt.JobID, 1)
	handoffCheck(t, err)
	if !found || !attempt.PlanSaved || !attempt.OutputComplete || attempt.DecisionSaved || attempt.Attempt.AttemptPlan != s.p.attempt.AttemptPlan || attempt.Clone != s.p.clone || attempt.Capture != s.p.capture || attempt.ClonePhase != "quiescent" {
		t.Fatal("saved launch control lost protected owner")
	}
	f.unchanged(t, before)
	type observation struct {
		name, prefix string
		column       int
		value        driver.Value
	}
	const result = "SELECT plan_codec_revision,execution_digest,result_attempt_no,plan_digest,plan_count,parsed_output_digest,plan_saved_at"
	const changes = "SELECT ordinal,id,author,path,sql_hash,coalesce(checksum,'')"
	const launch = "SELECT a.job_id,a.task_id,a.attempt_no,a.clone_id,a.execution_digest,"
	const intent = "SELECT i.plan_codec_revision,j.purpose,i.plan_saved_at,i.decision_saved_at"
	plans := []observation{
		{"revision", result, 0, "foreign"}, {"execution", result, 1, "foreign"}, {"attempt-null", result, 2, nil}, {"attempt-zero", result, 2, int64(0)},
		{"digest", result, 3, "foreign"}, {"count-null", result, 4, nil}, {"count-negative", result, 4, int64(-1)}, {"count-mismatch", result, 4, int64(4)},
		{"output-null", result, 5, nil}, {"ordinal", changes, 0, int64(8)}, {"changeset-scan", changes, 0, struct{}{}},
		{"id", changes, 1, "foreign"}, {"author", changes, 2, "foreign"}, {"path", changes, 3, "foreign"}, {"hash", changes, 4, "foreign"}, {"checksum", changes, 5, "foreign"},
	}
	launches := []observation{
		{"intent-revision", intent, 0, "foreign"}, {"purpose", intent, 1, "foreign"}, {"scan", launch, 2, struct{}{}},
		{"legacy", launch, 13, int64(1)}, {"planned-name", launch, 6, "foreign"}, {"clone-owner", launch, 14, "foreign"},
		{"clone-generation", launch, 15, int64(0)}, {"source-kind", launch, 16, "foreign"}, {"clone-ref", launch, 19, ""},
		{"runtime-name", launch, 20, ""}, {"runtime-id", launch, 21, "foreign"},
		{"capture-input", launch, 23, ""}, {"capture-duplicate", launch, 24, s.p.capture.ProtectedInput},
		{"capture-helper", launch, 27, "foreign"}, {"capture-protocol", launch, 28, "foreign"},
		{"binding-owner", launch, 30, "foreign"}, {"binding-kind", launch, 31, "psql"}, {"binding-policy", launch, 36, ""},
		{"binding-prefix", launch, 38, int64(2)},
		{"helper-lease", "SELECT count(*) FROM prepare_artifact_leases", 0, int64(0)},
	}
	for _, which := range []string{"plan", "launch"} {
		t.Run(which, func(t *testing.T) {
			cases := plans
			if which == "launch" {
				cases = launches
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					q, c := issue174FinalizationObserver(t, f, control.native, tc.prefix, tc.column, tc.value)
					if which == "plan" {
						got, found, err := q.LoadPlanningResult(t.Context(), s.p.attempt.JobID)
						if err == nil || found || !reflect.DeepEqual(got, queue.PlanningResult{}) || c.hits != 1 {
							t.Fatal("corrupt plan escaped", err, c.hits)
						}
					} else {
						got, found, err := q.LoadPlanningAttempt(t.Context(), s.p.attempt.JobID, 1)
						if err == nil || found || !reflect.DeepEqual(got, queue.PlanningRecoverySnapshot{}) || c.hits != 1 {
							t.Fatal("corrupt launch escaped", err, c.hits)
						}
					}
					f.unchanged(t, before)
				})
			}
		})
	}
	// Both readers must fail closed at every actually reached query and stream.
	for _, which := range []string{"plan", "launch"} {
		t.Run(which+"-io", func(t *testing.T) {
			call := func(f *issue174FailureFixture) error {
				if which == "plan" {
					got, found, err := f.q.LoadPlanningResult(t.Context(), s.p.attempt.JobID)
					if err != nil && (found || !reflect.DeepEqual(got, queue.PlanningResult{})) {
						t.Fatal("partial plan on read refusal")
					}
					return err
				}
				got, found, err := f.q.LoadPlanningAttempt(t.Context(), s.p.attempt.JobID, 1)
				if err != nil && (found || !reflect.DeepEqual(got, queue.PlanningRecoverySnapshot{})) {
					t.Fatal("partial launch on read refusal")
				}
				return err
			}
			f, c := s.seed.copy(t)
			c.record = true
			handoffCheck(t, call(f))
			c.record = false
			for index, read := range c.reads {
				for _, stream := range []bool{false, true} {
					t.Run(fmt.Sprintf("read_%02d/stream_%t", index+1, stream), func(t *testing.T) {
						f, c := s.seed.copy(t)
						before := mainPathJournalRows(t, f.peer)
						c.record, c.failAt, c.stream = true, index+1, stream
						err := call(f)
						c.record = false
						if err == nil || c.hits != 1 || len(c.reads) != index+1 || c.reads[index] != read {
							t.Fatal("read refusal advanced planning consumer", err, c.hits)
						}
						f.unchanged(t, before)
					})
				}
			}
		})
	}
}
