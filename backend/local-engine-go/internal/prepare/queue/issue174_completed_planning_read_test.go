// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P02/J02: complete, normally produced plan/projection/decision histories must
// remain read-only and fail closed at every reached query or result stream.
// See issue174-coverage-program-2026-11-18.md; this enables no replay dispatcher.
func TestIssue174CompletedPlanningReadRefusal(t *testing.T) {
	for _, style := range []string{"plan", "explain", "retained"} {
		steps := issue174PlanningLifecycleSteps(style)
		seed, _ := issue174RepeatedPlanningSeed(t, style, steps[len(steps)-1])
		for _, reader := range []string{"attempt", "result", "projection", "decision", "resume"} {
			t.Run(style+"/"+reader, func(t *testing.T) {
				call := func(f *issue174FailureFixture) (any, bool, error) {
					id := seed.planning.attempt.JobID
					switch reader {
					case "attempt":
						return f.q.LoadPlanningAttempt(t.Context(), id, 1)
					case "result":
						return f.q.LoadPlanningResult(t.Context(), id)
					case "projection":
						return f.q.LoadPlanningProjection(t.Context(), id)
					case "decision":
						return f.q.LoadPlanningDecision(t.Context(), id)
					default:
						return nil, false, f.q.CheckLiquibaseProjectionResume(t.Context(), id)
					}
				}
				_, f, c := seed.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				c.record = true
				value, found, err := call(f)
				c.record = false
				handoffCheck(t, err)
				expected := reader == "attempt" || reader == "result" || reader == "projection" && style == "plan" || reader == "decision" && style == "explain"
				if found != expected || len(c.writes) != 0 {
					t.Fatal("completed history lost exact presence or reader wrote metadata")
				}
				if reader == "attempt" {
					snapshot := value.(queue.PlanningRecoverySnapshot)
					if !snapshot.PlanSaved || !snapshot.OutputComplete || snapshot.DecisionSaved != (style == "explain") || snapshot.Attempt.Resolution != "planning_result_saved" {
						t.Fatal("completed reader lost validated authority")
					}
				}
				issue174ConsumerUnchanged(t, f.peer, before)
				for index, read := range c.reads {
					for _, stream := range []bool{false, true} {
						t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
							_, f, refused := seed.copy(t)
							before := issue174ConsumerInventory(t, f.peer)
							refused.record, refused.failAt, refused.stream = true, index+1, stream
							partial, found, err := call(f)
							refused.record = false
							if err == nil || found || refused.hits != 1 || len(refused.reads) != index+1 || refused.reads[index] != read || len(refused.writes) != 0 {
								t.Fatal("unreadable completed history advanced or granted authority", err)
							}
							if partial != nil && !reflect.ValueOf(partial).IsZero() {
								t.Fatal("reader returned a partial proof")
							}
							issue174ConsumerUnchanged(t, f.peer, before)
						})
					}
				}
			})
		}
	}
}
