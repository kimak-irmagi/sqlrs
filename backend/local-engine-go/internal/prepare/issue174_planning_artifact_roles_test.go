// Audited reuse: issue173-completion-program-2026-12-07.md F05.
package prepare

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

type issue174PlanningRoleObservation struct{ Kind, Ref, Executor string }
type issue174PlanningRoleProbe struct {
	normalLiquibaseAbsence
	seen []issue174PlanningRoleObservation
}

func (v *issue174PlanningRoleProbe) VerifyPlanningArtifactAbsent(ctx context.Context, kind, ref, executor string) error {
	v.seen = append(v.seen, issue174PlanningRoleObservation{kind, ref, executor})
	return v.normalLiquibaseAbsence.VerifyPlanningArtifactAbsent(ctx, kind, ref, executor)
}

// P02/J02: per-artifact repeats still require the exact supported observer.
// A normal private-capture observer certifies its executor, not independent
// stdout/stderr/manifest files. Already retired timestamps do not grant those
// unsupported proofs. Use a complete current connected history, no legacy or
// recovery producer, and retain native qualification separately.
func TestIssue174PlanningArtifactObserverRoles(t *testing.T) {
	m, p, job, db, runtime := newIssue174Workflow(t)
	if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
		t.Fatal("connected publication prerequisite failed")
	}
	q := m.queue.(*queue.SQLiteStore)
	saved, found, err := q.LoadPlanningAttempt(t.Context(), job, 1)
	if err != nil || !found || !saved.PlanSaved || saved.Attempt.Phase != "closed" {
		t.Fatal("published planning identity unavailable", err)
	}
	peer := issue174ManagerPeer(t, db)
	before := issue174ManagerInventory(t, peer)
	for _, item := range []struct {
		kind, ref string
		allowed   bool
	}{
		{"executor", saved.Attempt.PlannedExecutorName, true},
		{"stdout", saved.Capture.Stdout, false},
		{"stderr", saved.Capture.Stderr, false},
		{"manifest", saved.Capture.Manifest, false},
		{"unsupported-kind", "", false},
	} {
		t.Run(item.kind, func(t *testing.T) {
			v := &issue174PlanningRoleProbe{normalLiquibaseAbsence: normalLiquibaseAbsence{runtime: runtime, planning: saved}}
			err := q.RetirePlanningArtifact(t.Context(), saved.Attempt, saved.Attempt.WorkerGeneration, item.kind, v, m.normalTimestamp())
			if item.allowed && err != nil || !item.allowed && !errors.Is(err, queue.ErrPlanningSchema) {
				t.Fatal("artifact role received unsupported absence authority", err)
			}
			if item.kind == "unsupported-kind" {
				if len(v.seen) != 0 {
					t.Fatal("unknown artifact role reached an observer")
				}
			} else if !reflect.DeepEqual(v.seen, []issue174PlanningRoleObservation{{item.kind, item.ref, saved.Attempt.ExecutorID}}) {
				t.Fatal("artifact role lost its exact saved reference or executor identity")
			}
			if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) || db.Stats().InUse != 0 {
				t.Fatal("artifact repeat/refusal rewrote committed history or leaked a borrower")
			}
		})
	}
}
