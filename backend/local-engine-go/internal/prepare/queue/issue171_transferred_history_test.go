package queue_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

type issue171HandoffWriter interface {
	CommitLiquibaseSessionCacheSupersession(context.Context, queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, string, *queue.LiquibaseSessionLaunch, string, string, queue.LiquibaseSessionAbsenceVerifier, string) error
}

// RF01 transferred history follows real typed selection, private retirement and
// an atomic cached task/successor commit. It never forges a successful old child.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func issue171TestTransferredSuffixHistory(t *testing.T) {
	t.Run("lawful-transferred-suffix", func(t *testing.T) {
		f, dir := issue171CacheOwnerFixture(t)
		q := f.q
		writer, ok := any(q).(issue171HandoffWriter)
		if !ok {
			t.Fatal("atomic cache handoff writer is absent")
		}
		next := queue.LiquibaseSessionRecord{JobID: "planning-handoff", SessionID: "issue171-next-session", CloneID: "issue171-next-clone", SessionNo: 2, WorkerGeneration: 1, ExecutionFingerprint: "sha256:" + strings.Repeat("a", 64), StartKind: "state", StartID: strings.Repeat("2", 64), StartPosition: 2, PlannedRunnerName: "sqlrs-lb-issue171-next", RunnerConfigDigest: "sha256:" + strings.Repeat("7", 64), CaptureHelperDigest: "sha256:" + strings.Repeat("6", 64), ProtectedConfigRef: "issue171-next-input", CreatedAt: issue174Later}
		clone := queue.ClonePlan{ID: next.CloneID, Ref: "jobs/planning-handoff/runtime_successor", PlannedRuntimeName: "sqlrs-db-issue171-next", Generation: 2, SourceKind: "state", SourceStateID: next.StartID}
		record, found, err := q.GetLiquibaseExecutionForJob(t.Context(), f.session.JobID)
		handoffCheck(t, err)
		if !found {
			t.Fatal("successor execution missing")
		}
		binding := queue.ExecutionBinding{Digest: "sha256:" + strings.Repeat("9", 64), PrepareKind: "lb", CommandDigest: "sha256:" + strings.Repeat("9", 64), InputManifestDigest: record.BundleManifestDigest, ExecutorImageDigest: record.ImageManifestDigest, TargetIdentityDigest: record.TargetIdentityDigest, PolicyRevision: "lb-container-v2", EffectScope: "unknown", AdapterBindingDigest: record.ExecutionFingerprint}
		handoffCheck(t, q.BindStep(t.Context(), f.session.JobID, "two", binding, mainPathJournalUTC))
		replacement := queue.LiquibaseSessionLaunch{Session: next, Clone: clone, FirstTaskID: "two", ExecutionDigest: binding.Digest, HelperLeaseID: "issue171-next-helper"}
		f.retireOperation(t)
		probe := &issue174Absence{f: f.issue174DisposalFixture}
		handoffCheck(t, q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC))
		handoffCheck(t, q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, probe, mainPathJournalUTC))
		handoffCheck(t, writer.CommitLiquibaseSessionCacheSupersession(t.Context(), f.session, f.invocation, strings.Repeat("2", 64), &replacement, dir, "copy", probe, issue174Later))
		history, found, err := q.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
		handoffCheck(t, err)
		if !found {
			t.Fatal("transferred history missing")
		}
		issue171AssertOriginalHistory(t, history)
		transferred, successor := issue174Later, next.SessionID
		expected := queue.LiquibaseCacheSelection{JobID: "planning-handoff", TaskID: "one", AttemptNo: 1, SessionID: "retained-session", CloneID: "retained-preview", WorkerGeneration: 1, ExecutionDigest: binding.Digest, TargetStateID: strings.Repeat("2", 64), SelectedAt: mainPathJournalUTC, TransferredAt: &transferred, SuccessorSessionID: &successor}
		if !reflect.DeepEqual(history.Selection, expected) || history.Release != nil {
			t.Fatal("handoff changed original selected target or invented terminal outcome")
		}
		next.RunnerPhase, next.DBPhase, next.CursorKind, next.CursorID, next.CursorPosition = "planned", "running", "state", next.StartID, 2
		expectedClone := queue.LiquibaseFailureClone{Plan: clone, Phase: "allocated"}
		if history.SuccessorSession == nil || !reflect.DeepEqual(*history.SuccessorSession, next) || history.SuccessorClone == nil || !reflect.DeepEqual(*history.SuccessorClone, expectedClone) || history.SuccessorTaskID != "two" || history.SuccessorExecutionDigest != binding.Digest {
			t.Fatal("handoff did not retain the complete literal successor tuple")
		}
		before := mainPathJournalRows(t, f.peer)
		calls := probe.calls
		probe.err = errors.New("discharged original must never be physically probed again")
		handoffCheck(t, writer.CommitLiquibaseSessionCacheSupersession(t.Context(), f.session, f.invocation, next.StartID, &replacement, dir, "copy", probe, "2026-12-14T00:00:00Z"))
		if probe.calls != calls || !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
			t.Fatal("handoff retry repeated physical authority or rewrote time")
		}
		if err := q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, probe, mainPathJournalUTC); err == nil || probe.calls != calls {
			t.Fatal("historical read reactivated cleanup")
		}
	})
}
