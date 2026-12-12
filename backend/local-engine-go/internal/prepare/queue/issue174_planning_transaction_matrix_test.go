// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P02/J02 use actual stopped planning histories for capture, canonical plan,
// ordinary completion and evidence lookup. Every refusal starts at the same
// reached boundary as its positive control and preserves the full inventory.
type issue174PlanningMatrix struct {
	p             *planningDBFixture
	seed          *issue174MatrixSeed
	quiet, output int64
}

func newIssue174PlanningMatrix(t *testing.T, phase string) *issue174PlanningMatrix {
	t.Helper()
	p := newPlanningDBFixture(t, 0)
	handoffCheck(t, p.access.RetireOperation(t.Context(), p.op))
	s := &issue174PlanningMatrix{p: p, seed: &issue174MatrixSeed{kind: "planning", phase: phase}}
	var err error
	if phase != "quiescence" {
		s.quiet, err = p.q.RecordPlanningCloneQuiescence(t.Context(), p.attempt, 1, p.clone.PlannedRuntimeName, p.op.RuntimeRef, mainPathJournalUTC)
		handoffCheck(t, err)
	}
	if phase == "save" || phase == "complete" || phase == "output-read" {
		s.output, err = p.q.RecordVerifiedPlanningCapture(t.Context(), p.attempt, 1, s.proof(), mainPathJournalUTC)
		handoffCheck(t, err)
	}
	if phase == "complete" {
		p.planDigest, err = p.q.SavePlanningResult(t.Context(), p.attempt.JobID, 1, pgDigest("2"), p.changes, mainPathJournalUTC)
		handoffCheck(t, err)
	}
	session, found, err := p.q.ReadLiquibaseSession(t.Context(), "main-path-session")
	handoffCheck(t, err)
	if !found {
		t.Fatal("foreign control session missing")
	}
	f := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, p.db, p.q, session)}
	s.seed.f = f
	s.seed.snapshot = filepath.Join(t.TempDir(), "planning-history.db")
	_, err = p.db.ExecContext(t.Context(), "VACUUM INTO ?", s.seed.snapshot)
	handoffCheck(t, err)
	return s
}

func (s *issue174PlanningMatrix) proof() queue.PlanningCaptureProof {
	return queue.PlanningCaptureProof{StdoutDigest: pgDigest("2"), StderrDigest: pgDigest("3"), StdoutBytes: 100, ManifestRef: s.p.capture.Manifest}
}

func (s *issue174PlanningMatrix) call(t *testing.T, f *issue174FailureFixture) error {
	t.Helper()
	p, q := s.p, f.q
	switch s.seed.phase {
	case "quiescence":
		id, err := q.RecordPlanningCloneQuiescence(t.Context(), p.attempt, 1, p.clone.PlannedRuntimeName, p.op.RuntimeRef, mainPathJournalUTC)
		if err == nil && id <= 0 {
			t.Fatal("quiescence returned no evidence")
		}
		return err
	case "output":
		id, err := q.RecordVerifiedPlanningCapture(t.Context(), p.attempt, 1, s.proof(), mainPathJournalUTC)
		if err == nil && id <= 0 {
			t.Fatal("capture returned no evidence")
		}
		return err
	case "save":
		digest, err := q.SavePlanningResult(t.Context(), p.attempt.JobID, 1, pgDigest("2"), p.changes, mainPathJournalUTC)
		if err == nil && digest == "" {
			t.Fatal("save returned no plan")
		}
		return err
	case "complete":
		return q.CompletePlanning(t.Context(), p.attempt, 1, p.exit, s.quiet, s.output, mainPathJournalUTC)
	case "output-read":
		id, err := q.ReadPlanningOutputEvidence(t.Context(), p.attempt, 1, pgDigest("2"))
		if err == nil && id != s.output {
			t.Fatal("lookup changed output authority")
		}
		return err
	}
	t.Fatal("unknown planning phase")
	return nil
}

func (s *issue174PlanningMatrix) assertControl(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	allowed := map[string]bool{}
	switch s.seed.phase {
	case "quiescence":
		allowed["prepare_clones"], allowed["prepare_attempt_evidence"] = true, true
	case "output":
		allowed["prepare_planning_attempt_artifacts"], allowed["prepare_attempt_evidence"] = true, true
	case "save":
		allowed["prepare_planning_intents"], allowed["prepare_planning_changesets"] = true, true
	case "complete":
		for _, table := range []string{"prepare_attempt_decisions", "prepare_decision_evidence", "prepare_step_attempts", "prepare_tasks"} {
			allowed[table] = true
		}
	}
	after := mainPathJournalRows(t, f.peer)
	for table, raw := range before {
		if !allowed[table] && after[table] != raw {
			t.Fatal("planning writer changed unrelated history", table)
		}
	}
	if s.seed.phase == "quiescence" {
		var phase string
		var exact int
		handoffCheck(t, f.peer.QueryRow("SELECT phase FROM prepare_clones WHERE clone_id=?", s.p.clone.ID).Scan(&phase))
		handoffCheck(t, f.peer.QueryRow(`SELECT count(*) FROM prepare_attempt_evidence WHERE job_id=? AND task_id='plan' AND attempt_no=? AND kind='db_quiescence' AND json_extract(facts_json,'$.observation.runtime_absent')=1 AND json_extract(facts_json,'$.observation.runtime_name')=? AND json_extract(facts_json,'$.observation.runtime_id')=?`, s.p.attempt.JobID, s.p.attempt.AttemptNo, s.p.clone.PlannedRuntimeName, s.p.op.RuntimeRef).Scan(&exact))
		if phase != "quiescent" || exact != 1 {
			t.Fatal("quiescence lost exact runtime proof")
		}
	}
	if s.seed.phase == "output" {
		var digest, at string
		var bytes int64
		handoffCheck(t, f.peer.QueryRow("SELECT output_digest,output_bytes,output_complete_at FROM prepare_planning_attempt_artifacts WHERE job_id=? AND task_id='plan' AND attempt_no=?", s.p.attempt.JobID, s.p.attempt.AttemptNo).Scan(&digest, &bytes, &at))
		if digest != s.proof().StdoutDigest || bytes != s.proof().StdoutBytes || at != mainPathJournalUTC {
			t.Fatal("capture lost exact output milestone")
		}
	}
	if s.seed.phase == "save" || s.seed.phase == "complete" {
		plan, found, err := f.q.LoadPlanningResult(t.Context(), s.p.attempt.JobID)
		handoffCheck(t, err)
		if !found || plan.OutputDigest != pgDigest("2") || plan.ExecutionDigest != s.p.attempt.ExecutionDigest || !reflect.DeepEqual(plan.Changesets, s.p.changes) {
			t.Fatal("planning writer changed canonical plan")
		}
	}
	if s.seed.phase == "complete" {
		var phase, resolution, status string
		handoffCheck(t, f.peer.QueryRow("SELECT a.phase,a.resolution,t.status FROM prepare_step_attempts a JOIN prepare_tasks t USING(job_id,task_id) WHERE a.job_id=? AND a.task_id='plan'", s.p.attempt.JobID).Scan(&phase, &resolution, &status))
		if phase != "closed" || resolution != "planning_result_saved" || status != "succeeded" {
			t.Fatal("completion did not close exact planner")
		}
	}
}

func TestIssue174PlanningTransactionMatrix(t *testing.T) {
	for _, phase := range []string{"quiescence", "output", "save", "complete", "output-read"} {
		t.Run(phase, func(t *testing.T) {
			s := newIssue174PlanningMatrix(t, phase)
			f, c := s.seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			c.record = true
			handoffCheck(t, s.call(t, f))
			c.record = false
			s.assertControl(t, f, before)
			for index, read := range c.reads {
				for _, stream := range []bool{false, true} {
					t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
						f, refused := s.seed.copy(t)
						before := mainPathJournalRows(t, f.peer)
						refused.record, refused.failAt, refused.stream = true, index+1, stream
						err := s.call(t, f)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read {
							t.Fatal("planning read refusal missed reached authority", err)
						}
						f.unchanged(t, before)
					})
				}
			}
			for index, write := range c.writes {
				if write.affected == 0 {
					continue
				}
				t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
					f, refused := s.seed.copy(t)
					before := mainPathJournalRows(t, f.peer)
					refused.record, refused.abortAt = true, index+1
					err := s.call(t, f)
					refused.record = false
					if err == nil || refused.hits != 1 || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
						t.Fatal("planning ABORT missed reached statement", err)
					}
					f.unchanged(t, before)
				})
			}
		})
	}
}
