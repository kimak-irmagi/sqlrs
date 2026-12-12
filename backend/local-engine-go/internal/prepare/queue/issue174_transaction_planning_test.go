// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T/P/J: create completed plan-only and explanation histories through their
// actual writers. The other job's live session remains untouched. These are
// metadata controls, not proof that a physical runtime disappeared.
func newIssue174MatrixPlanning(t *testing.T, kind string) *issue174FailureFixture {
	t.Helper()
	p := newPlanningDBFixture(t, 0, func(j *queue.JobRecord) {
		j.PlanOnly = true
		if kind == "explain" {
			j.Purpose = "cache_explain"
		}
	})
	handoffCheck(t, p.access.RetireOperation(t.Context(), p.op))
	quiet, err := p.q.RecordPlanningCloneQuiescence(t.Context(), p.attempt, 1, p.clone.PlannedRuntimeName, p.op.RuntimeRef, mainPathJournalUTC)
	handoffCheck(t, err)
	output, err := p.q.RecordVerifiedPlanningCapture(t.Context(), p.attempt, 1, queue.PlanningCaptureProof{StdoutDigest: pgDigest("2"), StderrDigest: pgDigest("3"), StdoutBytes: 100, ManifestRef: p.capture.Manifest}, mainPathJournalUTC)
	handoffCheck(t, err)
	p.planDigest, err = p.q.SavePlanningResult(t.Context(), p.attempt.JobID, 1, pgDigest("2"), p.changes, mainPathJournalUTC)
	handoffCheck(t, err)
	handoffCheck(t, p.q.CompletePlanning(t.Context(), p.attempt, 1, p.exit, quiet, output, mainPathJournalUTC))
	probe := p.retireCapture(t)
	handoffCheck(t, p.q.ReleasePlanningClone(t.Context(), p.attempt, 1, probe))
	outcome := finalizationcodec.Outcome{}
	if kind == "plan" {
		// The public projection has a canonical ordered shape and exact saved
		// changesets; invented execution/status/credential fields are absent.
		parts := []string{`{"task_id":"plan","type":"plan","planner_kind":"lb"}`}
		inputKind, inputID := "image", p.clone.SourceImageID
		for index, change := range p.changes {
			state := fmt.Sprintf("%064d", index+1)
			parts = append(parts, fmt.Sprintf(`{"task_id":"execute-%d","type":"state_execute","input":{"kind":%q,"id":%q},"task_hash":%q,"output_state_id":%q,"cached":false,"changeset_id":%q,"changeset_author":%q,"changeset_path":%q}`, index, inputKind, inputID, strings.Repeat("4", 64), state, change.ID, change.Author, change.Path))
			inputKind, inputID = "state", state
		}
		parts = append(parts, fmt.Sprintf(`{"task_id":"prepare-instance","type":"prepare_instance","input":{"kind":"state","id":%q},"instance_mode":"ephemeral"}`, inputID))
		projection := "[" + strings.Join(parts, ",") + "]"
		handoffCheck(t, p.q.SavePlanningProjection(t.Context(), p.attempt.JobID, projection, mainPathJournalUTC))
		digest := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(projection)))
		outcome = finalizationcodec.Outcome{Kind: finalizationcodec.PlanSuccess, EventProfile: finalizationcodec.Status, Plan: &finalizationcodec.PlanReference{PlanDigest: p.planDigest, ProjectionDigest: digest}}
	} else {
		_, digest, err := p.q.SavePlanningDecision(t.Context(), p.attempt.JobID, planningcodec.Decision{Decision: "miss", ReasonCode: "state_missing", Signature: strings.Repeat("7", 64), ResolvedImageID: p.clone.SourceImageID, LiquibaseImageDigest: p.record.ImageManifestDigest}, mainPathJournalUTC)
		handoffCheck(t, err)
		outcome = finalizationcodec.Outcome{Kind: finalizationcodec.CacheExplainSuccess, EventProfile: finalizationcodec.Result, Explanation: &finalizationcodec.ExplanationReference{PlanDigest: p.planDigest, DecisionDigest: digest}}
	}
	canonical, digest, err := finalizationcodec.Encode(outcome)
	handoffCheck(t, err)
	var file string
	handoffCheck(t, p.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	return &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: p.db, peer: peer, q: p.q}, intent: queue.FinalizationSnapshot{JobID: p.attempt.JobID, Outcome: outcome, CanonicalJSON: canonical, Digest: digest, CreatedAt: mainPathJournalUTC}}
}
