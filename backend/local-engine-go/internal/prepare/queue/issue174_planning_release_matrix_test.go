// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P01/P02: successful normal planning precedes private retirement. Each phase
// owns only its exact metadata fields; no injected observation certifies Docker.
type issue174PlanningRelease struct {
	s     *issue174PlanningMatrix
	phase string
}

func newIssue174PlanningRelease(t *testing.T, phase string) *issue174PlanningRelease {
	t.Helper()
	s := newIssue174PlanningMatrix(t, "complete")
	p := s.p
	handoffCheck(t, p.q.CompletePlanning(t.Context(), p.attempt, 1, p.exit, s.quiet, s.output, mainPathJournalUTC))
	probe := &mainPathPreviewAbsence{db: p.db, attempt: p.attempt, clone: p.clone, dbID: p.op.RuntimeRef, input: p.capture.ProtectedInput}
	if phase != "save" {
		_, err := p.q.SavePrivatePlanningCaptureDisposal(t.Context(), p.attempt, 1, "plan_saved", p.planDigest, mainPathJournalUTC)
		handoffCheck(t, err)
	}
	if phase == "input" || phase == "release" {
		handoffCheck(t, p.q.RetirePrivatePlanningCapture(t.Context(), p.attempt, 1, probe, mainPathJournalUTC))
	}
	if phase == "release" {
		handoffCheck(t, p.q.RetirePlanningArtifact(t.Context(), p.attempt, 1, "input", probe, mainPathJournalUTC))
	}
	s.seed.snapshot = filepath.Join(t.TempDir(), "planning-release.db")
	_, err := p.db.ExecContext(t.Context(), "VACUUM INTO ?", s.seed.snapshot)
	handoffCheck(t, err)
	return &issue174PlanningRelease{s: s, phase: phase}
}

type issue174ReleaseProbe struct {
	*mainPathPreviewAbsence
	calls   int
	refusal error
}

func (v *issue174ReleaseProbe) VerifyPlanningArtifactAbsent(ctx context.Context, kind, ref, id string) error {
	v.calls++
	if v.refusal != nil {
		return v.refusal
	}
	return v.mainPathPreviewAbsence.VerifyPlanningArtifactAbsent(ctx, kind, ref, id)
}
func (v *issue174ReleaseProbe) VerifyReleasedClone(ctx context.Context, c queue.ClonePlan, id string) error {
	v.calls++
	if v.refusal != nil {
		return v.refusal
	}
	return v.mainPathPreviewAbsence.VerifyReleasedClone(ctx, c, id)
}
func (s *issue174PlanningRelease) call(t *testing.T, f *issue174FailureFixture, v *issue174ReleaseProbe) error {
	t.Helper()
	p := s.s.p
	switch s.phase {
	case "save":
		got, err := f.q.SavePrivatePlanningCaptureDisposal(t.Context(), p.attempt, 1, "plan_saved", p.planDigest, issue174Later)
		if err == nil && got != (queue.PlanningCaptureDisposal{JobID: p.attempt.JobID, TaskID: "plan", AttemptNo: 1, Reason: "plan_saved", AuthorityRef: p.planDigest, RequestedAt: issue174Later}) {
			t.Fatal("disposal changed original authority")
		}
		if err != nil && !reflect.DeepEqual(got, queue.PlanningCaptureDisposal{}) {
			t.Fatal("partial disposal on refusal")
		}
		return err
	case "capture":
		return f.q.RetirePrivatePlanningCapture(t.Context(), p.attempt, 1, v, issue174Later)
	case "input":
		return f.q.RetirePlanningArtifact(t.Context(), p.attempt, 1, "input", v, issue174Later)
	case "release":
		return f.q.ReleasePlanningClone(t.Context(), p.attempt, 1, v)
	}
	t.Fatal("unknown retirement phase")
	return nil
}

// Project only the documented field changes onto a complete independent old
// inventory. Every foreign row and every other field must remain byte-identical.
func (s *issue174PlanningRelease) assertControl(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	p := s.s.p
	expected := make(map[string]string, len(before))
	for table, raw := range before {
		expected[table] = raw
	}
	table := "prepare_planning_attempt_artifacts"
	fields := map[string]any{"protected_input_retired_at": issue174Later}
	if s.phase == "capture" {
		fields = map[string]any{"executor_retired_at": issue174Later, "output_retired_at": issue174Later, "stderr_retired_at": issue174Later, "manifest_retired_at": issue174Later}
	}
	if s.phase == "release" {
		table = "prepare_clones"
		fields = map[string]any{"phase": "released"}
	}
	if s.phase == "save" {
		table = "prepare_liquibase_planning_capture_disposals"
		rows := f.namedRows(t, table, mainPathJournalRows(t, f.peer)[table])
		old := f.namedRows(t, table, before[table])
		if len(rows) != len(old)+1 {
			t.Fatal("disposal inserted wrong row count")
		}
		var own map[string]any
		for _, row := range rows {
			if row["job_id"] == p.attempt.JobID {
				own = row
			}
		}
		want := map[string]any{"job_id": p.attempt.JobID, "task_id": "plan", "attempt_no": float64(1), "reason": "plan_saved", "authority_ref": p.planDigest, "requested_at": issue174Later}
		if !reflect.DeepEqual(own, want) {
			t.Fatal("disposal saved wrong fields")
		}
		// Remove the one independently checked addition; all other tables/rows
		// still use the old complete inventory oracle below.
		actual := mainPathJournalRows(t, f.peer)
		for name, raw := range before {
			if name != table && actual[name] != raw {
				t.Fatal("disposal changed foreign history", name)
			}
		}
		for _, row := range old {
			found := false
			for _, now := range rows {
				found = found || reflect.DeepEqual(row, now)
			}
			if !found {
				t.Fatal("disposal rewrote foreign row")
			}
		}
		return
	}
	rows := f.namedRows(t, table, before[table])
	columns, err := f.peer.Query("SELECT * FROM " + table + " LIMIT 0")
	handoffCheck(t, err)
	names, err := columns.Columns()
	handoffCheck(t, err)
	handoffCheck(t, columns.Close())
	var encoded []string
	for _, row := range rows {
		if row["job_id"] == p.attempt.JobID {
			for k, v := range fields {
				row[k] = v
			}
		}
		values := make([]any, len(names))
		for i, name := range names {
			values[i] = row[name]
		}
		data, err := json.Marshal(values)
		handoffCheck(t, err)
		encoded = append(encoded, string(data))
	}
	sort.Strings(encoded)
	expected[table] = strings.Join(encoded, "\n")
	f.unchanged(t, expected)
}

func TestIssue174PlanningReleaseMatrix(t *testing.T) {
	for _, phase := range []string{"save", "capture", "input", "release"} {
		t.Run(phase, func(t *testing.T) {
			s := newIssue174PlanningRelease(t, phase)
			probe := func(f *issue174FailureFixture) *issue174ReleaseProbe {
				return &issue174ReleaseProbe{mainPathPreviewAbsence: &mainPathPreviewAbsence{db: f.peer, attempt: s.s.p.attempt, clone: s.s.p.clone, dbID: s.s.p.op.RuntimeRef, input: s.s.p.capture.ProtectedInput}}
			}
			f, c := s.s.seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			v := probe(f)
			c.record = true
			c.probes = func() int { return v.calls }
			handoffCheck(t, s.call(t, f, v))
			c.record = false
			s.assertControl(t, f, before)
			for index, read := range c.reads {
				for _, stream := range []bool{false, true} {
					t.Run(fmt.Sprintf("read_%02d/stream_%t", index+1, stream), func(t *testing.T) {
						f, c := s.s.seed.copy(t)
						before := mainPathJournalRows(t, f.peer)
						v := probe(f)
						c.record, c.failAt, c.stream = true, index+1, stream
						c.probes = func() int { return v.calls }
						err := s.call(t, f, v)
						c.record = false
						if err == nil || c.hits != 1 || len(c.reads) < index+1 || c.reads[index] != read || v.calls != read.probes {
							t.Fatal("retirement read refusal advanced cleanup", err, c.hits, v.calls)
						}
						f.unchanged(t, before)
					})
				}
			}
			for index, write := range c.writes {
				if write.affected == 0 {
					continue
				}
				t.Run(fmt.Sprintf("statement_%02d", index+1), func(t *testing.T) {
					f, c := s.s.seed.copy(t)
					before := mainPathJournalRows(t, f.peer)
					v := probe(f)
					c.record, c.abortAt = true, index+1
					err := s.call(t, f, v)
					c.record = false
					if err == nil || c.hits != 1 {
						t.Fatal("statement refusal published retirement", err, c.hits)
					}
					f.unchanged(t, before)
				})
			}
			if phase != "save" {
				t.Run("absence-refused", func(t *testing.T) {
					f, _ := s.s.seed.copy(t)
					before := mainPathJournalRows(t, f.peer)
					v := probe(f)
					v.refusal = errors.New("absence unavailable")
					if err := s.call(t, f, v); err == nil || v.calls != 1 {
						t.Fatal("absence refusal granted retirement", err, v.calls)
					}
					f.unchanged(t, before)
				})
			}
		})
	}
}
