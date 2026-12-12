// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P01/J01/J02: a repeated continuation accepts the original immutable suffix
// while current execution status advances. It cannot replace a saved chain.
// See the approved programme and normal_planning_continuation's contract.
func TestIssue174PlanningSuffixRepeat(t *testing.T) {
	seed, launch := newIssue174FirstSessionProof(t)
	f, c := seed.copy(t)
	tasks, err := f.q.ListTasks(t.Context(), launch.Session.JobID)
	handoffCheck(t, err)
	if len(tasks) != 5 {
		t.Fatal("complete real continuation missing", len(tasks))
	}
	for i := 1; i < len(tasks); i++ {
		tasks[i].Status = "queued"
	}
	before := mainPathJournalRows(t, f.peer)
	c.record = true
	handoffCheck(t, f.q.AppendPlanningSuffix(t.Context(), launch.Session.JobID, tasks))
	c.record = false
	f.unchanged(t, before)
	for index, read := range c.reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
				f, c := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				c.record, c.failAt, c.stream = true, index+1, stream
				err := f.q.AppendPlanningSuffix(t.Context(), launch.Session.JobID, tasks)
				c.record = false
				if err == nil || c.hits != 1 || len(c.reads) != index+1 || c.reads[index] != read {
					t.Fatal("unreadable suffix was accepted", err, c.hits)
				}
				f.unchanged(t, before)
			})
		}
	}
	text := func(s string) *string { return &s }
	cases := []struct {
		name   string
		change func([]queue.TaskRecord) []queue.TaskRecord
	}{
		{"empty", func(x []queue.TaskRecord) []queue.TaskRecord { return nil }},
		{"truncated", func(x []queue.TaskRecord) []queue.TaskRecord { return x[:2] }},
		{"plan-owner", func(x []queue.TaskRecord) []queue.TaskRecord { x[0].JobID = "foreign"; return x }},
		{"plan-name", func(x []queue.TaskRecord) []queue.TaskRecord { x[0].TaskID = "foreign"; return x }},
		{"plan-type", func(x []queue.TaskRecord) []queue.TaskRecord { x[0].Type = "state_execute"; return x }},
		{"suffix-owner", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].JobID = "foreign"; return x }},
		{"suffix-position", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].Position = 99; return x }},
		{"suffix-empty-name", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].TaskID = ""; return x }},
		{"suffix-plan-name", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].TaskID = "plan"; return x }},
		{"suffix-status", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].Status = "failed"; return x }},
		{"suffix-name", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].TaskID = "foreign"; return x }},
		{"suffix-type", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].Type = "prepare_instance"; return x }},
		{"suffix-input-kind", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].InputKind = text("state"); return x }},
		{"suffix-input", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].InputID = text("foreign"); return x }},
		{"suffix-output", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].OutputStateID = text("foreign"); return x }},
		{"suffix-hash", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].TaskHash = text("foreign"); return x }},
		{"suffix-change", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].ChangesetID = text("foreign"); return x }},
		{"suffix-author", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].ChangesetAuthor = text("foreign"); return x }},
		{"suffix-path", func(x []queue.TaskRecord) []queue.TaskRecord { x[1].ChangesetPath = text("foreign"); return x }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			f, _ := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			other := item.change(append([]queue.TaskRecord(nil), tasks...))
			if err := f.q.AppendPlanningSuffix(t.Context(), launch.Session.JobID, other); err == nil {
				t.Fatal("different continuation replaced saved suffix")
			}
			f.unchanged(t, before)
		})
	}
}
