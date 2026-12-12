// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"errors"
	"fmt"
	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
	"reflect"
	"strings"
	"testing"
)

// W02: approved issue174-coverage-program-2026-11-18.md. Successful calls go
// through the actual SQLite/access/filesystem owners; refusal occurs only at
// a boundary reached by the complete control, never at an earlier substitute.
var errIssue174WorkflowRefused = errors.New("private connected workflow boundary refused")

type issue174WorkflowTrace struct {
	calls  []string
	counts map[string]int
	fail   string
}

func (v *issue174WorkflowTrace) hit(label string) error {
	if v.counts == nil {
		v.counts = map[string]int{}
	}
	v.counts[label]++
	key := fmt.Sprintf("%s:%d", label, v.counts[label])
	v.calls = append(v.calls, key)
	if key == v.fail {
		return errIssue174WorkflowRefused
	}
	return nil
}

type issue174WorkflowJournal struct {
	*queue.SQLiteStore
	trace *issue174WorkflowTrace
}

func (q *issue174WorkflowJournal) GetLiquibaseExecutionForJob(ctx context.Context, job string) (queue.LiquibaseExecutionRecord, bool, error) {
	if err := q.trace.hit("execution-read"); err != nil {
		return queue.LiquibaseExecutionRecord{}, false, err
	}
	return q.SQLiteStore.GetLiquibaseExecutionForJob(ctx, job)
}

func (q *issue174WorkflowJournal) AppendPlanningSuffix(ctx context.Context, job string, tasks []queue.TaskRecord) error {
	if err := q.trace.hit("suffix-append"); err != nil {
		return err
	}
	return q.SQLiteStore.AppendPlanningSuffix(ctx, job, tasks)
}

func (q *issue174WorkflowJournal) BindStep(ctx context.Context, job, task string, binding queue.ExecutionBinding, at string) error {
	if err := q.trace.hit("step-bind"); err != nil {
		return err
	}
	return q.SQLiteStore.BindStep(ctx, job, task, binding, at)
}

func (q *issue174WorkflowJournal) UpdateTask(ctx context.Context, job, task string, update queue.TaskUpdate) error {
	if err := q.trace.hit("task-update"); err != nil {
		return err
	}
	return q.SQLiteStore.UpdateTask(ctx, job, task, update)
}

func (q *issue174WorkflowJournal) RequestPlanningDBDisposal(ctx context.Context, a queue.AttemptRecord, generation int, reason, at string) (int64, error) {
	if err := q.trace.hit("planning-database-disposal"); err != nil {
		return 0, err
	}
	return q.SQLiteStore.RequestPlanningDBDisposal(ctx, a, generation, reason, at)
}

func (q *issue174WorkflowJournal) CompletePlanningDBDisposal(ctx context.Context, a queue.AttemptRecord, generation int, op instanceaccess.Operation, v queue.CloneAbsenceVerifier, at string) error {
	if err := q.trace.hit("planning-database-disposed"); err != nil {
		return err
	}
	return q.SQLiteStore.CompletePlanningDBDisposal(ctx, a, generation, op, v, at)
}

func (q *issue174WorkflowJournal) ReadLiquibaseSession(ctx context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	if err := q.trace.hit("session-read"); err != nil {
		return queue.LiquibaseSessionRecord{}, false, err
	}
	return q.SQLiteStore.ReadLiquibaseSession(ctx, id)
}

func (q *issue174WorkflowJournal) LoadPlanningAttempt(ctx context.Context, job string, attempt int) (queue.PlanningRecoverySnapshot, bool, error) {
	if err := q.trace.hit("planning-read"); err != nil {
		return queue.PlanningRecoverySnapshot{}, false, err
	}
	return q.SQLiteStore.LoadPlanningAttempt(ctx, job, attempt)
}

func (q *issue174WorkflowJournal) SavePrivatePlanningCaptureDisposal(ctx context.Context, a queue.AttemptRecord, generation int, reason, ref, at string) (queue.PlanningCaptureDisposal, error) {
	if err := q.trace.hit("planning-disposal"); err != nil {
		return queue.PlanningCaptureDisposal{}, err
	}
	return q.SQLiteStore.SavePrivatePlanningCaptureDisposal(ctx, a, generation, reason, ref, at)
}

func (q *issue174WorkflowJournal) RetirePrivatePlanningCapture(ctx context.Context, a queue.AttemptRecord, generation int, v queue.PlanningArtifactAbsenceVerifier, at string) error {
	if err := q.trace.hit("planning-capture-retire"); err != nil {
		return err
	}
	return q.SQLiteStore.RetirePrivatePlanningCapture(ctx, a, generation, v, at)
}

func (q *issue174WorkflowJournal) RetirePlanningArtifact(ctx context.Context, a queue.AttemptRecord, generation int, kind string, v queue.PlanningArtifactAbsenceVerifier, at string) error {
	if err := q.trace.hit("planning-input-retire"); err != nil {
		return err
	}
	return q.SQLiteStore.RetirePlanningArtifact(ctx, a, generation, kind, v, at)
}

func (q *issue174WorkflowJournal) TransferPlanningDBToFirstSession(ctx context.Context, launch queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	if err := q.trace.hit("planning-transfer"); err != nil {
		return queue.LiquibaseSessionRecord{}, err
	}
	return q.SQLiteStore.TransferPlanningDBToFirstSession(ctx, launch)
}

func (q *issue174WorkflowJournal) RecordLiquibaseSessionReadiness(ctx context.Context, s queue.LiquibaseSessionRecord, v queue.LiquibaseSessionReadinessVerifier, at string) (queue.LiquibaseSessionReadiness, error) {
	if err := q.trace.hit("readiness"); err != nil {
		return queue.LiquibaseSessionReadiness{}, err
	}
	return q.SQLiteStore.RecordLiquibaseSessionReadiness(ctx, s, v, at)
}

func (q *issue174WorkflowJournal) PlanLiquibaseSessionInvocation(ctx context.Context, s queue.LiquibaseSessionRecord, task, execution string, p queue.LiquibaseInvocationPlan) (queue.LiquibaseInvocationRecord, error) {
	if err := q.trace.hit("invocation-plan"); err != nil {
		return queue.LiquibaseInvocationRecord{}, err
	}
	return q.SQLiteStore.PlanLiquibaseSessionInvocation(ctx, s, task, execution, p)
}

func (q *issue174WorkflowJournal) RequestLiquibaseSessionExec(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, at string) error {
	if err := q.trace.hit("invocation-admit"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestLiquibaseSessionExec(ctx, s, i, at)
}

func (q *issue174WorkflowJournal) CompleteLiquibaseSessionInvocation(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, proof queue.LiquibaseInvocationCompletion, at string) (int64, error) {
	if err := q.trace.hit("invocation-complete"); err != nil {
		return 0, err
	}
	return q.SQLiteStore.CompleteLiquibaseSessionInvocation(ctx, s, i, proof, at)
}

func (q *issue174WorkflowJournal) RecordLiquibaseSessionDBStopped(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, name, id, at string) (int64, error) {
	if err := q.trace.hit("database-stopped"); err != nil {
		return 0, err
	}
	return q.SQLiteStore.RecordLiquibaseSessionDBStopped(ctx, s, i, name, id, at)
}

func (q *issue174WorkflowJournal) PublishLiquibaseSessionState(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, entry store.StateCreate, dir, kind string, complete, quiet int64, at string) error {
	if err := q.trace.hit("state-publish"); err != nil {
		return err
	}
	return q.SQLiteStore.PublishLiquibaseSessionState(ctx, s, i, entry, dir, kind, complete, quiet, at)
}

func (q *issue174WorkflowJournal) RequestLiquibaseSessionDBRestart(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("database-restart"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestLiquibaseSessionDBRestart(ctx, s)
}

func (q *issue174WorkflowJournal) MarkLiquibaseSessionDBReady(ctx context.Context, s queue.LiquibaseSessionRecord, name, id string) error {
	if err := q.trace.hit("database-ready"); err != nil {
		return err
	}
	return q.SQLiteStore.MarkLiquibaseSessionDBReady(ctx, s, name, id)
}

func (q *issue174WorkflowJournal) PublishWorkingInstanceAndBeginFinalization(ctx context.Context, s queue.LiquibaseSessionRecord, entry store.InstanceCreate, b managedidentity.RuntimeBinding, op instanceaccess.Operation) (queue.FinalizationSnapshot, error) {
	if err := q.trace.hit("working-publish"); err != nil {
		return queue.FinalizationSnapshot{}, err
	}
	return q.SQLiteStore.PublishWorkingInstanceAndBeginFinalization(ctx, s, entry, b, op)
}

func (q *issue174WorkflowJournal) RetireTransferredLiquibaseSession(ctx context.Context, s queue.LiquibaseSessionRecord, v queue.LiquibaseTransferredSessionVerifier, at string) error {
	if err := q.trace.hit("transferred-retire"); err != nil {
		return err
	}
	return q.SQLiteStore.RetireTransferredLiquibaseSession(ctx, s, v, at)
}

func (q *issue174WorkflowJournal) CheckLiquibaseProjectionCleanup(ctx context.Context, i queue.FinalizationSnapshot) error {
	if err := q.trace.hit("projection-authority"); err != nil {
		return err
	}
	return q.SQLiteStore.CheckLiquibaseProjectionCleanup(ctx, i)
}

func (q *issue174WorkflowJournal) ConfirmProjectionsRemoved(ctx context.Context, i queue.FinalizationSnapshot, v queue.LiquibaseProjectionAbsenceVerifier, at string) (queue.FinalizationSnapshot, error) {
	if err := q.trace.hit("projection-confirm"); err != nil {
		return queue.FinalizationSnapshot{}, err
	}
	return q.SQLiteStore.ConfirmProjectionsRemoved(ctx, i, v, at)
}

func (q *issue174WorkflowJournal) CommitFinalization(ctx context.Context, i queue.FinalizationSnapshot, at, expires string) error {
	if err := q.trace.hit("final-commit"); err != nil {
		return err
	}
	return q.SQLiteStore.CommitFinalization(ctx, i, at, expires)
}

func (q *issue174WorkflowJournal) SavePlanningProjection(ctx context.Context, job, encoded, at string) error {
	if err := q.trace.hit("projection-save"); err != nil {
		return err
	}
	return q.SQLiteStore.SavePlanningProjection(ctx, job, encoded, at)
}

func (q *issue174WorkflowJournal) LoadPlanningProjection(ctx context.Context, job string) (string, bool, error) {
	if err := q.trace.hit("projection-read"); err != nil {
		return "", false, err
	}
	return q.SQLiteStore.LoadPlanningProjection(ctx, job)
}

func (q *issue174WorkflowJournal) BeginFinalization(ctx context.Context, job string, outcome finalizationcodec.Outcome, at string) (queue.FinalizationSnapshot, error) {
	if err := q.trace.hit("final-begin"); err != nil {
		return queue.FinalizationSnapshot{}, err
	}
	return q.SQLiteStore.BeginFinalization(ctx, job, outcome, at)
}

// Observe both durable running admission and the later exact signature update.
func (q *issue174WorkflowJournal) UpdateJob(ctx context.Context, job string, u queue.JobUpdate) error {
	label := ""
	if u.Status != nil && *u.Status == StatusRunning {
		label = "job-running"
	}
	if u.Signature != nil {
		label = "job-signature"
	}
	if label != "" {
		if err := q.trace.hit(label); err != nil {
			return err
		}
	}
	return q.SQLiteStore.UpdateJob(ctx, job, u)
}

type issue174WorkflowObservedRuntime struct {
	*issue174WorkflowRuntime
	trace *issue174WorkflowTrace
}

func (r *issue174WorkflowObservedRuntime) StartManaged(ctx context.Context, p engineRuntime.ManagedStartRequest) (engineRuntime.Instance, error) {
	if err := r.trace.hit("database-start"); err != nil {
		return engineRuntime.Instance{}, err
	}
	return r.issue174WorkflowRuntime.StartManaged(ctx, p)
}
func (r *issue174WorkflowObservedRuntime) CreateContainer(ctx context.Context, p engineRuntime.RunRequest) (string, error) {
	if err := r.trace.hit("container-create"); err != nil {
		return "", err
	}
	return r.issue174WorkflowRuntime.CreateContainer(ctx, p)
}
func (r *issue174WorkflowObservedRuntime) StartContainer(ctx context.Context, id string) error {
	if err := r.trace.hit("container-start"); err != nil {
		return err
	}
	return r.issue174WorkflowRuntime.StartContainer(ctx, id)
}
func (r *issue174WorkflowObservedRuntime) WaitContainer(ctx context.Context, id string) (string, int, error) {
	if err := r.trace.hit("container-wait"); err != nil {
		return "", 0, err
	}
	return r.issue174WorkflowRuntime.WaitContainer(ctx, id)
}
func (r *issue174WorkflowObservedRuntime) SignalContainer(ctx context.Context, id string) error {
	if err := r.trace.hit("container-signal"); err != nil {
		return err
	}
	return r.issue174WorkflowRuntime.SignalContainer(ctx, id)
}
func (r *issue174WorkflowObservedRuntime) RemoveStoppedContainer(ctx context.Context, id string) error {
	if err := r.trace.hit("container-remove"); err != nil {
		return err
	}
	return r.issue174WorkflowRuntime.RemoveStoppedContainer(ctx, id)
}
func (r *issue174WorkflowObservedRuntime) VerifyContainerAbsent(ctx context.Context, id string) error {
	if err := r.trace.hit("container-absent"); err != nil {
		return err
	}
	return r.issue174WorkflowRuntime.VerifyContainerAbsent(ctx, id)
}
func (r *issue174WorkflowObservedRuntime) Stop(ctx context.Context, id string) error {
	if err := r.trace.hit("database-stop"); err != nil {
		return err
	}
	return r.issue174WorkflowRuntime.Stop(ctx, id)
}
func (r *issue174WorkflowObservedRuntime) InvokeTrackedLiquibaseStep(ctx context.Context, name, dir string, id engineRuntime.StepCaptureIdentity, args []string, limit int64) (engineRuntime.CompleteStepCapture, error) {
	if err := r.trace.hit("invoke"); err != nil {
		return engineRuntime.CompleteStepCapture{}, err
	}
	return r.issue174WorkflowRuntime.InvokeTrackedLiquibaseStep(ctx, name, dir, id, args, limit)
}

type issue174WorkflowStateFS struct {
	statefs.StateFS
	trace *issue174WorkflowTrace
}

func (f *issue174WorkflowStateFS) Snapshot(ctx context.Context, source, target string) error {
	if err := f.trace.hit("snapshot"); err != nil {
		return err
	}
	return f.StateFS.Snapshot(ctx, source, target)
}

type issue174WorkflowDBMS struct {
	dbms.Connector
	trace *issue174WorkflowTrace
}

func (d *issue174WorkflowDBMS) PrepareSnapshot(ctx context.Context, i engineRuntime.Instance) error {
	if err := d.trace.hit("database-prepare"); err != nil {
		return err
	}
	return d.Connector.PrepareSnapshot(ctx, i)
}
func (d *issue174WorkflowDBMS) ResumeSnapshot(ctx context.Context, i engineRuntime.Instance) error {
	if err := d.trace.hit("database-resume"); err != nil {
		return err
	}
	return d.Connector.ResumeSnapshot(ctx, i)
}

func observeIssue174Workflow(m *PrepareService, r *issue174WorkflowRuntime, trace *issue174WorkflowTrace) {
	m.queue = &issue174WorkflowJournal{SQLiteStore: m.queue.(*queue.SQLiteStore), trace: trace}
	m.runtime = &issue174WorkflowObservedRuntime{issue174WorkflowRuntime: r, trace: trace}
	m.statefs = &issue174WorkflowStateFS{StateFS: m.statefs, trace: trace}
	m.dbms = &issue174WorkflowDBMS{Connector: m.dbms, trace: trace}
	base := m.managedAccess
	m.managedAccess = &issue174AccessObserver{verify: func(ctx context.Context, c dbms.ManagedConnection) (dbms.ManagedAccessProof, error) {
		if err := trace.hit("access-verify"); err != nil {
			return dbms.ManagedAccessProof{}, err
		}
		return base.Verify(ctx, c)
	}, ensure: func(ctx context.Context, c dbms.ManagedConnection, p string) error {
		if err := trace.hit("access-password"); err != nil {
			return err
		}
		return base.EnsurePassword(ctx, c, p)
	}}
}

func TestIssue174ConnectedWorkflowRefusals(t *testing.T) {
	for _, purpose := range []string{"working", "plan", "explain"} {
		t.Run(purpose, func(t *testing.T) {
			actualPurpose := "prepare"
			planOnly := purpose == "plan"
			if purpose == "explain" {
				actualPurpose = "cache_explain"
			}
			m, p, job, _, r := newIssue174WorkflowPurpose(t, actualPurpose, planOnly)
			control := &issue174WorkflowTrace{}
			observeIssue174Workflow(m, r, control)
			if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
				t.Fatal("complete boundary control did not pass")
			}
			if len(control.calls) < 20 {
				t.Fatal("control did not reach the connected workflow")
			}
			for index, boundary := range control.calls {
				t.Run(boundary, func(t *testing.T) {
					m, p, job, db, r := newIssue174WorkflowPurpose(t, actualPurpose, planOnly)
					trace := &issue174WorkflowTrace{fail: boundary}
					observeIssue174Workflow(m, r, trace)
					outcome := runIssue174Workflow(t, m, p, job)
					// Get hydrates plan-only output through the queue. That test
					// observation must not masquerade as a worker boundary/retry.
					workerCalls := append([]string(nil), trace.calls...)
					trace.fail = ""
					status, found := m.Get(job)
					if outcome != preparecost.Failed || !found || status.Status != "recovery_required" || status.Result != nil || status.CacheExplainResult != nil || status.Error == nil || status.Error.Details != "" || strings.Contains(status.Error.Message, errIssue174WorkflowRefused.Error()) {
						t.Fatal("refusal became terminal success or leaked private cause", boundary, outcome, status.Error)
					}
					if len(workerCalls) < index+1 || !reflect.DeepEqual(workerCalls[:index+1], control.calls[:index+1]) {
						t.Fatal("refusal did not reach its exact successful prefix", workerCalls, control.calls[:index+1])
					}
					// Only startup proof refusal may perform the existing stop/retire
					// cleanup. Other failures preserve the reached resources for ownership.
					extra := workerCalls[index+1:]
					if len(extra) > 0 && !(boundary == "access-verify:1" && reflect.DeepEqual(extra, []string{"database-stop:1"})) {
						t.Fatal("refusal advanced a later boundary", boundary, extra)
					}
					var terminal int
					if err := db.QueryRow("SELECT count(*) FROM prepare_jobs WHERE job_id=? AND (finished_at IS NOT NULL OR result_json IS NOT NULL OR cache_explain_result_json IS NOT NULL)", job).Scan(&terminal); err != nil || terminal != 0 {
						t.Fatal("refusal persisted terminal success", terminal, err)
					}
				})
			}
		})
	}
}
