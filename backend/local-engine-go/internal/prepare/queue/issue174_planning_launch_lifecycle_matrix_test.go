// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P01/J01/J02: actual admission, declaration projection, clone reservation,
// managed operation assignment and first executor boundaries. Both immutable
// image and independently published state sources are normal-writer histories.
// Runtime IDs are metadata observations; these cases claim no native execution.
var issue174PlanningLaunchActions = []string{"plan", "activate", "create", "attach", "start"}

type issue174PlanningLaunchSeed struct {
	*issue174MatrixSeed
	launch  queue.PlanningLaunch
	attempt queue.AttemptRecord
	action  string
}

func (s *issue174PlanningLaunchSeed) call(t *testing.T, f *issue174FailureFixture) (queue.AttemptRecord, error) {
	t.Helper()
	q, ctx := f.q, t.Context()
	var err error
	switch s.action {
	case "plan":
		return q.PlanBoundPlanningAttempt(ctx, s.launch)
	case "activate":
		err = q.ActivatePlanningClone(ctx, s.attempt, 1, s.launch.Clone.PlannedRuntimeName, strings.Repeat("8", 64))
	case "create":
		err = q.RequestAttemptCreate(ctx, s.attempt, 1)
	case "attach":
		err = q.AttachAttemptExecutor(ctx, s.attempt, 1, strings.Repeat("9", 64))
	case "start":
		err = q.RequestAttemptStart(ctx, s.attempt, 1, mainPathJournalUTC)
	default:
		t.Fatal("unknown planning launch boundary")
	}
	return queue.AttemptRecord{}, err
}

func newIssue174PlanningLaunchSeed(t *testing.T, source, action string) *issue174PlanningLaunchSeed {
	t.Helper()
	db, q, publisher, execution := mainPathSessionJournal(t)
	job, found, err := q.GetJob(t.Context(), publisher.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("planning launch lost template admission")
	}
	record, found, err := q.GetLiquibaseExecutionForJob(t.Context(), job.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("planning launch lost pinned adapter binding")
	}
	state := ""
	if source == "state" {
		state = strings.Repeat("2", 64)
		i := mainPathNextInvocation(t, q, publisher, execution, "execute", "launch-source")
		mainPathPublishStep(t, db, q, publisher, i, state)
	}
	job.JobID, job.Status, job.StartedAt, job.Signature = "planning-launch-matrix", "queued", nil, nil
	handoffCheck(t, q.AdmitLiquibaseJob(t.Context(), job, record.RequestedTag, record.BundleManifestDigest))
	handoffCheck(t, q.BindLiquibaseExecution(t.Context(), job.JobID, record))
	running := "running"
	handoffCheck(t, q.UpdateJob(t.Context(), job.JobID, queue.JobUpdate{Status: &running}))
	binding, err := queue.ProjectLiquibasePlanningBinding(record, `["updateSQL"]`, pgDigest("6"))
	handoffCheck(t, err)
	clone := queue.ClonePlan{ID: "launch-preview", Generation: 1, Ref: "jobs/" + job.JobID + "/runtime_preview", PlannedRuntimeName: "sqlrs-db-launch-preview", SourceKind: source, SourceImageID: job.ResolvedImageID}
	if source == "state" {
		clone.SourceImageID, clone.SourceStateID = "", state
	}
	capture := queue.PlanningCaptureNames{ProtectedInput: "launch-input", Stdout: "launch-stdout", Stderr: "launch-stderr", Manifest: "launch-manifest", HelperDigest: pgDigest("6"), ProtocolRevision: planningcodec.CaptureProtocolRevision}
	launch := queue.PlanningLaunch{BoundLaunch: queue.BoundLaunch{Attempt: queue.AttemptPlan{JobID: job.JobID, TaskID: "plan", CloneID: clone.ID, ExecutionDigest: binding.Digest, WorkerGeneration: 1, CreatedAt: mainPathJournalUTC}, Binding: binding, Clone: clone, Leases: []queue.ArtifactLease{{ID: "launch-helper", Kind: "capture_helper", Digest: pgDigest("6")}}}, Capture: capture}
	s := &issue174PlanningLaunchSeed{issue174MatrixSeed: &issue174MatrixSeed{f: &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: db, q: q}}}, launch: launch}
	reached := false
	for _, step := range issue174PlanningLaunchActions {
		s.action = step
		if step == action {
			reached = true
			break
		}
		result, err := s.call(t, s.f)
		handoffCheck(t, err)
		if step == "plan" {
			s.attempt = result
			// Match the normal managed-start order before activation: assign the
			// exact physical target and attach its verified identity/runtime tuple.
			root, err := filepath.EvalSymlinks(t.TempDir())
			handoffCheck(t, err)
			secrets, err := instanceaccess.OpenSecrets(filepath.Join(root, "secrets"))
			handoffCheck(t, err)
			t.Cleanup(func() { _ = secrets.Close() })
			var domain string
			handoffCheck(t, db.QueryRow("SELECT domain_ref FROM managed_store_format WHERE slot=1").Scan(&domain))
			access, err := instanceaccess.NewServiceWithPublicationPins(db, secrets, domain, q)
			handoffCheck(t, err)
			id, err := managedidentity.Generate(bytes.NewReader(bytes.Repeat([]byte{0x35}, 16)))
			handoffCheck(t, err)
			sourceID := clone.SourceImageID
			if source == "state" {
				sourceID = clone.SourceStateID
			}
			op, err := access.Assign(t.Context(), "runtime_preview", filepath.Join(root, filepath.FromSlash(clone.Ref)), sourceID, id)
			handoffCheck(t, err)
			handoffCheck(t, access.Attach(t.Context(), op, managedidentity.RuntimeBinding{RuntimeRef: strings.Repeat("8", 64), PhysicalIdentity: op.PhysicalIdentity, IdentityBinding: id}))
		}
		if step == "attach" {
			s.attempt.ExecutorID = strings.Repeat("9", 64)
		}
	}
	if !reached {
		t.Fatal("planning launch boundary has no normal-history path")
	}
	s.snapshot = filepath.Join(t.TempDir(), "normal-planning-launch.db")
	_, err = db.ExecContext(t.Context(), "VACUUM INTO ?", s.snapshot)
	handoffCheck(t, err)
	return s
}

func (s *issue174PlanningLaunchSeed) copy(t *testing.T) (*issue174FailureFixture, *issue174LifecycleConnector) {
	t.Helper()
	return (&issue174LifecycleSeed{issue174MatrixSeed: s.issue174MatrixSeed}).copy(t)
}

func (s *issue174PlanningLaunchSeed) assertControl(t *testing.T, f *issue174FailureFixture, result queue.AttemptRecord, before map[string]string) {
	t.Helper()
	after := issue174ConsumerInventory(t, f.peer)
	if reflect.DeepEqual(before, after) {
		t.Fatal("planning launch falsely succeeded without a durable transition")
	}
	if s.action == "plan" && (result.AttemptPlan != s.launch.Attempt || result.AttemptNo != 1 || result.Phase != "planned" || result.ExecutorID != "" || result.PlannedExecutorName == "") {
		t.Fatal("planning launch lost complete exact attempt declaration")
	}
	var phase, clonePhase, runtime, executor string
	handoffCheck(t, f.peer.QueryRow(`SELECT a.phase,c.phase,coalesce(c.db_runtime_id,''),coalesce(a.executor_id,'') FROM prepare_step_attempts a JOIN prepare_clones c USING(clone_id) WHERE a.job_id=? AND a.task_id='plan' AND a.attempt_no=1`, s.launch.Attempt.JobID).Scan(&phase, &clonePhase, &runtime, &executor))
	wantPhase := map[string]string{"plan": "planned", "activate": "planned", "create": "create_requested", "attach": "created", "start": "start_requested"}[s.action]
	if phase != wantPhase {
		t.Fatal("planning launch lost phase", phase, wantPhase)
	}
	if s.action == "plan" {
		if clonePhase != "allocated" || runtime != "" || executor != "" {
			t.Fatal("reservation fabricated a physical runtime")
		}
	} else if clonePhase != "active" || runtime != strings.Repeat("8", 64) {
		t.Fatal("planning launch changed the exact database assignment")
	}
	if s.action == "attach" || s.action == "start" {
		if executor != strings.Repeat("9", 64) {
			t.Fatal("planning launch changed full executor identity")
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
				t.Fatal("planning launch changed the independently published source owner", table)
			}
		}
	}
}

func TestIssue174PlanningLaunchControls(t *testing.T) {
	for _, source := range []string{"image", "state"} {
		for _, action := range issue174PlanningLaunchActions {
			t.Run(source+"/"+action, func(t *testing.T) {
				seed := newIssue174PlanningLaunchSeed(t, source, action)
				f, c := seed.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				c.record = true
				result, err := seed.call(t, f)
				c.record = false
				handoffCheck(t, err)
				seed.assertControl(t, f, result, before)
			})
		}
	}
}

func TestIssue174PlanningLaunchReadAndStatementRefusal(t *testing.T) {
	for _, source := range []string{"image", "state"} {
		for _, action := range issue174PlanningLaunchActions {
			t.Run(source+"/"+action, func(t *testing.T) {
				seed := newIssue174PlanningLaunchSeed(t, source, action)
				f, c := seed.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				c.record = true
				result, err := seed.call(t, f)
				c.record = false
				handoffCheck(t, err)
				seed.assertControl(t, f, result, before)
				for index, read := range c.reads {
					for _, mode := range []string{"query", "stream"} {
						t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
							f, refused := seed.copy(t)
							before := issue174ConsumerInventory(t, f.peer)
							refused.record, refused.failAt, refused.stream = true, index+1, mode == "stream"
							partial, err := seed.call(t, f)
							refused.record = false
							if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || !reflect.DeepEqual(partial, queue.AttemptRecord{}) {
								t.Fatal("unreadable launch declaration gained partial executor authority", err, refused.hits)
							}
							issue174ConsumerUnchanged(t, f.peer, before)
						})
					}
				}
				for index, write := range c.writes {
					t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
						f, refused := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						refused.record, refused.readonlyAt = true, index+1
						partial, err := seed.call(t, f)
						refused.record = false
						var coded interface{ Code() int }
						if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query || !reflect.DeepEqual(partial, queue.AttemptRecord{}) {
							t.Fatal("READONLY launch refusal missed its statement or escaped partial authority", err, refused.nativeError)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					})
				}
			})
		}
	}
}
