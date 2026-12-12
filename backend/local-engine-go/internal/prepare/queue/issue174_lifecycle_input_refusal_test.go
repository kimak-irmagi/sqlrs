// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J02/P02: a malformed required owner/generation/runtime/proof argument cannot
// consume an otherwise complete normal history. These are public component
// inputs, not fabricated persisted rows or unavailable-store implementations.
func issue174AssertInputRefusal(t *testing.T, f *issue174FailureFixture, call func() (any, error)) {
	t.Helper()
	before := issue174ConsumerInventory(t, f.peer)
	got, err := call()
	if err == nil || got != nil && !reflect.ValueOf(got).IsZero() {
		t.Fatal("invalid required input returned partial authority", err)
	}
	if f.db.Stats().InUse != 0 {
		t.Fatal("input refusal leaked a borrower")
	}
	issue174ConsumerUnchanged(t, f.peer, before)
}

func issue174InvalidSessionInput(t *testing.T, s *issue174LifecycleSeed, f *issue174FailureFixture) (any, error) {
	q, ctx := f.q, t.Context()
	bad := f.session
	bad.SessionID = ""
	switch s.action {
	case "transfer":
		l := s.launch
		l.Session.JobID = ""
		return q.TransferPlanningDBToFirstSession(ctx, l)
	case "create":
		return nil, q.RequestLiquibaseSessionRunnerCreate(ctx, bad)
	case "attach":
		return nil, q.AttachLiquibaseSessionRunner(ctx, f.session, "invalid")
	case "request-start":
		return nil, q.RequestLiquibaseSessionRunnerStart(ctx, bad)
	case "running":
		return nil, q.MarkLiquibaseSessionRunnerRunning(ctx, bad)
	case "ready":
		return q.RecordLiquibaseSessionReadiness(ctx, f.session, nil, mainPathJournalUTC)
	case "plan-child":
		return q.PlanLiquibaseSessionInvocation(ctx, f.session, "", s.launch.ExecutionDigest, mainPathInvocationPlan("lifecycle-child"))
	case "request-exec":
		return nil, q.RequestLiquibaseSessionExec(ctx, f.session, f.invocation, "")
	case "complete-child":
		return q.CompleteLiquibaseSessionInvocation(ctx, f.session, f.invocation, queue.LiquibaseInvocationCompletion{ExitCode: -1, ManifestDigest: pgDigest("e"), ManifestBytes: 500}, mainPathJournalUTC)
	case "db-stop":
		return q.RecordLiquibaseSessionDBStopped(ctx, f.session, f.invocation, "", f.database, mainPathJournalUTC)
	case "publish":
		return nil, q.PublishLiquibaseSessionState(ctx, f.session, f.invocation, s.entry, s.stateDir, "copy", s.completion, s.quiescence, "")
	case "restart":
		return nil, q.RequestLiquibaseSessionDBRestart(ctx, bad)
	case "db-ready":
		return nil, q.MarkLiquibaseSessionDBReady(ctx, f.session, "", f.database)
	case "stop-request":
		return nil, q.RequestLiquibaseSessionRunnerStop(ctx, bad)
	case "stop-ack":
		return nil, q.AcknowledgeLiquibaseSessionRunnerStop(ctx, bad)
	case "stopped":
		return nil, q.MarkLiquibaseSessionRunnerStopped(ctx, bad)
	}
	t.Fatal("unknown current session input")
	return nil, nil
}

func issue174InvalidPlanningInput(t *testing.T, s *issue174PlanningLifecycleSeed, p *planningDBFixture) (any, error) {
	q, ctx := p.q, t.Context()
	switch s.action {
	case "exit":
		return q.ObserveAttemptExit(ctx, p.attempt, 1, p.attempt.ExecutorID, 256, mainPathJournalUTC)
	case "quiescent":
		return q.RecordPlanningCloneQuiescence(ctx, p.attempt, 1, "", p.op.RuntimeRef, mainPathJournalUTC)
	case "retention":
		return q.RecordPlanningDBRetention(ctx, p.attempt, 0, p.op, p.observe, mainPathJournalUTC)
	case "capture":
		return q.RecordVerifiedPlanningCapture(ctx, p.attempt, 1, queue.PlanningCaptureProof{StdoutDigest: pgDigest("2"), StderrDigest: pgDigest("3"), StdoutBytes: -1, ManifestRef: p.capture.Manifest}, mainPathJournalUTC)
	case "result":
		return q.SavePlanningResult(ctx, "", 1, pgDigest("2"), p.changes, mainPathJournalUTC)
	case "complete":
		return nil, q.CompletePlanning(ctx, p.attempt, 0, p.exit, s.quiet, p.output, mainPathJournalUTC)
	case "retained-complete":
		return nil, q.CompleteRetainedPlanning(ctx, p.attempt, 0, p.exit, p.retained, p.output, mainPathJournalUTC)
	case "projection":
		return nil, q.SavePlanningProjection(ctx, "", issue174LifecyclePlanningProjection(p), mainPathJournalUTC)
	case "decision":
		a, b, err := q.SavePlanningDecision(ctx, "", planningcodec.Decision{Decision: "miss", ReasonCode: "state_missing", Signature: strings.Repeat("7", 64), ResolvedImageID: p.clone.SourceImageID, LiquibaseImageDigest: p.record.ImageManifestDigest}, mainPathJournalUTC)
		return issue174PlanningLifecycleResult{Canonical: a, Digest: b}, err
	}
	t.Fatal("unknown current planning input")
	return nil, nil
}

func TestIssue174CurrentLifecycleInputRefusal(t *testing.T) {
	actions := append(append([]string(nil), issue174LifecycleMain...), issue174LifecycleStop...)
	for _, action := range actions {
		t.Run("session/"+action, func(t *testing.T) {
			s := newIssue174LifecycleSeed(t, action)
			f, _ := s.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			probes := 0
			got, err := s.call(t, f, &probes)
			handoffCheck(t, err)
			s.assertControl(t, f, got, before)
			f, _ = s.copy(t)
			issue174AssertInputRefusal(t, f, func() (any, error) { return issue174InvalidSessionInput(t, s, f) })
		})
	}
	for _, style := range []string{"retained", "plan", "explain"} {
		for _, action := range issue174PlanningLifecycleSteps(style) {
			t.Run("planning/"+style+"/"+action, func(t *testing.T) {
				s := newIssue174PlanningLifecycleSeed(t, style, action)
				p, f, _ := s.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				got, err := s.call(t, p)
				handoffCheck(t, err)
				s.assertControl(t, p, f, got, before)
				p, f, _ = s.copy(t)
				issue174AssertInputRefusal(t, f, func() (any, error) { return issue174InvalidPlanningInput(t, s, p) })
				if p.observationCalls != 0 {
					t.Fatal("invalid planning owner reached native observation")
				}
			})
		}
	}
	for _, action := range []string{"admit", "embedded", "mounted", "step", "step-repeat"} {
		t.Run("binding/"+action, func(t *testing.T) {
			s := newIssue174BindingSeed(t, action)
			f, _ := s.issue174MatrixSeed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			handoffCheck(t, s.call(t, f))
			s.assertControl(t, f, before)
			f, _ = s.issue174MatrixSeed.copy(t)
			issue174AssertInputRefusal(t, f, func() (any, error) {
				if action == "admit" {
					j := s.job
					j.JobID = ""
					return nil, f.q.AdmitLiquibaseJob(t.Context(), j, s.record.RequestedTag, s.record.BundleManifestDigest)
				}
				if action == "embedded" || action == "mounted" {
					return nil, f.q.BindLiquibaseExecution(t.Context(), "", s.record)
				}
				return nil, f.q.BindStep(t.Context(), f.session.JobID, "execute-next", s.binding, "")
			})
		})
	}
	for _, action := range issue174PlanningLaunchActions {
		t.Run("launch/"+action, func(t *testing.T) {
			s := newIssue174PlanningLaunchSeed(t, "image", action)
			f, _ := s.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			got, err := s.call(t, f)
			handoffCheck(t, err)
			s.assertControl(t, f, got, before)
			f, _ = s.copy(t)
			issue174AssertInputRefusal(t, f, func() (any, error) {
				ctx := t.Context()
				switch action {
				case "plan":
					l := s.launch
					l.Attempt.JobID = ""
					return f.q.PlanBoundPlanningAttempt(ctx, l)
				case "activate":
					return nil, f.q.ActivatePlanningClone(ctx, s.attempt, 1, "", strings.Repeat("8", 64))
				case "create":
					a := s.attempt
					a.JobID = ""
					return nil, f.q.RequestAttemptCreate(ctx, a, 1)
				case "attach":
					return nil, f.q.AttachAttemptExecutor(ctx, s.attempt, 1, "invalid")
				case "start":
					return nil, f.q.RequestAttemptStart(ctx, s.attempt, 1, "")
				}
				t.Fatal("unknown launch input")
				return nil, nil
			})
		})
	}
	for _, action := range issue174CancelLifecycleActions {
		t.Run("cancellation/"+action, func(t *testing.T) {
			s := newIssue174CancelLifecycle(t, action)
			f, c := s.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			handoffCheck(t, s.call(t, f, c))
			s.assertControl(t, f, before)
			f, _ = s.copy(t)
			issue174AssertInputRefusal(t, f, func() (any, error) {
				ctx := t.Context()
				switch action {
				case "request":
					return nil, f.q.RequestLiquibaseSessionCancellation(ctx, f.session, f.invocation, "")
				case "save":
					return nil, f.q.SaveLiquibaseSessionCancellationDisposal(ctx, f.session, f.invocation, "")
				case "database":
					return nil, f.q.RecordLiquibaseSessionDisposalDBAbsent(ctx, f.session, nil, mainPathJournalUTC)
				case "capture":
					return nil, f.q.RetireLiquibaseSessionPrivateCapture(ctx, f.session, nil, mainPathJournalUTC)
				case "discard":
					return nil, f.q.DiscardCancelledLiquibaseSession(ctx, f.session, f.invocation, nil, mainPathJournalUTC)
				}
				t.Fatal("unknown cancellation input")
				return nil, nil
			})
		})
	}
}
