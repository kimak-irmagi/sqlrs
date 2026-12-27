package queue_test

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// RF01 reads final transfer, a genuinely progressed successor and a legally
// cancelled release. Every transition uses production writers with intact SQL
// guards. Observation doubles qualify metadata only, not native absence.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func issue171TestAdditionalHistories(t *testing.T) {
	for _, variant := range []string{"lawful-transferred-final", "successor-progressed", "lawful-terminal-cancelled-release"} {
		t.Run(variant, func(t *testing.T) {
			f, dir := issue171CacheOwnerPlanFixture(t, variant == "lawful-transferred-final")
			var replacement *queue.LiquibaseSessionLaunch
			if variant == "successor-progressed" {
				next := issue171SuffixLaunch(t, f)
				replacement = &next
			}
			if variant == "lawful-terminal-cancelled-release" {
				_, err := f.q.RequestJobCancellation(t.Context(), f.session.JobID, issue174Later)
				handoffCheck(t, err)
				handoffCheck(t, f.q.RequestLiquibaseSessionCancellation(t.Context(), f.session, f.invocation, issue174Later))
				handoffCheck(t, f.q.SaveLiquibaseSessionCancellationDisposal(t.Context(), f.session, f.invocation, issue174Later))
			}
			f.retireOperation(t)
			probe := &issue174Absence{f: f.issue174DisposalFixture}
			handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC))
			handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, mainPathJournalUTC))
			var intent queue.FinalizationSnapshot
			if variant == "lawful-terminal-cancelled-release" {
				handoffCheck(t, f.q.DiscardCancelledLiquibaseSession(t.Context(), f.session, f.invocation, probe, issue174Later))
				var err error
				intent, err = f.q.BeginFinalization(t.Context(), f.session.JobID, finalizationcodec.Outcome{Kind: finalizationcodec.Cancelled, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "cancelled", Message: "job cancelled"}}, issue174Later)
				handoffCheck(t, err)
				f.intent = intent
				confirmed, err := f.q.ConfirmProjectionsRemoved(t.Context(), intent, &issue174MatrixProjections{f: f}, issue174Later)
				handoffCheck(t, err)
				handoffCheck(t, f.q.CommitFinalization(t.Context(), confirmed, issue174Later, "2026-12-15T00:00:00Z"))
			} else {
				handoffCheck(t, f.q.CommitLiquibaseSessionCacheSupersession(t.Context(), f.session, f.invocation, strings.Repeat("2", 64), replacement, dir, "copy", probe, issue174Later))
			}
			h, found, err := f.q.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
			handoffCheck(t, err)
			if !found {
				t.Fatal("lawful history missing")
			}
			if variant == "lawful-terminal-cancelled-release" {
				issue171AssertOriginalHistoryDB(t, h, "running")
				if h.Release == nil || h.Release.Digest != intent.Digest || h.Release.CanonicalJSON != intent.CanonicalJSON || h.Selection.ReleaseOutcomeDigest == nil || *h.Selection.ReleaseOutcomeDigest != intent.Digest || h.Selection.ReleasedAt == nil || *h.Selection.ReleasedAt != issue174Later || h.Selection.TransferredAt != nil || h.SuccessorSession != nil {
					t.Fatal("cancelled release changed original outcome/disposition")
				}
			} else {
				issue171AssertOriginalHistory(t, h)
				if h.Selection.TransferredAt == nil || *h.Selection.TransferredAt != issue174Later || h.Release != nil || h.Selection.ReleasedAt != nil {
					t.Fatal("transfer invented terminal release")
				}
				if replacement == nil && (h.SuccessorSession != nil || h.SuccessorClone != nil || h.Selection.SuccessorSessionID != nil) {
					t.Fatal("final transfer invented a successor")
				}
			}
			if replacement != nil {
				issue171ProgressSuccessor(t, f, *replacement)
				progressed, found, err := f.q.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
				handoffCheck(t, err)
				if !found || progressed.SuccessorSession == nil || progressed.SuccessorSession.CursorKind != "state" || progressed.SuccessorSession.CursorID != strings.Repeat("3", 64) || progressed.SuccessorSession.CursorPosition != 3 || progressed.SuccessorSession.RunnerPhase != "running" || progressed.SuccessorSession.DBPhase != "stopped" || progressed.SuccessorClone == nil || progressed.SuccessorClone.Phase != "quiescent" || progressed.SuccessorClone.DBRuntimeID != strings.Repeat("9", 64) {
					t.Fatal("history rejected/lost real successor progress")
				}
				h.SuccessorSession, h.SuccessorClone = progressed.SuccessorSession, progressed.SuccessorClone
				if !reflect.DeepEqual(h, progressed) {
					t.Fatal("successor progress changed original retained authority")
				}
			}
			before := mainPathJournalRows(t, f.peer)
			calls := probe.calls
			probe.err = errors.New("discharged original must not be re-probed")
			if variant != "lawful-terminal-cancelled-release" {
				handoffCheck(t, f.q.CommitLiquibaseSessionCacheSupersession(t.Context(), f.session, f.invocation, strings.Repeat("2", 64), replacement, dir, "copy", probe, "2026-12-16T00:00:00Z"))
			}
			if err := f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, issue174Later); err == nil || probe.calls != calls {
				t.Fatal("historical read reactivated cleanup")
			}
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			for reopen := 0; reopen < 2; reopen++ {
				peer, err := sql.Open("sqlite", file)
				handoffCheck(t, err)
				q, err := queue.New(peer)
				handoffCheck(t, err)
				observed, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
				handoffCheck(t, err)
				handoffCheck(t, peer.Close())
				if !found || !reflect.DeepEqual(h, observed) || !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
					t.Fatal("reopen/retry rewrote retained history")
				}
			}
		})
	}
}

// A successor really starts, completes and publishes its next task through the
// current journal APIs. A changed phase observation alone is not progress.
func issue171ProgressSuccessor(t *testing.T, f *issue174FailureFixture, launch queue.LiquibaseSessionLaunch) {
	t.Helper()
	q, s := f.q, launch.Session
	running := "running"
	handoffCheck(t, q.UpdateTask(t.Context(), s.JobID, "two", queue.TaskUpdate{Status: &running}))
	handoffCheck(t, q.ActivateLiquibaseSessionClone(t.Context(), s, launch.Clone.PlannedRuntimeName, strings.Repeat("9", 64)))
	handoffCheck(t, q.RequestLiquibaseSessionRunnerCreate(t.Context(), s))
	s.RunnerID = strings.Repeat("f", 64)
	handoffCheck(t, q.AttachLiquibaseSessionRunner(t.Context(), s, s.RunnerID))
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStart(t.Context(), s))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerRunning(t.Context(), s))
	s.RunnerPhase = "running"
	_, err := q.RecordLiquibaseSessionReadiness(t.Context(), s, mainPathJournalReady{db: f.db, want: s}, issue174Later)
	handoffCheck(t, err)
	i := mainPathNextInvocation(t, q, s, launch.ExecutionDigest, "two", "issue171-successor-child")
	handoffCheck(t, q.RequestLiquibaseSessionExec(t.Context(), s, i, issue174Later))
	complete, err := q.CompleteLiquibaseSessionInvocation(t.Context(), s, i, queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: pgDigest("e"), ManifestBytes: 500}, issue174Later)
	handoffCheck(t, err)
	quiet, err := q.RecordLiquibaseSessionDBStopped(t.Context(), s, i, launch.Clone.PlannedRuntimeName, strings.Repeat("9", 64), issue174Later)
	handoffCheck(t, err)
	job, found, err := q.GetJob(t.Context(), s.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("successor job missing")
	}
	target, parent := strings.Repeat("3", 64), strings.Repeat("2", 64)
	dir := filepath.Join(t.TempDir(), target)
	handoffCheck(t, os.MkdirAll(dir, 0700))
	handoffCheck(t, os.WriteFile(statefs.PublishedMarkerPath(dir, "copy"), []byte("ok"), 0600))
	handoffCheck(t, q.PublishLiquibaseSessionState(t.Context(), s, i, store.StateCreate{StateID: target, StateFingerprint: target, ParentStateID: &parent, ImageID: job.ResolvedImageID, PrepareKind: "lb", CreatedAt: issue174Later, LineageRef: job.LineageRef, IdentityDigest: job.IdentityDigest, LiquibaseExecutionFingerprint: s.ExecutionFingerprint}, dir, "copy", complete, quiet, issue174Later))
}
