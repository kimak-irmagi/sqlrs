// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T01/T02: accepted cancellation, acknowledged stop, private retirement and
// logical discard all precede final selection. No synthetic terminal rows or
// disabled guards supply this history; absence probes qualify metadata only.
func newIssue174MatrixCancelled(t *testing.T, phase string) *issue174MatrixSeed {
	t.Helper()
	db, q, s, execution := mainPathSessionJournal(t)
	i, err := q.PlanLiquibaseSessionInvocation(t.Context(), s, "execute", execution, mainPathInvocationPlan("matrix-cancel"))
	handoffCheck(t, err)
	_, err = q.RequestJobCancellation(t.Context(), s.JobID, mainPathJournalUTC)
	handoffCheck(t, err)
	handoffCheck(t, q.RequestLiquibaseSessionCancellation(t.Context(), s, i, mainPathJournalUTC))
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStop(t.Context(), s))
	handoffCheck(t, q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), s))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerStopped(t.Context(), s))
	s.RunnerPhase = "stopped"
	f := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, db, q, s), invocation: i}
	handoffCheck(t, q.SaveLiquibaseSessionCancellationDisposal(t.Context(), s, i, mainPathJournalUTC))
	v := &issue174Absence{f: f.issue174DisposalFixture}
	handoffCheck(t, q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), s, v, mainPathJournalUTC))
	handoffCheck(t, q.RetireLiquibaseSessionPrivateCapture(t.Context(), s, v, mainPathJournalUTC))
	handoffCheck(t, q.DiscardCancelledLiquibaseSession(t.Context(), s, i, v, mainPathJournalUTC))
	outcome := finalizationcodec.Outcome{Kind: finalizationcodec.Cancelled, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "cancelled", Message: "job cancelled"}}
	canonical, digest, err := finalizationcodec.Encode(outcome)
	handoffCheck(t, err)
	f.intent = queue.FinalizationSnapshot{JobID: s.JobID, Outcome: outcome, CanonicalJSON: canonical, Digest: digest, CreatedAt: mainPathJournalUTC}
	if phase != "begin" {
		f.intent, err = q.BeginFinalization(t.Context(), s.JobID, outcome, mainPathJournalUTC)
		handoffCheck(t, err)
	}
	if phase == "commit" {
		f.intent, err = q.ConfirmProjectionsRemoved(t.Context(), f.intent, &issue174MatrixProjections{f: f}, mainPathJournalUTC)
		handoffCheck(t, err)
	}
	file := filepath.Join(t.TempDir(), "cancelled-history.db")
	_, err = db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: f, snapshot: file, kind: "cancelled", phase: phase}
}

func TestIssue174CancelledTransactionMatrix(t *testing.T) {
	for _, phase := range []string{"begin", "confirm", "commit"} {
		t.Run(phase, func(t *testing.T) {
			seed := newIssue174MatrixCancelled(t, phase)
			f, c := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			c.record = true
			handoffCheck(t, seed.call(t, f, c))
			c.record = false
			seed.assertControl(t, f, before)
			for index, read := range c.reads {
				for _, stream := range []bool{false, true} {
					t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
						f, refused := seed.copy(t)
						before := mainPathJournalRows(t, f.peer)
						refused.record, refused.failAt, refused.stream = true, index+1, stream
						err := seed.call(t, f, refused)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || refused.probes() != read.probes {
							t.Fatal("cancelled authority read refusal advanced", err)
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
					f, refused := seed.copy(t)
					before := mainPathJournalRows(t, f.peer)
					refused.record, refused.abortAt = true, index+1
					err := seed.call(t, f, refused)
					refused.record = false
					if err == nil || refused.hits != 1 || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
						t.Fatal("cancelled ABORT missed its reached boundary", err)
					}
					f.unchanged(t, before)
				})
			}
		})
	}
}
