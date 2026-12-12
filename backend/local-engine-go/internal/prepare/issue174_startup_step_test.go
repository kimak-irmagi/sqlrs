// Audited reuse: approved issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// NW04–NW06 follow issue174-startup-step-iteration-2026-11-15.md. The
// observations below qualify consumer order, never native PostgreSQL proof.
type issue174ReadyRuntime struct {
	normalLiquibaseRuntime
	read func(context.Context, string, engineRuntime.SessionReadinessIdentity) (engineRuntime.SessionReadiness, error)
}

func (r *issue174ReadyRuntime) ReadLiquibaseSessionReadiness(ctx context.Context, name string, id engineRuntime.SessionReadinessIdentity) (engineRuntime.SessionReadiness, error) {
	return r.read(ctx, name, id)
}

func TestIssue174NormalReadinessBoundary(t *testing.T) {
	for _, variant := range []string{"immediate", "transient", "cancelled"} {
		t.Run(variant, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			s := queue.LiquibaseSessionRecord{SessionID: "session", RunnerID: "runner", PlannedRunnerName: "planned-runner", RunnerConfigDigest: "config", CaptureHelperDigest: "helper", WorkerGeneration: 7}
			want := engineRuntime.SessionReadinessIdentity{SessionID: s.SessionID, RunnerID: s.RunnerID, RunnerConfigDigest: s.RunnerConfigDigest, HelperDigest: s.CaptureHelperDigest, WorkerGeneration: 7}
			calls := 0
			r := &issue174ReadyRuntime{read: func(child context.Context, name string, id engineRuntime.SessionReadinessIdentity) (engineRuntime.SessionReadiness, error) {
				calls++
				deadline, bounded := child.Deadline()
				if name != s.PlannedRunnerName || id != want || !bounded || time.Until(deadline) <= 0 || time.Until(deadline) > 30*time.Second || child == ctx {
					t.Fatal("readiness lost exact binding or bounded child context")
				}
				if variant == "cancelled" {
					cancel()
					<-child.Done()
					return engineRuntime.SessionReadiness{ReadyDigest: "partial", ReadyBytes: 99}, errIssue174Worker
				}
				if variant == "transient" && calls == 1 {
					return engineRuntime.SessionReadiness{ReadyDigest: "partial", ReadyBytes: 99}, errIssue174Worker
				}
				return engineRuntime.SessionReadiness{ReadyDigest: "exact-proof", ReadyBytes: 123}, nil
			}}
			digest, size, err := (normalReadinessObserver{r}).VerifyLiquibaseSessionReady(ctx, s)
			if variant == "cancelled" {
				if !errors.Is(err, context.Canceled) || digest != "" || size != 0 || calls != 1 {
					t.Fatal("cancelled readiness returned partial proof", digest, size, calls, err)
				}
				return
			}
			wantCalls := 1
			if variant == "transient" {
				wantCalls = 2
			}
			if err != nil || digest != "exact-proof" || size != 123 || calls != wantCalls {
				t.Fatal("readiness did not return exactly the successful observation", digest, size, calls, err)
			}
		})
	}
}

// issue174StartupJournal embeds the existing coordinator observation double.
// Unimplemented queue capabilities intentionally remain unavailable, preventing
// accidental SQL execution, disposal or fallback from passing silently.
type issue174StartupJournal struct {
	issue174StartupBaseJournal
	*sessionCoordinatorJournal
	m                                                     *PrepareService
	p                                                     preparedRequest
	t                                                     *testing.T
	fault                                                 string
	launch                                                queue.LiquibaseSessionLaunch
	allocations, plans, transfers, activations, readiness int
}

type issue174StartupBaseJournal struct {
	normalLiquibaseJournal
	planningDBJournal
}

type issue174StartupBaseRuntime struct{ normalLiquibaseRuntime }

func (q *issue174StartupJournal) NextCloneGeneration(_ context.Context, job string) (int, error) {
	q.allocations++
	if job != "cost-binding" {
		q.t.Fatal("wrong generation owner", job)
	}
	if q.fault == "generation" {
		return 0, errIssue174Worker
	}
	return 3, nil
}

func (q *issue174StartupJournal) admit(ctx context.Context, l queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	q.t.Helper()
	q.launch = l
	helper, digest := engineRuntime.LiquibaseStepCaptureHelper()
	actual, err := q.m.containerLiquibase.Sources.ReadBlob(ctx, digest, maxPlanningHelperBytes)
	ref, refErr := q.p.liquibaseProjection.protectedRef(l.Session.SessionID)
	if err != nil || string(actual) != string(helper) || refErr != nil || l.Session.ProtectedConfigRef != ref || l.Session.CaptureHelperDigest != digest || l.Session.JobID != "cost-binding" || l.Session.CloneID != l.Clone.ID || l.FirstTaskID != "one" || l.ExecutionDigest != "execution" || l.Session.ExecutionFingerprint != q.p.liquibaseFingerprint || l.Session.StartPosition != 1 || l.HelperLeaseID != "session-helper-"+l.Session.SessionID {
		q.t.Fatal("session intent preceded exact helper publication or lost identity", err)
	}
	if q.fault == "plan" || q.fault == "transfer" {
		return queue.LiquibaseSessionRecord{}, errIssue174Worker
	}
	q.session = l.Session
	q.session.RunnerPhase = "planned"
	if q.fault == "materialize" {
		// A real job-private path obstruction, preserving the journal locator.
		parent := filepath.Join(q.m.stateStoreRoot, "jobs", l.Session.JobID, "liquibase-sessions")
		if err := os.MkdirAll(parent, 0700); err != nil {
			q.t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(parent, l.Session.SessionID), []byte("owned-obstruction"), 0600); err != nil {
			q.t.Fatal(err)
		}
	}
	if q.fault == "configuration" {
		// Refuse creation in the owned settings namespace, without changing its marker.
		if err := os.WriteFile(filepath.Join(q.p.liquibaseProjection.Settings, ref), []byte("different-owned-input"), 0600); err != nil {
			q.t.Fatal(err)
		}
	}
	return q.session, nil
}

func (q *issue174StartupJournal) PlanLiquibaseSession(ctx context.Context, l queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	q.plans++
	return q.admit(ctx, l)
}
func (q *issue174StartupJournal) TransferPlanningDBToFirstSession(ctx context.Context, l queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	q.transfers++
	return q.admit(ctx, l)
}
func (q *issue174StartupJournal) ActivateLiquibaseSessionClone(context.Context, queue.LiquibaseSessionRecord, string, string) error {
	q.activations++
	return nil
}
func (q *issue174StartupJournal) RecordLiquibaseSessionReadiness(ctx context.Context, s queue.LiquibaseSessionRecord, v queue.LiquibaseSessionReadinessVerifier, _ string) (queue.LiquibaseSessionReadiness, error) {
	q.readiness++
	if s != q.session || s.RunnerPhase != "running" {
		q.t.Fatal("readiness preceded runner admission")
	}
	if q.fault == "readiness" {
		return queue.LiquibaseSessionReadiness{}, errIssue174Worker
	}
	d, n, err := v.VerifyLiquibaseSessionReady(ctx, s)
	if err != nil || d != "ready-proof" || n != 321 {
		q.t.Fatal("wrong readiness observation", d, n, err)
	}
	return queue.LiquibaseSessionReadiness{}, nil
}

type issue174StartupRuntime struct {
	issue174StartupBaseRuntime
	*sessionCoordinatorRuntime
	t *testing.T
	q *issue174StartupJournal
}

func (r *issue174StartupRuntime) CreateContainer(ctx context.Context, req engineRuntime.RunRequest) (string, error) {
	helper, _ := engineRuntime.LiquibaseStepCaptureHelper()
	path := filepath.Join(r.q.m.stateStoreRoot, "jobs", "cost-binding", "liquibase-sessions", r.q.session.SessionID, "step-capture.sh")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(helper) || req.Network != "container:retained-db" {
		r.t.Fatal("launch preceded owned inputs or selected another database", err)
	}
	helperMount, configMount := false, false
	for _, mount := range req.Mounts {
		if mount.HostPath == path && mount.ContainerPath == "/sqlrs/helper/step-capture.sh" && mount.ReadOnly {
			helperMount = true
		}
		if strings.HasPrefix(mount.HostPath, r.q.p.liquibaseProjection.Settings+string(filepath.Separator)) && mount.ReadOnly {
			if _, err := os.ReadFile(mount.HostPath); err != nil {
				r.t.Fatal(err)
			}
			configMount = true
		}
	}
	if !helperMount || !configMount {
		r.t.Fatal("launch lost protected/helper mounts")
	}
	return r.sessionCoordinatorRuntime.CreateContainer(ctx, req)
}
func (r *issue174StartupRuntime) ReadLiquibaseSessionReadiness(ctx context.Context, name string, id engineRuntime.SessionReadinessIdentity) (engineRuntime.SessionReadiness, error) {
	s := r.q.session
	if name != s.PlannedRunnerName || id.SessionID != s.SessionID || id.RunnerID != s.RunnerID || id.RunnerConfigDigest != s.RunnerConfigDigest || id.HelperDigest != s.CaptureHelperDigest || id.WorkerGeneration != s.WorkerGeneration {
		r.t.Fatal("startup readiness identity changed")
	}
	return engineRuntime.SessionReadiness{ReadyDigest: "ready-proof", ReadyBytes: 321}, nil
}

// The real startup path must consume the journal's already saved DB name.
type issue174FreshRuntime struct {
	*managedFailureRuntime
	q      *issue174StartupJournal
	starts int
}

func (r *issue174FreshRuntime) StartManaged(ctx context.Context, req engineRuntime.ManagedStartRequest) (engineRuntime.Instance, error) {
	r.starts++
	if r.q.plans != 1 || req.Name != r.q.launch.Clone.PlannedRuntimeName || req.Name == "" || req.Identity != r.q.p.managed.IdentityBinding {
		r.q.t.Fatal("fresh DB start preceded or changed the saved intent")
	}
	return r.managedFailureRuntime.StartManaged(ctx, req)
}

func TestIssue174NormalSessionStartup(t *testing.T) {
	for _, fault := range []string{"none", "publication", "transfer", "materialize", "connection", "configuration", "runner", "readiness", "generation", "plan", "fresh-native-refusal"} {
		t.Run(fault, func(t *testing.T) {
			m, input, job, _, _ := costTrimBindingFixture(t)
			p, cleanup, err := m.bindContainerLiquibase(t.Context(), job.JobID, input)
			costTrimBindingCleanup(t, cleanup)
			if err != nil {
				t.Fatal(err)
			}
			j := &sessionCoordinatorJournal{}
			q := &issue174StartupJournal{sessionCoordinatorJournal: j, m: m, p: p, t: t, fault: fault}
			r := &issue174StartupRuntime{sessionCoordinatorRuntime: &sessionCoordinatorRuntime{journal: j, id: strings.Repeat("a", 64)}, t: t, q: q}
			if fault == "runner" {
				r.createErr = errIssue174Worker
			}
			if fault != "connection" {
				if _, _, err := m.access.Bootstrap(t.Context(), p.managed.IdentityBinding, true); err != nil {
					t.Fatal(err)
				}
			}
			binding := managedidentity.RuntimeBinding{IdentityBinding: p.managed.IdentityBinding, PhysicalIdentity: "retained-physical", RuntimeRef: "retained-db"}
			database := &jobRuntime{instance: engineRuntime.Instance{ID: binding.RuntimeRef, Binding: binding, Host: "127.0.0.1", Port: 5432}}
			clone := queue.ClonePlan{ID: strings.Repeat("b", 24), Generation: 9, SourceKind: "image", SourceImageID: p.managed.Key, PlannedRuntimeName: "retained-name", Ref: "jobs/cost-binding/retained"}
			candidate := &normalPlanningDB{runtime: database, preview: queue.PlanningRecoverySnapshot{Clone: clone, CloneRuntimeID: database.instance.ID}}
			if fault == "publication" {
				path := filepath.Join(m.stateStoreRoot, "blocked-blob-store")
				if err := os.WriteFile(path, []byte("owned"), 0600); err != nil {
					t.Fatal(err)
				}
				m.containerLiquibase.Sources.Root = path
			}
			fresh := fault == "generation" || fault == "plan" || fault == "fresh-native-refusal"
			freshRuntime := &issue174FreshRuntime{managedFailureRuntime: m.runtime.(*managedFailureRuntime), q: q}
			m.runtime = freshRuntime
			if fresh {
				candidate = nil
			}
			w, err := m.startNormalLiquibaseSession(t.Context(), q, r, job.JobID, p, taskState{PlanTask: PlanTask{TaskID: "one", Input: &TaskInput{Kind: "image", ID: p.managed.Key}}}, 1, queue.ExecutionBinding{Digest: "execution"}, candidate)
			if fault == "none" {
				if err != nil || w == nil || w.rt != database || w.clone != clone || q.allocations != 0 || q.plans != 0 || q.transfers != 1 || q.activations != 0 || q.readiness != 1 || r.creates != 1 || r.starts != 1 {
					t.Fatal("retained startup changed ownership or failed", err)
				}
			} else if err == nil || w != nil {
				t.Fatal("refused startup returned a working session", fault)
			}
			if r.calls != 0 || j.pending || j.completed != 0 {
				t.Fatal("startup executed SQL")
			}
			if !fresh && fault != "publication" && (q.transfers != 1 || q.allocations != 0 || q.plans != 0 || candidate.runtime != database || q.launch.Clone != clone) {
				t.Fatal("retained startup retried or replaced exact clone")
			}
			if fault == "generation" && (q.allocations != 1 || q.plans != 0) {
				t.Fatal("generation refusal reached plan")
			}
			if fault == "plan" && (q.allocations != 1 || q.plans != 1 || q.activations != 0) {
				t.Fatal("plan refusal reached allocation")
			}
			if fault == "publication" && (q.transfers != 0 || q.plans != 0 || r.creates != 0) {
				t.Fatal("unpublished helper admitted intent")
			}
			if fault == "fresh-native-refusal" && (q.allocations != 1 || q.plans != 1 || q.activations != 0 || r.creates != 0) {
				t.Fatal("unverified fresh DB reached runner")
			}
			wantFreshStarts := 0
			if fault == "fresh-native-refusal" {
				wantFreshStarts = 1
			}
			if freshRuntime.starts != wantFreshStarts {
				t.Fatal("unexpected fresh DB allocation", freshRuntime.starts)
			}
			wantCreates, wantStarts, wantReady := 0, 0, 0
			switch fault {
			case "none", "readiness":
				wantCreates, wantStarts, wantReady = 1, 1, 1
			case "runner":
				wantCreates = 1
			}
			if r.creates != wantCreates || r.starts != wantStarts || q.readiness != wantReady {
				t.Fatal("startup crossed its refusal boundary", r.creates, r.starts, q.readiness)
			}
			if fault == "materialize" || fault == "connection" || fault == "configuration" {
				if r.creates != 0 || q.session.SessionID == "" {
					t.Fatal("input refusal lost locator or launched runner")
				}
			}
			if fault == "connection" || fault == "configuration" || fault == "runner" || fault == "readiness" {
				path := filepath.Join(m.stateStoreRoot, "jobs", job.JobID, "liquibase-sessions", q.session.SessionID, "step-capture.sh")
				data, readErr := os.ReadFile(path)
				helper, _ := engineRuntime.LiquibaseStepCaptureHelper()
				if readErr != nil || string(data) != string(helper) {
					t.Fatal("failure lost helper cleanup locator", readErr)
				}
			}
		})
	}
}

// issue174StepJournal observes only the ordinary step consumer. Its underlying
// coordinator retains the actual planned invocation so no output is invented.
type issue174StepJournal struct {
	issue174StartupBaseJournal
	*sessionCoordinatorJournal
	t                      *testing.T
	fault                  string
	reads, restarts, ready int
	planned                queue.LiquibaseInvocationRecord
}

func (q *issue174StepJournal) ReadLiquibaseSession(_ context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	q.reads++
	if id != q.session.SessionID {
		q.t.Fatal("read changed exact session", id)
	}
	if q.fault == "unreadable" {
		return queue.LiquibaseSessionRecord{}, false, errIssue174Worker
	}
	if q.fault == "missing" {
		return queue.LiquibaseSessionRecord{}, false, nil
	}
	return q.session, true, nil
}
func (q *issue174StepJournal) RequestLiquibaseSessionDBRestart(_ context.Context, s queue.LiquibaseSessionRecord) error {
	q.restarts++
	if s != q.session || s.DBPhase != "stopped" {
		q.t.Fatal("restart changed saved identity")
	}
	if q.fault == "restart" {
		return errIssue174Worker
	}
	return nil
}
func (q *issue174StepJournal) MarkLiquibaseSessionDBReady(context.Context, queue.LiquibaseSessionRecord, string, string) error {
	q.ready++
	return errIssue174Worker // Native-success paths require a separate native fixture.
}
func (q *issue174StepJournal) PlanLiquibaseSessionInvocation(ctx context.Context, s queue.LiquibaseSessionRecord, task, digest string, p queue.LiquibaseInvocationPlan) (queue.LiquibaseInvocationRecord, error) {
	if task != "one" || digest != "execution" {
		q.t.Fatal("invocation changed task or execution")
	}
	v, err := q.sessionCoordinatorJournal.PlanLiquibaseSessionInvocation(ctx, s, task, digest, p)
	q.planned = v
	return v, err
}

type issue174StepRuntime struct {
	issue174StartupBaseRuntime
	*sessionCoordinatorRuntime
	exit int
}

func (r *issue174StepRuntime) InvokeTrackedLiquibaseStep(ctx context.Context, name, directory string, id engineRuntime.StepCaptureIdentity, args []string, max int64) (engineRuntime.CompleteStepCapture, error) {
	v, err := r.sessionCoordinatorRuntime.InvokeTrackedLiquibaseStep(ctx, name, directory, id, args, max)
	v.ExitCode = r.exit
	return v, err
}

func TestIssue174NormalStepOutcomeBoundary(t *testing.T) {
	for _, fault := range []string{"missing", "unreadable", "restart", "resume", "resumed-verification", "invocation", "nonzero", "applied-verification"} {
		t.Run(fault, func(t *testing.T) {
			m, p, _, _, _ := managedExecutionFixture(t)
			_, j, base := sessionCoordinatorFixture()
			j.session.RunnerPhase = "running"
			j.session.RunnerID = base.id
			q := &issue174StepJournal{sessionCoordinatorJournal: j, t: t, fault: fault}
			r := &issue174StepRuntime{sessionCoordinatorRuntime: base}
			adapter := &fakeDBMS{}
			m.dbms = adapter
			if fault == "invocation" {
				base.invokeErr = errIssue174Worker
			}
			if fault == "nonzero" {
				r.exit = 7
			}
			stopped := fault == "restart" || fault == "resume" || fault == "resumed-verification"
			if stopped {
				j.session.DBPhase = "stopped"
			}
			if fault == "resume" {
				adapter.resumeErr = errIssue174Worker
			}
			if _, _, err := m.access.Bootstrap(t.Context(), p.managed.IdentityBinding, true); err != nil {
				t.Fatal(err)
			}
			b := managedidentity.RuntimeBinding{IdentityBinding: p.managed.IdentityBinding, PhysicalIdentity: "owned-physical", RuntimeRef: "database"}
			w := &normalLiquibaseWorking{session: j.session, clone: queue.ClonePlan{PlannedRuntimeName: "exact-db"}, rt: &jobRuntime{instance: engineRuntime.Instance{ID: "database", Binding: b, Host: "invalid", Port: 1}}, coordinator: &liquibaseSessionCoordinator{journal: q, runtime: r}, args: []string{"update-count", "--count", "1"}}
			err := m.executeNormalLiquibaseStep(t.Context(), q, r, p, taskState{PlanTask: PlanTask{TaskID: "one"}}, queue.ExecutionBinding{Digest: "execution"}, w)
			if err == nil {
				t.Fatal("refused/failed step succeeded")
			}
			if fault == "missing" || fault == "unreadable" {
				if q.reads != 1 || q.restarts != 0 || base.calls != 0 || j.pending || w.session != j.session {
					t.Fatal("missing/unreadable session reached effects")
				}
				if fault == "unreadable" && !errors.Is(err, errIssue174Worker) {
					t.Fatal("journal refusal lost its original cause", err)
				}
				return
			}
			if stopped {
				wantResume := 1
				if fault == "restart" {
					wantResume = 0
				}
				if q.restarts != 1 || adapter.resumeCalls != wantResume || q.ready != 0 || base.calls != 0 || j.pending {
					t.Fatal("resume refusal admitted invocation")
				}
				if fault == "resumed-verification" && !errors.Is(err, dbms.ErrManagedAccessUnavailable) {
					t.Fatal("did not reach native verification refusal", err)
				}
				return
			}
			if base.calls != 1 || !reflect.DeepEqual(w.invocation, q.planned) || w.invocation.InvocationRef == "" || q.restarts != 0 || adapter.prepareCalls != 0 {
				t.Fatal("step lost exact invocation or passed verification")
			}
			if fault == "invocation" {
				if err.Error() != "Liquibase child outcome requires reconciliation" || !j.pending || j.completed != 0 {
					t.Fatal("capture failure invented completion or replayed", err)
				}
			} else {
				if j.pending || j.completed != 1 {
					t.Fatal("complete capture not recorded exactly once")
				}
				var child normalLiquibaseChildFailure
				if errors.As(err, &child) != (fault == "nonzero") {
					t.Fatal("incorrect child failure classification", err)
				}
				if fault == "applied-verification" && !errors.Is(err, dbms.ErrManagedAccessUnavailable) {
					t.Fatal("did not reach native verification refusal", err)
				}
			}
		})
	}
}
