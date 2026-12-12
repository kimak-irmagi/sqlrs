// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P02/T03/J02: plan-only public projections are canonical ordered descriptions,
// never executable task admission. Real normal writers provide the saved plan;
// malformed public descriptions cannot change it or enqueue executable work.
func TestIssue174PlanningProjectionCanonicalContract(t *testing.T) {
	seed := newIssue174PlanningLifecycleSeed(t, "plan", "projection")
	canonical := issue174LifecyclePlanningProjection(seed.planning)
	var raw []json.RawMessage
	handoffCheck(t, json.Unmarshal([]byte(canonical), &raw))
	parts := make([]string, len(raw))
	for i, item := range raw {
		parts[i] = string(item)
	}
	join := func(p []string) string { return "[" + strings.Join(p, ",") + "]" }
	replace := func(index int, old, new string) string {
		p := append([]string(nil), parts...)
		if !strings.Contains(p[index], old) {
			t.Fatal("projection mutation missed its declared field", old)
		}
		p[index] = strings.Replace(p[index], old, new, 1)
		return join(p)
	}
	resolve := `{"task_id":"resolve-image","type":"resolve_image","image_id":"postgres:17","resolved_image_id":"` + seed.planning.clone.SourceImageID + `"}`
	withResolve := append([]string{parts[0], resolve}, parts[1:]...)
	// Both allowed producer shapes have exact durable readback and no apply tasks.
	for _, item := range []struct{ name, encoded string }{{"ordinary", canonical}, {"resolved", join(withResolve)}} {
		t.Run("control/"+item.name, func(t *testing.T) {
			p, f, _ := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			handoffCheck(t, p.q.SavePlanningProjection(t.Context(), p.attempt.JobID, item.encoded, mainPathJournalUTC))
			got, found, err := p.q.LoadPlanningProjection(t.Context(), p.attempt.JobID)
			handoffCheck(t, err)
			if !found || got != item.encoded {
				t.Fatal("projection control lost exact canonical bytes")
			}
			after := issue174ConsumerInventory(t, f.peer)
			for table, old := range before {
				if table != "prepare_planning_intents" && after[table] != old {
					t.Fatal("projection enqueued work or changed unrelated ownership", table)
				}
			}
		})
	}
	last := len(parts) - 1
	cases := []struct{ name, encoded string }{
		{"invalid-json", "["}, {"too-short", "[]"}, {"trailing-value", canonical + " null"}, {"noncanonical", " " + canonical},
		{"unknown-field", replace(0, `"planner_kind":"lb"`, `"planner_kind":"lb","status":"succeeded"`)},
		{"empty-task", replace(0, `"task_id":"plan"`, `"task_id":""`)},
		{"duplicate-task", replace(1, `"task_id":"execute-0"`, `"task_id":"plan"`)},
		{"planner-id", replace(0, `"task_id":"plan"`, `"task_id":"other"`)},
		{"planner-type", replace(0, `"type":"plan"`, `"type":"state_execute"`)},
		{"planner-kind", replace(0, `"planner_kind":"lb"`, `"planner_kind":"psql"`)},
		{"instance-mode", replace(last, `"instance_mode":"ephemeral"`, `"instance_mode":"persistent"`)},
		{"instance-parent", replace(last, `"kind":"state"`, `"kind":"image"`)},
		{"missing-cache-observation", replace(1, `,"cached":false`, "")},
		{"missing-state", replace(1, `"output_state_id":"`+strings.Repeat("0", 63)+`1"`, `"output_state_id":""`)},
		{"missing-hash", replace(1, `"task_hash":"`+strings.Repeat("4", 64)+`"`, `"task_hash":""`)},
		{"first-source", replace(1, `"kind":"image"`, `"kind":"state"`)},
		{"later-source", replace(2, `"kind":"state"`, `"kind":"image"`)},
		{"unexpected-task-type", replace(1, `"type":"state_execute"`, `"type":"unknown"`)},
		{"changeset-id", replace(1, `"changeset_id":"`+seed.planning.changes[0].ID+`"`, `"changeset_id":"foreign"`)},
	}
	wrongResolve := append([]string(nil), withResolve...)
	wrongResolve[1] = strings.Replace(wrongResolve[1], `"task_id":"resolve-image"`, `"task_id":"other"`, 1)
	cases = append(cases, struct{ name, encoded string }{"resolve-identity", join(wrongResolve)})
	lateResolve := append([]string{parts[0], parts[1], resolve}, parts[2:]...)
	cases = append(cases, struct{ name, encoded string }{"resolve-position", join(lateResolve)})
	// Structurally complete extra step still contradicts the saved ordered plan.
	extra := strings.ReplaceAll(parts[len(parts)-2], `execute-2`, `execute-3`)
	extra = strings.Replace(extra, strings.Repeat("0", 63)+"2", strings.Repeat("0", 63)+"3", 1)
	extra = strings.Replace(extra, `"output_state_id":"`+strings.Repeat("0", 63)+`3"`, `"output_state_id":"`+strings.Repeat("0", 63)+`4"`, 1)
	extraParts := append(append([]string(nil), parts[:last]...), extra, strings.ReplaceAll(parts[last], strings.Repeat("0", 63)+"3", strings.Repeat("0", 63)+"4"))
	cases = append(cases, struct{ name, encoded string }{"saved-step-count", join(extraParts)})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, f, _ := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			if err := p.q.SavePlanningProjection(t.Context(), p.attempt.JobID, tc.encoded, mainPathJournalUTC); !errors.Is(err, queue.ErrPlanningSchema) {
				t.Fatal("contradictory public projection lost its refusal classification", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			got, found, err := p.q.LoadPlanningProjection(t.Context(), p.attempt.JobID)
			handoffCheck(t, err)
			if found || got != "" {
				t.Fatal("refused projection returned partial public output")
			}
		})
	}
	t.Run("immutable-repeat", func(t *testing.T) {
		p, f, _ := seed.copy(t)
		handoffCheck(t, p.q.SavePlanningProjection(t.Context(), p.attempt.JobID, canonical, mainPathJournalUTC))
		before := issue174ConsumerInventory(t, f.peer)
		changed := replace(1, `"task_hash":"`+strings.Repeat("4", 64)+`"`, `"task_hash":"`+strings.Repeat("5", 64)+`"`)
		if err := p.q.SavePlanningProjection(t.Context(), p.attempt.JobID, changed, issue174Later); err == nil {
			t.Fatal("repeat replaced canonical projection")
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
	// A partially observed publication is not a repair request. The observer
	// changes only one returned scalar, retaining every installed schema guard.
	t.Run("partial-observation", func(t *testing.T) {
		p, f, c := seed.copy(t)
		before := issue174ConsumerInventory(t, f.peer)
		q, observer := issue174FinalizationObserver(t, f, c.native, "SELECT i.plan_projection_json,i.plan_projection_digest,i.plan_projection_saved_at", 0, canonical)
		if err := q.SavePlanningProjection(t.Context(), p.attempt.JobID, canonical, mainPathJournalUTC); err == nil || observer.hits != 1 {
			t.Fatal("partial projection observation granted repair authority", err)
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
}
