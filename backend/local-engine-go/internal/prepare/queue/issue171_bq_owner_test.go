package queue

import (
	"testing"

	"github.com/sqlrs/engine-local/internal/instanceaccess"
)

// BQ2. Vary only the already-read inventory. These checks exercise the rule
// for attributing work, never claim that SQLite permits contradictory rows.
func TestIssue171BQ2Attribution(t *testing.T) {
	for _, cut := range []string{"clean", "attempt", "invocation", "restore", "operation", "runner-start", "partial-retirement"} {
		t.Run(cut, func(t *testing.T) {
			s := LiquibaseSessionRecord{JobID: "job", SessionID: "s", CloneID: "clone", RunnerPhase: "planned", DBPhase: "running", StartKind: "state", StartID: "state", CursorKind: "state", CursorID: "state", StartPosition: 2, CursorPosition: 2}
			c := LiquibaseFailureClone{Plan: ClonePlan{ID: "clone", Ref: "jobs/job/runtime_clone", SourceKind: "state", SourceStateID: "state"}, Phase: "allocated"}
			o := LiquibaseFailureOwners{Intent: FinalizationSnapshot{JobID: "job"}, Sessions: []LiquibaseSessionRecord{s}, Clones: []LiquibaseFailureClone{c}}
			switch cut {
			case "attempt":
				o.Attempts = []LiquibaseFailureAttempt{{Record: AttemptRecord{AttemptPlan: AttemptPlan{CloneID: c.Plan.ID}}}}
			case "invocation":
				o.Invocations = []LiquibaseFailureInvocation{{Record: LiquibaseInvocationRecord{SessionID: s.SessionID}}}
			case "restore":
				o.Restores = []LiquibaseCacheRestore{{SessionID: s.SessionID}}
			case "operation":
				o.Operations = []instanceaccess.Operation{{Target: "root/jobs/job/runtime_clone", Ref: "runtime_clone", Stage: "retired"}}
			case "runner-start":
				o.Sessions[0].RunnerPhase = "running"
			case "partial-retirement":
				at := "2026-12-25T00:00:00Z"
				o.Sessions[0].RetiredAt = &at
			}
			_, _, err := unmaterializedFailureOwner(o, s)
			if (err == nil) != (cut == "clean") {
				t.Fatal("unexpected retirement eligibility", err)
			}
		})
	}
}
