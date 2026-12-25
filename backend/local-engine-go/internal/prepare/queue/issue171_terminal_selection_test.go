package queue_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

type issue171CacheDisposalWriter interface {
	SaveLiquibaseSessionCacheDisposal(context.Context, queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, string) error
}

// B07 begins with genuine saved planning/transfer and an independent normal
// publication. Failure cannot release the exact selection before all owners,
// projections and terminal facts are complete. Native observations are doubles.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func TestIssue171B07TerminalSelectionRelease(t *testing.T) {
	for _, variant := range []string{"incomplete-retirement", "missing-projection-proof", "failure-control"} {
		t.Run(variant, func(t *testing.T) {
			f := issue171SelectedFailureFixture(t)
			before := mainPathJournalRows(t, f.peer)
			if variant == "incomplete-retirement" {
				if err := f.q.CommitFinalization(t.Context(), f.intent, issue174Later, "2026-12-15T00:00:00Z"); err == nil {
					t.Fatal("terminal release preceded owner retirement")
				}
				if !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
					t.Fatal("refused terminal release changed owner history")
				}
				return
			}
			f.physical(t)
			probe := &issue174Absence{f: f.issue174DisposalFixture}
			handoffCheck(t, f.q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, probe, issue174Later))
			if variant == "missing-projection-proof" {
				before := mainPathJournalRows(t, f.peer)
				if err := f.q.CommitFinalization(t.Context(), f.intent, issue174Later, "2026-12-15T00:00:00Z"); err == nil {
					t.Fatal("terminal release invented projection absence")
				}
				if !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
					t.Fatal("missing projection proof changed terminal history")
				}
				return
			}
			confirmed, err := f.q.ConfirmProjectionsRemoved(t.Context(), f.intent, &issue174MatrixProjections{f: f}, issue174Later)
			handoffCheck(t, err)
			handoffCheck(t, f.q.CommitFinalization(t.Context(), confirmed, issue174Later, "2026-12-15T00:00:00Z"))
			selection, found, err := f.q.LoadLiquibaseCacheTarget(t.Context(), f.session.JobID, f.invocation.Attempt.TaskID, 1)
			handoffCheck(t, err)
			if !found || selection.TransferredAt != nil || selection.ReleasedAt == nil || *selection.ReleasedAt != issue174Later || selection.ReleaseOutcomeDigest == nil || *selection.ReleaseOutcomeDigest != f.intent.Digest {
				t.Fatal("terminal commit lost literal selection release")
			}
			var count int
			handoffCheck(t, f.peer.QueryRow(`SELECT count(*) FROM prepare_jobs WHERE job_id=? AND status='failed' AND finished_at=?`, f.session.JobID, issue174Later).Scan(&count))
			if count != 1 {
				t.Fatal("selection release separated from terminal job")
			}
			before = mainPathJournalRows(t, f.peer)
			handoffCheck(t, f.q.CommitFinalization(t.Context(), confirmed, "2026-12-16T00:00:00Z", "2026-12-17T00:00:00Z"))
			if !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
				t.Fatal("retry changed original terminal/release time")
			}
		})
	}
}

// Shared test construction keeps the selected-failure scenario unchanged while
// admitting the same real cache owner to the separately approved transfer cases.
func issue171SelectedFailureFixture(t *testing.T) *issue174FailureFixture {
	t.Helper()
	f, _ := issue171CacheOwnerFixture(t)
	intent, err := f.q.SelectLiquibaseJobFailure(t.Context(), f.session.JobID, handoffFailure(), issue174Later)
	handoffCheck(t, err)
	f.intent = intent
	return f
}

func issue171CacheOwnerFixture(t *testing.T) (*issue174FailureFixture, string) {
	t.Helper()
	return issue171CacheOwnerPlanFixture(t, false)
}

// The final variant has a genuine one-step saved plan, rather than deleting
// suffix rows from an admitted multi-step job to manufacture final authority.
func issue171CacheOwnerPlanFixture(t *testing.T, final bool) (*issue174FailureFixture, string) {
	t.Helper()
	p := newPlanningDBFixture(t, 0)
	if final {
		p.changes = p.changes[:1]
	}
	p.complete(t)
	p.retireCapture(t)
	states := []string{strings.Repeat("2", 64), strings.Repeat("3", 64), strings.Repeat("4", 64)}
	if final {
		states = states[:1]
	}
	var launch queue.LiquibaseSessionLaunch
	if final {
		launch = issue171FinalFirstLaunch(t, p, states[0])
	} else {
		launch = p.firstLaunchWithStates(t, states)
	}
	q, db := p.q, p.db
	session, err := q.TransferPlanningDBToFirstSession(t.Context(), launch)
	handoffCheck(t, err)
	handoffCheck(t, q.RequestLiquibaseSessionRunnerCreate(t.Context(), session))
	session.RunnerID = strings.Repeat("c", 64)
	handoffCheck(t, q.AttachLiquibaseSessionRunner(t.Context(), session, session.RunnerID))
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStart(t.Context(), session))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerRunning(t.Context(), session))
	session.RunnerPhase = "running"
	_, err = q.RecordLiquibaseSessionReadiness(t.Context(), session, mainPathJournalReady{db: db, want: session}, mainPathJournalUTC)
	handoffCheck(t, err)
	invocation := mainPathNextInvocation(t, q, session, launch.ExecutionDigest, "one", "issue171-release-child")
	handoffCheck(t, q.RequestLiquibaseSessionExec(t.Context(), session, invocation, mainPathJournalUTC))
	// The independently admitted donor publishes the exact same immutable target
	// while the original invocation is outstanding. No succeeded result is forged.
	donor, found, err := q.ReadLiquibaseSession(t.Context(), "main-path-session")
	handoffCheck(t, err)
	if !found {
		t.Fatal("independent donor missing")
	}
	child := mainPathNextInvocation(t, q, donor, launch.ExecutionDigest, "execute", "issue171-release-donor")
	handoffCheck(t, q.RequestLiquibaseSessionExec(t.Context(), donor, child, mainPathJournalUTC))
	complete, err := q.CompleteLiquibaseSessionInvocation(t.Context(), donor, child, queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: "sha256:" + strings.Repeat("e", 64), ManifestBytes: 500}, mainPathJournalUTC)
	handoffCheck(t, err)
	quiet, err := q.RecordLiquibaseSessionDBStopped(t.Context(), donor, child, "sqlrs-db-main-path", strings.Repeat("d", 64), mainPathJournalUTC)
	handoffCheck(t, err)
	job, found, err := q.GetJob(t.Context(), donor.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("donor job missing")
	}
	dir := filepath.Join(t.TempDir(), states[0])
	handoffCheck(t, os.MkdirAll(dir, 0700))
	handoffCheck(t, os.WriteFile(statefs.PublishedMarkerPath(dir, "copy"), []byte("ok"), 0600))
	handoffCheck(t, q.PublishLiquibaseSessionState(t.Context(), donor, child, store.StateCreate{StateID: states[0], StateFingerprint: states[0], ImageID: job.ResolvedImageID, PrepareKind: "lb", CreatedAt: mainPathJournalUTC, LineageRef: job.LineageRef, IdentityDigest: job.IdentityDigest, LiquibaseExecutionFingerprint: donor.ExecutionFingerprint}, dir, "copy", complete, quiet, mainPathJournalUTC))
	_, err = q.CompleteLiquibaseSessionInvocation(t.Context(), session, invocation, queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: "sha256:" + strings.Repeat("e", 64), ManifestBytes: 500}, mainPathJournalUTC)
	handoffCheck(t, err)
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStop(t.Context(), session))
	handoffCheck(t, q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), session))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerStopped(t.Context(), session))
	session.RunnerPhase = "stopped"
	_, err = q.SelectLiquibaseCacheTarget(t.Context(), session, invocation, states[0], dir, "copy", mainPathJournalUTC)
	handoffCheck(t, err)
	writer, ok := any(q).(issue171CacheDisposalWriter)
	if !ok {
		t.Fatal("typed cache disposal admission is absent")
	}
	handoffCheck(t, writer.SaveLiquibaseSessionCacheDisposal(t.Context(), session, invocation, mainPathJournalUTC))
	f := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, db, q, session), invocation: invocation, retireOperation: func(t *testing.T) { t.Helper(); handoffCheck(t, p.access.RetireOperation(t.Context(), p.op)) }}
	return f, dir
}
