package queue_test

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

type issue171HistoryReader interface {
	LoadLiquibaseCacheSelectionHistory(context.Context, string, string, int) (queue.LiquibaseCacheSelectionHistory, bool, error)
}

// RF01: a legally released selection is historical data, not repeated cleanup
// authority. These ordinary tests do not claim native-resource absence.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func TestIssue171B08RF01HistoricalReads(t *testing.T) {
	t.Run("lawful-terminal-failure-release", func(t *testing.T) {
		f := issue171SelectedFailureFixture(t)
		f.physical(t)
		handoffCheck(t, f.q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, &issue174Absence{f: f.issue174DisposalFixture}, issue174Later))
		confirmed, err := f.q.ConfirmProjectionsRemoved(t.Context(), f.intent, &issue174MatrixProjections{f: f}, issue174Later)
		handoffCheck(t, err)
		handoffCheck(t, f.q.CommitFinalization(t.Context(), confirmed, issue174Later, "2026-12-15T00:00:00Z"))
		reader, ok := any(f.q).(issue171HistoryReader)
		if !ok {
			t.Fatal("approved historical reader is absent")
		}
		before := mainPathJournalRows(t, f.peer)
		history, found, err := reader.LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
		handoffCheck(t, err)
		if !found {
			t.Fatal("lawful released selection missing")
		}
		issue171AssertReleasedHistory(t, history, f.intent)
		if err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later); err == nil {
			t.Fatal("historical read revived active cleanup authority")
		}
		if !reflect.DeepEqual(before, mainPathJournalRows(t, f.peer)) {
			t.Fatal("historical read/refused cleanup changed durable state")
		}
		var file string
		handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
		for reopen := 0; reopen < 2; reopen++ {
			peer, err := sql.Open("sqlite", file)
			handoffCheck(t, err)
			q, err := queue.New(peer)
			handoffCheck(t, err)
			observed, found, err := any(q).(issue171HistoryReader).LoadLiquibaseCacheSelectionHistory(t.Context(), "planning-handoff", "one", 1)
			handoffCheck(t, err)
			handoffCheck(t, peer.Close())
			if !found || !reflect.DeepEqual(observed, history) {
				t.Fatal("reopen changed immutable released history")
			}
			issue171AssertReleasedHistory(t, observed, f.intent)
		}
	})
	issue171TestTransferredSuffixHistory(t)
	issue171TestAdditionalHistories(t)
}

func issue171AssertReleasedHistory(t *testing.T, h queue.LiquibaseCacheSelectionHistory, intent queue.FinalizationSnapshot) {
	t.Helper()
	digest := func(c string) string { return "sha256:" + strings.Repeat(c, 64) }
	released, outcome := issue174Later, intent.Digest
	want := queue.LiquibaseCacheSelection{JobID: "planning-handoff", TaskID: "one", AttemptNo: 1, SessionID: "retained-session", CloneID: "retained-preview", WorkerGeneration: 1, ExecutionDigest: digest("9"), TargetStateID: strings.Repeat("2", 64), SelectedAt: mainPathJournalUTC, ReleasedAt: &released, ReleaseOutcomeDigest: &outcome}
	if !reflect.DeepEqual(h.Selection, want) {
		t.Fatal("historical selection differs from original literal authority")
	}
	issue171AssertOriginalHistory(t, h)
	if h.Release == nil || h.Release.JobID != "planning-handoff" || h.Release.Digest != intent.Digest || h.Release.CanonicalJSON != intent.CanonicalJSON || h.Release.CreatedAt != intent.CreatedAt || h.Release.ProjectionsRemovedAt != issue174Later {
		t.Fatal("history changed canonical released outcome")
	}
	if h.SuccessorSession != nil || h.SuccessorClone != nil || h.SuccessorTaskID != "" || h.SuccessorExecutionDigest != "" {
		t.Fatal("released history invented a successor")
	}

}

func issue171AssertOriginalHistory(t *testing.T, h queue.LiquibaseCacheSelectionHistory) {
	t.Helper()
	issue171AssertOriginalHistoryDB(t, h, "stopped")
}

func issue171AssertOriginalHistoryDB(t *testing.T, h queue.LiquibaseCacheSelectionHistory, dbPhase string) {
	t.Helper()
	// Clone creation is retained independently from the later session start.
	// The consumer assertion keeps the test buildable at the missing-field red
	// boundary, without inventing timestamps from other historical records.
	for name, want := range map[string]string{"OriginalCloneCreatedAt": mainPathJournalUTC, "SuccessorCloneCreatedAt": func() string {
		if h.SuccessorClone != nil {
			return issue174Later
		}
		return ""
	}()} {
		field := reflect.ValueOf(h).FieldByName(name)
		if !field.IsValid() || field.Kind() != reflect.String || field.String() != want {
			t.Fatal("history omitted/changed independent clone creation time", name)
		}
	}
	digest := func(c string) string { return "sha256:" + strings.Repeat(c, 64) }
	released := issue174Later
	session := queue.LiquibaseSessionRecord{JobID: "planning-handoff", SessionID: "retained-session", CloneID: "retained-preview", SessionNo: 1, WorkerGeneration: 1, ExecutionFingerprint: digest("a"), StartKind: "image", StartID: digest("1"), StartPosition: 1, PlannedRunnerName: "sqlrs-lb-retained-session", RunnerConfigDigest: digest("8"), CaptureHelperDigest: digest("6"), ProtectedConfigRef: "retained-session-input", RunnerID: strings.Repeat("c", 64), RunnerPhase: "retired", DBPhase: "stopped", CursorPosition: 1, CreatedAt: mainPathJournalUTC, RetiredAt: &released}
	session.DBPhase = dbPhase
	if !reflect.DeepEqual(h.OriginalSession, session) {
		t.Fatal("history changed original session/start fields")
	}
	clone := queue.LiquibaseFailureClone{Plan: queue.ClonePlan{ID: "retained-preview", Ref: "jobs/planning-handoff/runtime_retained", PlannedRuntimeName: "sqlrs-db-retained", Generation: 1, SourceKind: "image", SourceImageID: digest("1")}, Phase: "released", DBRuntimeID: strings.Repeat("8", 64)}
	if !reflect.DeepEqual(h.OriginalClone, clone) {
		t.Fatal("history changed original physical clone identity")
	}
	attempt := queue.AttemptRecord{AttemptPlan: queue.AttemptPlan{JobID: "planning-handoff", TaskID: "one", CloneID: "retained-preview", ExecutionDigest: digest("9"), WorkerGeneration: 1, CreatedAt: mainPathJournalUTC}, AttemptNo: 1, Phase: "closed", StartedAt: mainPathJournalUTC, FinishedAt: mainPathJournalUTC, Resolution: "discarded_clone"}
	started, complete := mainPathJournalUTC, mainPathJournalUTC
	invocation := queue.LiquibaseFailureInvocation{Record: queue.LiquibaseInvocationRecord{LiquibaseInvocationPlan: queue.LiquibaseInvocationPlan{InvocationRef: "issue171-release-child", StdoutRef: "issue171-release-child-stdout", StderrRef: "issue171-release-child-stderr", ManifestRef: "issue171-release-child-manifest", ProtocolRevision: "lb-step-capture-v2", CreatedAt: mainPathJournalUTC}, SessionID: "retained-session", HelperDigest: digest("6"), Attempt: attempt}, StartRequestedAt: &started, CompleteAt: &complete, RetiredAt: &released, Completion: &queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: digest("e"), ManifestBytes: 500}}
	if !reflect.DeepEqual(h.OriginalInvocation, invocation) {
		t.Fatal("history changed original invocation/completion fields")
	}
	if h.Disposal == nil || h.Disposal.Reason != "cache_selected" || h.Disposal.AuthorityRef != `["planning-handoff","one",1]` || h.Disposal.RequestedAt != mainPathJournalUTC || h.Disposal.RunnerID != strings.Repeat("c", 64) || h.Disposal.DBRuntimeID != strings.Repeat("8", 64) || h.Disposal.DBAbsentAt == nil || *h.Disposal.DBAbsentAt != mainPathJournalUTC || h.Disposal.RunnerAbsentAt == nil || *h.Disposal.RunnerAbsentAt != mainPathJournalUTC {
		t.Fatal("history lost original disposal reference/observations")
	}
	if len(h.CaptureRetirements) != 1 {
		t.Fatal("history lost capture retirement association")
	}
	capture := h.CaptureRetirements[0]
	if capture.JobID != "planning-handoff" || capture.TaskID != "one" || capture.AttemptNo != 1 || capture.SessionID != "retained-session" || capture.Reason != "session_disposal" || capture.RequestedAt != mainPathJournalUTC || capture.VerifiedAt == nil || *capture.VerifiedAt != mainPathJournalUTC || capture.AbsenceKind == nil || *capture.AbsenceKind != "container_absent" || capture.Ref != "capture-disposal-9a72f7dc1b159f81cf2e949d7c061868408f5ffbde2e8afe364383869c7b6569" {
		t.Fatal("history changed capture retirement identity/times")
	}
}
