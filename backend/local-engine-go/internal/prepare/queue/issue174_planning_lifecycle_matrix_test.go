// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P01–P03/J01/J02/T02: current planning writers on complete normal histories.
// Retention observes the real persisted operation through the existing metadata
// double; no replay decision, fabricated physical absence or dispatcher is added.
type issue174PlanningLifecycleSeed struct {
	*issue174MatrixSeed
	planning      *planningDBFixture
	style, action string
	quiet         int64
}

type issue174PlanningLifecycleResult struct {
	Evidence          int64
	Canonical, Digest string
}

func issue174PlanningLifecycleSteps(style string) []string {
	if style == "retained" {
		return []string{"exit", "retention", "capture", "result", "retained-complete"}
	}
	steps := []string{"exit", "quiescent", "capture", "result", "complete"}
	if style == "plan" {
		return append(steps, "projection")
	}
	return append(steps, "decision")
}

func issue174LifecyclePlanningProjection(p *planningDBFixture) string {
	parts := []string{`{"task_id":"plan","type":"plan","planner_kind":"lb"}`}
	inputKind, input := "image", p.clone.SourceImageID
	for index, change := range p.changes {
		state := fmt.Sprintf("%064d", index+1)
		parts = append(parts, fmt.Sprintf(`{"task_id":"execute-%d","type":"state_execute","input":{"kind":%q,"id":%q},"task_hash":%q,"output_state_id":%q,"cached":false,"changeset_id":%q,"changeset_author":%q,"changeset_path":%q}`, index, inputKind, input, strings.Repeat("4", 64), state, change.ID, change.Author, change.Path))
		inputKind, input = "state", state
	}
	parts = append(parts, fmt.Sprintf(`{"task_id":"prepare-instance","type":"prepare_instance","input":{"kind":"state","id":%q},"instance_mode":"ephemeral"}`, input))
	return "[" + strings.Join(parts, ",") + "]"
}

func (s *issue174PlanningLifecycleSeed) call(t *testing.T, p *planningDBFixture) (issue174PlanningLifecycleResult, error) {
	t.Helper()
	ctx := t.Context()
	var result issue174PlanningLifecycleResult
	var err error
	switch s.action {
	case "exit":
		result.Evidence, err = p.q.ObserveAttemptExit(ctx, p.attempt, 1, p.attempt.ExecutorID, 0, mainPathJournalUTC)
	case "quiescent":
		result.Evidence, err = p.q.RecordPlanningCloneQuiescence(ctx, p.attempt, 1, p.clone.PlannedRuntimeName, p.op.RuntimeRef, mainPathJournalUTC)
	case "retention":
		result.Evidence, err = p.q.RecordPlanningDBRetention(ctx, p.attempt, 1, p.op, p.observe, mainPathJournalUTC)
	case "capture":
		result.Evidence, err = p.q.RecordVerifiedPlanningCapture(ctx, p.attempt, 1, queue.PlanningCaptureProof{StdoutDigest: pgDigest("2"), StderrDigest: pgDigest("3"), StdoutBytes: 100, ManifestRef: p.capture.Manifest}, mainPathJournalUTC)
	case "result":
		result.Digest, err = p.q.SavePlanningResult(ctx, p.attempt.JobID, 1, pgDigest("2"), p.changes, mainPathJournalUTC)
	case "complete":
		err = p.q.CompletePlanning(ctx, p.attempt, 1, p.exit, s.quiet, p.output, mainPathJournalUTC)
	case "retained-complete":
		err = p.q.CompleteRetainedPlanning(ctx, p.attempt, 1, p.exit, p.retained, p.output, mainPathJournalUTC)
	case "projection":
		err = p.q.SavePlanningProjection(ctx, p.attempt.JobID, issue174LifecyclePlanningProjection(p), mainPathJournalUTC)
	case "decision":
		result.Canonical, result.Digest, err = p.q.SavePlanningDecision(ctx, p.attempt.JobID, planningcodec.Decision{Decision: "miss", ReasonCode: "state_missing", Signature: strings.Repeat("7", 64), ResolvedImageID: p.clone.SourceImageID, LiquibaseImageDigest: p.record.ImageManifestDigest}, mainPathJournalUTC)
	default:
		t.Fatal("unknown planning lifecycle action")
	}
	return result, err
}

func newIssue174PlanningLifecycleSeed(t *testing.T, style, action string) *issue174PlanningLifecycleSeed {
	t.Helper()
	p := newPlanningDBFixtureAtExit(t, nil, func(j *queue.JobRecord) {
		j.PlanOnly = style != "retained"
		if style == "explain" {
			j.Purpose = "cache_explain"
		}
	})
	s := &issue174PlanningLifecycleSeed{planning: p, style: style, issue174MatrixSeed: &issue174MatrixSeed{f: &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: p.db, q: p.q}}}}
	reached := false
	for _, step := range issue174PlanningLifecycleSteps(style) {
		s.action = step
		if step == action {
			reached = true
			break
		}
		result, err := s.call(t, p)
		handoffCheck(t, err)
		switch step {
		case "exit":
			p.exit = result.Evidence
			if style != "retained" {
				handoffCheck(t, p.access.RetireOperation(t.Context(), p.op))
			}
		case "quiescent":
			s.quiet = result.Evidence
		case "retention":
			p.retained = result.Evidence
		case "capture":
			p.output = result.Evidence
		case "result":
			p.planDigest = result.Digest
		}
	}
	if !reached {
		t.Fatal("planning action has no normal-history path")
	}
	s.snapshot = filepath.Join(t.TempDir(), "normal-planning-lifecycle.db")
	_, err := p.db.ExecContext(t.Context(), "VACUUM INTO ?", s.snapshot)
	handoffCheck(t, err)
	return s
}

func (s *issue174PlanningLifecycleSeed) copy(t *testing.T) (*planningDBFixture, *issue174FailureFixture, *issue174LifecycleConnector) {
	t.Helper()
	// Reuse only the immutable SQLite-copy/forwarding transport. Session inputs
	// are intentionally absent; this is a normally admitted planning owner.
	f, control := (&issue174LifecycleSeed{issue174MatrixSeed: s.issue174MatrixSeed}).copy(t)
	p := *s.planning
	p.db, p.q, p.observationCalls = f.db, f.q, 0
	return &p, f, control
}

func (s *issue174PlanningLifecycleSeed) assertControl(t *testing.T, p *planningDBFixture, f *issue174FailureFixture, result issue174PlanningLifecycleResult, before map[string]string) {
	t.Helper()
	after := issue174ConsumerInventory(t, f.peer)
	if reflect.DeepEqual(before, after) {
		t.Fatal("planning writer reported success without a durable transition")
	}
	if s.action == "exit" || s.action == "quiescent" || s.action == "retention" || s.action == "capture" {
		if result.Evidence < 1 {
			t.Fatal("planning observation lost its evidence ID")
		}
	}
	var phase, resolution string
	handoffCheck(t, f.peer.QueryRow(`SELECT phase,coalesce(resolution,'') FROM prepare_step_attempts WHERE job_id=? AND task_id='plan' AND attempt_no=1`, p.attempt.JobID).Scan(&phase, &resolution))
	if s.action == "complete" || s.action == "retained-complete" || s.action == "projection" || s.action == "decision" {
		if phase != "closed" || resolution != "planning_result_saved" {
			t.Fatal("completed planning lost exact resolution")
		}
	} else if phase != "observed_stopped" || resolution != "" {
		t.Fatal("planning observation falsely completed the attempt")
	}
	if s.action == "result" || s.action == "complete" || s.action == "retained-complete" || s.action == "projection" || s.action == "decision" {
		plan, found, err := p.q.LoadPlanningResult(t.Context(), p.attempt.JobID)
		handoffCheck(t, err)
		if !found || plan.AttemptNo != p.attempt.AttemptNo || plan.ExecutionDigest != p.attempt.ExecutionDigest || plan.OutputDigest != pgDigest("2") || !reflect.DeepEqual(plan.Changesets, p.changes) || s.action == "result" && plan.PlanDigest != result.Digest {
			t.Fatal("planning result lost complete source or ordered changesets")
		}
	}
	if s.action == "projection" {
		var projection, digest, saved string
		handoffCheck(t, f.peer.QueryRow("SELECT plan_projection_json,plan_projection_digest,plan_projection_saved_at FROM prepare_planning_intents WHERE job_id=?", p.attempt.JobID).Scan(&projection, &digest, &saved))
		if projection != issue174LifecyclePlanningProjection(p) || digest != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(projection))) || saved != mainPathJournalUTC {
			t.Fatal("planning projection lost canonical bytes or first time")
		}
	}
	if s.action == "decision" {
		var canonical, digest string
		handoffCheck(t, f.peer.QueryRow("SELECT cache_decision_json,cache_decision_digest FROM prepare_planning_intents WHERE job_id=?", p.attempt.JobID).Scan(&canonical, &digest))
		decision, err := planningcodec.DecodeDecision(canonical, digest)
		handoffCheck(t, err)
		if canonical != result.Canonical || digest != result.Digest || decision.Decision != "miss" || decision.ReasonCode != "state_missing" || decision.ResolvedImageID != p.clone.SourceImageID || decision.LiquibaseImageDigest != p.record.ImageManifestDigest {
			t.Fatal("cache decision lost pinned source or canonical bytes")
		}
	}
	for table, raw := range before {
		if table == "sqlite_sequence" {
			continue
		}
		newRows := f.namedRows(t, table, after[table])
		for _, prior := range f.namedRows(t, table, raw) {
			if prior["job_id"] != "main-path-job" && prior["session_id"] != "main-path-session" && prior["clone_id"] != "main-path-clone" {
				continue
			}
			preserved := false
			for _, row := range newRows {
				if reflect.DeepEqual(row, prior) {
					preserved = true
				}
			}
			if !preserved {
				t.Fatal("planning transition changed another owner's complete history", table)
			}
		}
	}
	for _, row := range f.namedRows(t, "prepare_attempt_evidence", after["prepare_attempt_evidence"]) {
		if row["job_id"] != p.attempt.JobID || row["task_id"] != "plan" {
			continue
		}
		facts := row["facts_json"].(string)
		if row["facts_digest"] != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(facts))) {
			t.Fatal("planning evidence checksum differs")
		}
		var scope struct {
			Clone     string `json:"clone_id"`
			Execution string `json:"execution_digest"`
		}
		handoffCheck(t, json.Unmarshal([]byte(facts), &scope))
		if scope.Clone != p.clone.ID || scope.Execution != p.attempt.ExecutionDigest {
			t.Fatal("planning evidence belongs to another source")
		}
	}
}

func TestIssue174PlanningLifecycleControls(t *testing.T) {
	for _, style := range []string{"plan", "explain", "retained"} {
		for _, action := range issue174PlanningLifecycleSteps(style) {
			t.Run(style+"/"+action, func(t *testing.T) {
				seed := newIssue174PlanningLifecycleSeed(t, style, action)
				p, f, c := seed.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				c.probes = func() int { return p.observationCalls }
				c.record = true
				result, err := seed.call(t, p)
				c.record = false
				handoffCheck(t, err)
				seed.assertControl(t, p, f, result, before)
			})
		}
	}
}

func TestIssue174PlanningLifecycleReadAndStatementRefusal(t *testing.T) {
	for _, style := range []string{"plan", "explain", "retained"} {
		for _, action := range issue174PlanningLifecycleSteps(style) {
			t.Run(style+"/"+action, func(t *testing.T) {
				seed := newIssue174PlanningLifecycleSeed(t, style, action)
				positive, f, c := seed.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				c.probes = func() int { return positive.observationCalls }
				c.record = true
				result, err := seed.call(t, positive)
				c.record = false
				handoffCheck(t, err)
				seed.assertControl(t, positive, f, result, before)
				for index, read := range c.reads {
					for _, mode := range []string{"query", "stream"} {
						t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
							p, f, refused := seed.copy(t)
							before := issue174ConsumerInventory(t, f.peer)
							refused.probes = func() int { return p.observationCalls }
							refused.record, refused.failAt, refused.stream = true, index+1, mode == "stream"
							got, err := seed.call(t, p)
							refused.record = false
							if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || !reflect.DeepEqual(got, issue174PlanningLifecycleResult{}) {
								t.Fatal("unreadable planning authority succeeded or escaped partial proof", err, refused.hits)
							}
							if p.observationCalls != read.probes {
								t.Fatal("planning read refusal repeated or advanced an observation")
							}
							issue174ConsumerUnchanged(t, f.peer, before)
						})
					}
				}
				for index, write := range c.writes {
					t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
						p, f, refused := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						refused.record, refused.readonlyAt = true, index+1
						got, err := seed.call(t, p)
						refused.record = false
						var coded interface{ Code() int }
						if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query || !reflect.DeepEqual(got, issue174PlanningLifecycleResult{}) {
							t.Fatal("READONLY planning refusal missed its reached statement or returned partial proof", err, refused.nativeError)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					})
				}
			})
		}
	}
}
