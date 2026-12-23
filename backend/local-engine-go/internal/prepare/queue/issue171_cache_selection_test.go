package queue_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

type issue171SelectionWriter interface {
	SelectLiquibaseCacheTarget(context.Context, queue.LiquibaseSessionRecord, queue.LiquibaseInvocationRecord, string, string, string, string) (queue.LiquibaseCacheSelection, error)
	LoadLiquibaseCacheTarget(context.Context, string, string, int) (queue.LiquibaseCacheSelection, bool, error)
}

// B01 uses normal queue producers for an independent donor and exact original
// invocation. Fixture observations qualify metadata, not native SQL or stop.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func TestIssue171B01SelectionAdmission(t *testing.T) {
	for _, variant := range []string{"natural-zero-control", "unknown-result-stopped-control", "wrong-original-identity", "wrong-target-provenance", "missing-target", "live-runner", "nonzero-child", "accepted-cancellation", "invalid-time", "immutable-retry"} {
		t.Run(variant, func(t *testing.T) {
			f := issue171NewSelectionFixture(t)
			writer, ok := any(f.q).(issue171SelectionWriter)
			if !ok {
				t.Fatal("durable selection producer is absent")
			}
			complete := variant != "unknown-result-stopped-control"
			if complete {
				exit := 0
				if variant == "nonzero-child" {
					exit = 1
				}
				_, err := f.q.CompleteLiquibaseSessionInvocation(t.Context(), f.session, f.invocation, queue.LiquibaseInvocationCompletion{ExitCode: exit, ManifestDigest: "sha256:" + strings.Repeat("e", 64), ManifestBytes: 500}, mainPathJournalUTC)
				handoffCheck(t, err)
			}
			if variant != "live-runner" {
				handoffCheck(t, f.q.RequestLiquibaseSessionRunnerStop(t.Context(), f.session))
				handoffCheck(t, f.q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), f.session))
				handoffCheck(t, f.q.MarkLiquibaseSessionRunnerStopped(t.Context(), f.session))
				f.session.RunnerPhase = "stopped"
			}
			session := f.session
			target, at := f.target, mainPathJournalUTC
			if variant == "wrong-original-identity" {
				session.CloneID = "another-clone"
			}
			if variant == "wrong-target-provenance" {
				target = strings.Repeat("f", 64)
			}
			if variant == "missing-target" {
				handoffCheck(t, os.Remove(statefs.PublishedMarkerPath(f.dir, "copy")))
			}
			if variant == "accepted-cancellation" {
				_, err := f.q.RequestJobCancellation(t.Context(), session.JobID, mainPathJournalUTC)
				handoffCheck(t, err)
			}
			if variant == "invalid-time" {
				at = "2026-12-14T00:00:00+07:00"
			}
			before := mainPathJournalRows(t, f.db)
			got, err := writer.SelectLiquibaseCacheTarget(t.Context(), session, f.invocation, target, f.dir, "copy", at)
			accept := variant == "natural-zero-control" || variant == "unknown-result-stopped-control" || variant == "immutable-retry"
			if !accept {
				if err == nil {
					t.Fatal("unproved selection accepted", variant)
				}
				if !reflect.DeepEqual(before, mainPathJournalRows(t, f.db)) {
					t.Fatal("refused selection changed journal")
				}
				return
			}
			handoffCheck(t, err)
			want := queue.LiquibaseCacheSelection{JobID: f.session.JobID, TaskID: f.invocation.Attempt.TaskID, AttemptNo: 1, SessionID: f.session.SessionID, CloneID: f.session.CloneID, WorkerGeneration: 1, ExecutionDigest: f.invocation.Attempt.ExecutionDigest, TargetStateID: f.target, SelectedAt: mainPathJournalUTC}
			if !reflect.DeepEqual(got, want) {
				t.Fatal("selection changed original authority")
			}
			if variant == "immutable-retry" {
				again, err := writer.SelectLiquibaseCacheTarget(t.Context(), session, f.invocation, target, f.dir, "copy", "2026-12-14T00:00:00Z")
				handoffCheck(t, err)
				if !reflect.DeepEqual(again, want) {
					t.Fatal("retry changed original choice/time")
				}
			}
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			for reopen := 0; reopen < 2; reopen++ {
				peer, err := sql.Open("sqlite", file)
				handoffCheck(t, err)
				q, err := queue.New(peer)
				handoffCheck(t, err)
				saved, found, err := any(q).(issue171SelectionWriter).LoadLiquibaseCacheTarget(t.Context(), want.JobID, want.TaskID, 1)
				handoffCheck(t, err)
				handoffCheck(t, peer.Close())
				if !found || !reflect.DeepEqual(saved, want) {
					t.Fatal("reopen lost exact selection")
				}
			}
			handoffCheck(t, statefs.VerifyPublishedMarker(f.dir, "copy"))
		})
	}
}

type issue171SelectionFixture struct {
	db          *sql.DB
	q           *queue.SQLiteStore
	session     queue.LiquibaseSessionRecord
	invocation  queue.LiquibaseInvocationRecord
	target, dir string
}

// The donor publishes the very same immutable output independently of the
// original invocation. No trigger, owner identity or state binding is bypassed.
func issue171NewSelectionFixture(t *testing.T) issue171SelectionFixture {
	t.Helper()
	db, q, original, execution := mainPathSessionJournal(t)
	ctx := t.Context()
	originalInvocation, err := q.PlanLiquibaseSessionInvocation(ctx, original, "execute", execution, mainPathInvocationPlan("issue171-original-child"))
	handoffCheck(t, err)
	handoffCheck(t, q.RequestLiquibaseSessionExec(ctx, original, originalInvocation, mainPathJournalUTC))
	job, found, err := q.GetJob(ctx, original.JobID)
	if err != nil || !found {
		t.Fatal("original job", err)
	}
	record, found, err := q.GetLiquibaseExecutionForJob(ctx, original.JobID)
	if err != nil || !found {
		t.Fatal("original execution", err)
	}
	job.JobID, job.Status, job.Signature, job.StartedAt = "issue171-donor", "queued", nil, nil
	handoffCheck(t, q.AdmitLiquibaseJob(ctx, job, record.RequestedTag, record.BundleManifestDigest))
	handoffCheck(t, q.BindLiquibaseExecution(ctx, job.JobID, record))
	running, image, target := "running", "image", strings.Repeat("2", 64)
	handoffCheck(t, q.ReplaceTasks(ctx, job.JobID, []queue.TaskRecord{{JobID: job.JobID, TaskID: "execute", Position: 0, Type: "state_execute", Status: running, InputKind: &image, InputID: &job.ResolvedImageID, OutputStateID: &target}}))
	handoffCheck(t, q.UpdateJob(ctx, job.JobID, queue.JobUpdate{Status: &running}))
	handoffCheck(t, q.BindStep(ctx, job.JobID, "execute", queue.ExecutionBinding{Digest: execution, PrepareKind: "lb", CommandDigest: execution, InputManifestDigest: record.BundleManifestDigest, ExecutorImageDigest: record.ImageManifestDigest, TargetIdentityDigest: record.TargetIdentityDigest, PolicyRevision: "lb-container-v2", EffectScope: "unknown", AdapterBindingDigest: record.ExecutionFingerprint}, mainPathJournalUTC))
	donor := queue.LiquibaseSessionRecord{SessionID: "issue171-donor-session", JobID: job.JobID, CloneID: "issue171-donor-clone", SessionNo: 1, WorkerGeneration: 1, ExecutionFingerprint: record.ExecutionFingerprint, StartKind: image, StartID: job.ResolvedImageID, PlannedRunnerName: "sqlrs-lb-issue171-donor", RunnerConfigDigest: "sha256:" + strings.Repeat("8", 64), CaptureHelperDigest: "sha256:" + strings.Repeat("6", 64), ProtectedConfigRef: "issue171-donor-config", CreatedAt: mainPathJournalUTC}
	clone := queue.ClonePlan{ID: donor.CloneID, Ref: "issue171-donor-copy", PlannedRuntimeName: "sqlrs-db-issue171-donor", Generation: 1, SourceKind: image, SourceImageID: job.ResolvedImageID}
	donor, err = q.PlanLiquibaseSession(ctx, queue.LiquibaseSessionLaunch{Session: donor, Clone: clone, FirstTaskID: "execute", ExecutionDigest: execution, HelperLeaseID: "issue171-donor-helper"})
	handoffCheck(t, err)
	database := strings.Repeat("7", 64)
	handoffCheck(t, q.ActivateLiquibaseSessionClone(ctx, donor, clone.PlannedRuntimeName, database))
	handoffCheck(t, q.RequestLiquibaseSessionRunnerCreate(ctx, donor))
	donor.RunnerID = strings.Repeat("8", 64)
	handoffCheck(t, q.AttachLiquibaseSessionRunner(ctx, donor, donor.RunnerID))
	handoffCheck(t, q.RequestLiquibaseSessionRunnerStart(ctx, donor))
	handoffCheck(t, q.MarkLiquibaseSessionRunnerRunning(ctx, donor))
	donor.RunnerPhase = "running"
	_, err = q.RecordLiquibaseSessionReadiness(ctx, donor, mainPathJournalReady{db: db, want: donor}, mainPathJournalUTC)
	handoffCheck(t, err)
	invocation, err := q.PlanLiquibaseSessionInvocation(ctx, donor, "execute", execution, mainPathInvocationPlan("issue171-donor-child"))
	handoffCheck(t, err)
	handoffCheck(t, q.RequestLiquibaseSessionExec(ctx, donor, invocation, mainPathJournalUTC))
	complete, err := q.CompleteLiquibaseSessionInvocation(ctx, donor, invocation, queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: "sha256:" + strings.Repeat("e", 64), ManifestBytes: 500}, mainPathJournalUTC)
	handoffCheck(t, err)
	quiet, err := q.RecordLiquibaseSessionDBStopped(ctx, donor, invocation, clone.PlannedRuntimeName, database, mainPathJournalUTC)
	handoffCheck(t, err)
	dir := filepath.Join(t.TempDir(), target)
	handoffCheck(t, os.MkdirAll(dir, 0700))
	handoffCheck(t, os.WriteFile(statefs.PublishedMarkerPath(dir, "copy"), []byte("ok"), 0600))
	handoffCheck(t, q.PublishLiquibaseSessionState(ctx, donor, invocation, store.StateCreate{StateID: target, StateFingerprint: target, ImageID: job.ResolvedImageID, PrepareKind: "lb", CreatedAt: mainPathJournalUTC, LineageRef: job.LineageRef, IdentityDigest: job.IdentityDigest, LiquibaseExecutionFingerprint: record.ExecutionFingerprint}, dir, "copy", complete, quiet, mainPathJournalUTC))
	return issue171SelectionFixture{db: db, q: q, session: original, invocation: originalInvocation, target: target, dir: dir}
}
