// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	context "context"
	"database/sql"
	instanceaccess "github.com/sqlrs/engine-local/internal/instanceaccess"
	managedidentity "github.com/sqlrs/engine-local/internal/managedidentity"
	finalizationcodec "github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	planningcodec "github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	queue "github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	store "github.com/sqlrs/engine-local/internal/store"
	"reflect"
	"strings"
	"testing"
)

// W02/P02/J02: these observers forward existing ports to real SQLite.
// A reached error returns no authority; no production interface is changed.
// See issue174-coverage-program-2026-11-18.md.
type issue174CompletePortsJournal struct{ *issue174WorkflowJournal }

func (q *issue174CompletePortsJournal) AcknowledgeLiquibaseSessionRunnerStop(arg0 context.Context, arg1 queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("journal:AcknowledgeLiquibaseSessionRunnerStop"); err != nil {
		return err
	}
	return q.SQLiteStore.AcknowledgeLiquibaseSessionRunnerStop(arg0, arg1)
}
func (q *issue174CompletePortsJournal) ActivateLiquibaseSessionClone(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 string, arg3 string) error {
	if err := q.trace.hit("journal:ActivateLiquibaseSessionClone"); err != nil {
		return err
	}
	return q.SQLiteStore.ActivateLiquibaseSessionClone(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) ActivatePlanningClone(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 string, arg4 string) error {
	if err := q.trace.hit("journal:ActivatePlanningClone"); err != nil {
		return err
	}
	return q.SQLiteStore.ActivatePlanningClone(arg0, arg1, arg2, arg3, arg4)
}
func (q *issue174CompletePortsJournal) AttachAttemptExecutor(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 string) error {
	if err := q.trace.hit("journal:AttachAttemptExecutor"); err != nil {
		return err
	}
	return q.SQLiteStore.AttachAttemptExecutor(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) AttachLiquibaseSessionRunner(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 string) error {
	if err := q.trace.hit("journal:AttachLiquibaseSessionRunner"); err != nil {
		return err
	}
	return q.SQLiteStore.AttachLiquibaseSessionRunner(arg0, arg1, arg2)
}
func (q *issue174CompletePortsJournal) BindLiquibaseExecution(arg0 context.Context, arg1 string, arg2 queue.LiquibaseExecutionRecord) error {
	if err := q.trace.hit("journal:BindLiquibaseExecution"); err != nil {
		return err
	}
	return q.SQLiteStore.BindLiquibaseExecution(arg0, arg1, arg2)
}
func (q *issue174CompletePortsJournal) CheckLiquibaseProjectionAllocation(arg0 context.Context, arg1 string) error {
	if err := q.trace.hit("journal:CheckLiquibaseProjectionAllocation"); err != nil {
		return err
	}
	return q.SQLiteStore.CheckLiquibaseProjectionAllocation(arg0, arg1)
}
func (q *issue174CompletePortsJournal) CheckLiquibaseProjectionResume(arg0 context.Context, arg1 string) error {
	if err := q.trace.hit("journal:CheckLiquibaseProjectionResume"); err != nil {
		return err
	}
	return q.SQLiteStore.CheckLiquibaseProjectionResume(arg0, arg1)
}
func (q *issue174CompletePortsJournal) CompletePlanning(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 int64, arg4 int64, arg5 int64, arg6 string) error {
	if err := q.trace.hit("journal:CompletePlanning"); err != nil {
		return err
	}
	return q.SQLiteStore.CompletePlanning(arg0, arg1, arg2, arg3, arg4, arg5, arg6)
}
func (q *issue174CompletePortsJournal) CompleteRetainedPlanning(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 int64, arg4 int64, arg5 int64, arg6 string) error {
	if err := q.trace.hit("journal:CompleteRetainedPlanning"); err != nil {
		return err
	}
	return q.SQLiteStore.CompleteRetainedPlanning(arg0, arg1, arg2, arg3, arg4, arg5, arg6)
}
func (q *issue174CompletePortsJournal) ConfirmLiquibaseCapturePruned(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 queue.LiquibaseInvocationRecord, arg3 queue.LiquibaseCapturePruneVerifier, arg4 string) error {
	if err := q.trace.hit("journal:ConfirmLiquibaseCapturePruned"); err != nil {
		return err
	}
	return q.SQLiteStore.ConfirmLiquibaseCapturePruned(arg0, arg1, arg2, arg3, arg4)
}
func (q *issue174CompletePortsJournal) DiscardCancelledLiquibaseSession(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 queue.LiquibaseInvocationRecord, arg3 queue.LiquibaseSessionAbsenceVerifier, arg4 string) error {
	if err := q.trace.hit("journal:DiscardCancelledLiquibaseSession"); err != nil {
		return err
	}
	return q.SQLiteStore.DiscardCancelledLiquibaseSession(arg0, arg1, arg2, arg3, arg4)
}
func (q *issue174CompletePortsJournal) DiscardSelectedLiquibaseFailureSession(arg0 context.Context, arg1 queue.FinalizationSnapshot, arg2 queue.LiquibaseSessionRecord, arg3 queue.LiquibaseSessionAbsenceVerifier, arg4 string) error {
	if err := q.trace.hit("journal:DiscardSelectedLiquibaseFailureSession"); err != nil {
		return err
	}
	return q.SQLiteStore.DiscardSelectedLiquibaseFailureSession(arg0, arg1, arg2, arg3, arg4)
}
func (q *issue174CompletePortsJournal) GetLiquibaseJobBinding(arg0 context.Context, arg1 string) (queue.LiquibaseJobBinding, bool, error) {
	if err := q.trace.hit("journal:GetLiquibaseJobBinding"); err != nil {
		var zero0 queue.LiquibaseJobBinding
		var zero1 bool
		return zero0, zero1, err
	}
	return q.SQLiteStore.GetLiquibaseJobBinding(arg0, arg1)
}
func (q *issue174CompletePortsJournal) LoadContainerJobView(arg0 context.Context, arg1 string) (queue.ContainerJobView, error) {
	if err := q.trace.hit("journal:LoadContainerJobView"); err != nil {
		var zero0 queue.ContainerJobView
		return zero0, err
	}
	return q.SQLiteStore.LoadContainerJobView(arg0, arg1)
}
func (q *issue174CompletePortsJournal) LoadPlanningResult(arg0 context.Context, arg1 string) (queue.PlanningResult, bool, error) {
	if err := q.trace.hit("journal:LoadPlanningResult"); err != nil {
		var zero0 queue.PlanningResult
		var zero1 bool
		return zero0, zero1, err
	}
	return q.SQLiteStore.LoadPlanningResult(arg0, arg1)
}
func (q *issue174CompletePortsJournal) MarkLiquibaseSessionRunnerRunning(arg0 context.Context, arg1 queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("journal:MarkLiquibaseSessionRunnerRunning"); err != nil {
		return err
	}
	return q.SQLiteStore.MarkLiquibaseSessionRunnerRunning(arg0, arg1)
}
func (q *issue174CompletePortsJournal) MarkLiquibaseSessionRunnerStopped(arg0 context.Context, arg1 queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("journal:MarkLiquibaseSessionRunnerStopped"); err != nil {
		return err
	}
	return q.SQLiteStore.MarkLiquibaseSessionRunnerStopped(arg0, arg1)
}
func (q *issue174CompletePortsJournal) NextCloneGeneration(arg0 context.Context, arg1 string) (int, error) {
	if err := q.trace.hit("journal:NextCloneGeneration"); err != nil {
		var zero0 int
		return zero0, err
	}
	return q.SQLiteStore.NextCloneGeneration(arg0, arg1)
}
func (q *issue174CompletePortsJournal) ObserveAttemptExit(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 string, arg4 int, arg5 string) (int64, error) {
	if err := q.trace.hit("journal:ObserveAttemptExit"); err != nil {
		var zero0 int64
		return zero0, err
	}
	return q.SQLiteStore.ObserveAttemptExit(arg0, arg1, arg2, arg3, arg4, arg5)
}
func (q *issue174CompletePortsJournal) PlanBoundPlanningAttempt(arg0 context.Context, arg1 queue.PlanningLaunch) (queue.AttemptRecord, error) {
	if err := q.trace.hit("journal:PlanBoundPlanningAttempt"); err != nil {
		var zero0 queue.AttemptRecord
		return zero0, err
	}
	return q.SQLiteStore.PlanBoundPlanningAttempt(arg0, arg1)
}
func (q *issue174CompletePortsJournal) PlanLiquibaseSession(arg0 context.Context, arg1 queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	if err := q.trace.hit("journal:PlanLiquibaseSession"); err != nil {
		var zero0 queue.LiquibaseSessionRecord
		return zero0, err
	}
	return q.SQLiteStore.PlanLiquibaseSession(arg0, arg1)
}
func (q *issue174CompletePortsJournal) PublishInstanceAndBeginFinalization(arg0 context.Context, arg1 string, arg2 store.InstanceCreate, arg3 managedidentity.RuntimeBinding, arg4 instanceaccess.Operation) (queue.FinalizationSnapshot, error) {
	if err := q.trace.hit("journal:PublishInstanceAndBeginFinalization"); err != nil {
		var zero0 queue.FinalizationSnapshot
		return zero0, err
	}
	return q.SQLiteStore.PublishInstanceAndBeginFinalization(arg0, arg1, arg2, arg3, arg4)
}
func (q *issue174CompletePortsJournal) ReadAttemptObservation(arg0 context.Context, arg1 queue.BoundAttempt) (queue.AttemptObservation, error) {
	if err := q.trace.hit("journal:ReadAttemptObservation"); err != nil {
		var zero0 queue.AttemptObservation
		return zero0, err
	}
	return q.SQLiteStore.ReadAttemptObservation(arg0, arg1)
}
func (q *issue174CompletePortsJournal) ReadLiquibaseCapturePrunePlan(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 queue.LiquibaseInvocationRecord) (*queue.CapturePrunePlan, error) {
	if err := q.trace.hit("journal:ReadLiquibaseCapturePrunePlan"); err != nil {
		var zero0 *queue.CapturePrunePlan
		return zero0, err
	}
	return q.SQLiteStore.ReadLiquibaseCapturePrunePlan(arg0, arg1, arg2)
}
func (q *issue174CompletePortsJournal) ReadPlanningOutputEvidence(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 string) (int64, error) {
	if err := q.trace.hit("journal:ReadPlanningOutputEvidence"); err != nil {
		var zero0 int64
		return zero0, err
	}
	return q.SQLiteStore.ReadPlanningOutputEvidence(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) RecordLiquibaseSessionDisposalDBAbsent(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 queue.CloneAbsenceVerifier, arg3 string) error {
	if err := q.trace.hit("journal:RecordLiquibaseSessionDisposalDBAbsent"); err != nil {
		return err
	}
	return q.SQLiteStore.RecordLiquibaseSessionDisposalDBAbsent(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) RecordPlanningCloneQuiescence(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 string, arg4 string, arg5 string) (int64, error) {
	if err := q.trace.hit("journal:RecordPlanningCloneQuiescence"); err != nil {
		var zero0 int64
		return zero0, err
	}
	return q.SQLiteStore.RecordPlanningCloneQuiescence(arg0, arg1, arg2, arg3, arg4, arg5)
}
func (q *issue174CompletePortsJournal) RecordPlanningDBRetention(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 instanceaccess.Operation, arg4 func(context.Context, queue.PlanningRecoverySnapshot, instanceaccess.Operation) error, arg5 string) (int64, error) {
	if err := q.trace.hit("journal:RecordPlanningDBRetention"); err != nil {
		var zero0 int64
		return zero0, err
	}
	return q.SQLiteStore.RecordPlanningDBRetention(arg0, arg1, arg2, arg3, arg4, arg5)
}
func (q *issue174CompletePortsJournal) RecordVerifiedPlanningCapture(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 queue.PlanningCaptureProof, arg4 string) (int64, error) {
	if err := q.trace.hit("journal:RecordVerifiedPlanningCapture"); err != nil {
		var zero0 int64
		return zero0, err
	}
	return q.SQLiteStore.RecordVerifiedPlanningCapture(arg0, arg1, arg2, arg3, arg4)
}
func (q *issue174CompletePortsJournal) ReleasePlanningClone(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 queue.CloneAbsenceVerifier) error {
	if err := q.trace.hit("journal:ReleasePlanningClone"); err != nil {
		return err
	}
	return q.SQLiteStore.ReleasePlanningClone(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) RequestAttemptCreate(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int) error {
	if err := q.trace.hit("journal:RequestAttemptCreate"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestAttemptCreate(arg0, arg1, arg2)
}
func (q *issue174CompletePortsJournal) RequestAttemptStart(arg0 context.Context, arg1 queue.AttemptRecord, arg2 int, arg3 string) error {
	if err := q.trace.hit("journal:RequestAttemptStart"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestAttemptStart(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) RequestLiquibaseSessionCancellation(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 queue.LiquibaseInvocationRecord, arg3 string) error {
	if err := q.trace.hit("journal:RequestLiquibaseSessionCancellation"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestLiquibaseSessionCancellation(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) RequestLiquibaseSessionRunnerCreate(arg0 context.Context, arg1 queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("journal:RequestLiquibaseSessionRunnerCreate"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestLiquibaseSessionRunnerCreate(arg0, arg1)
}
func (q *issue174CompletePortsJournal) RequestLiquibaseSessionRunnerStart(arg0 context.Context, arg1 queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("journal:RequestLiquibaseSessionRunnerStart"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestLiquibaseSessionRunnerStart(arg0, arg1)
}
func (q *issue174CompletePortsJournal) RequestLiquibaseSessionRunnerStop(arg0 context.Context, arg1 queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("journal:RequestLiquibaseSessionRunnerStop"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestLiquibaseSessionRunnerStop(arg0, arg1)
}
func (q *issue174CompletePortsJournal) RetireLiquibaseSessionPrivateCapture(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 queue.LiquibaseSessionAbsenceVerifier, arg3 string) error {
	if err := q.trace.hit("journal:RetireLiquibaseSessionPrivateCapture"); err != nil {
		return err
	}
	return q.SQLiteStore.RetireLiquibaseSessionPrivateCapture(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) SaveLiquibaseSessionCancellationDisposal(arg0 context.Context, arg1 queue.LiquibaseSessionRecord, arg2 queue.LiquibaseInvocationRecord, arg3 string) error {
	if err := q.trace.hit("journal:SaveLiquibaseSessionCancellationDisposal"); err != nil {
		return err
	}
	return q.SQLiteStore.SaveLiquibaseSessionCancellationDisposal(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) SaveLiquibaseSessionFailureDisposal(arg0 context.Context, arg1 queue.FinalizationSnapshot, arg2 queue.LiquibaseSessionRecord, arg3 string) error {
	if err := q.trace.hit("journal:SaveLiquibaseSessionFailureDisposal"); err != nil {
		return err
	}
	return q.SQLiteStore.SaveLiquibaseSessionFailureDisposal(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) SavePlanningDecision(arg0 context.Context, arg1 string, arg2 planningcodec.Decision, arg3 string) (string, string, error) {
	if err := q.trace.hit("journal:SavePlanningDecision"); err != nil {
		var zero0 string
		var zero1 string
		return zero0, zero1, err
	}
	return q.SQLiteStore.SavePlanningDecision(arg0, arg1, arg2, arg3)
}
func (q *issue174CompletePortsJournal) SavePlanningResult(arg0 context.Context, arg1 string, arg2 int, arg3 string, arg4 []planningcodec.Changeset, arg5 string) (string, error) {
	if err := q.trace.hit("journal:SavePlanningResult"); err != nil {
		var zero0 string
		return zero0, err
	}
	return q.SQLiteStore.SavePlanningResult(arg0, arg1, arg2, arg3, arg4, arg5)
}
func (q *issue174CompletePortsJournal) SelectLiquibaseJobFailure(arg0 context.Context, arg1 string, arg2 finalizationcodec.Outcome, arg3 string) (queue.FinalizationSnapshot, error) {
	if err := q.trace.hit("journal:SelectLiquibaseJobFailure"); err != nil {
		var zero0 queue.FinalizationSnapshot
		return zero0, err
	}
	return q.SQLiteStore.SelectLiquibaseJobFailure(arg0, arg1, arg2, arg3)
}

func newIssue174PortScenario(t *testing.T, kind string) (*PrepareService, preparedRequest, string, *sql.DB, *issue174WorkflowRuntime) {
	t.Helper()
	if kind == "fresh" {
		return newIssue174FreshWorkflow(t)
	}
	purpose := "prepare"
	if kind == "explain" {
		purpose = "cache_explain"
	}
	m, p, job, db, r := newIssue174WorkflowPurpose(t, purpose, kind == "plan")
	if kind == "hit" {
		if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
			t.Fatal("real full-cache prerequisite failed")
		}
		job += "-port-hit"
		p = admitIssue174WorkflowAgain(t, m, p, job, "prepare")
	}
	if kind == "failure" {
		r.childExitAt, r.childExitCode = 1, 7
	}
	return m, p, job, db, r
}

// The cancellation request is saved by its real normal writer before signalling
// the registered worker. Public cancellation admission is independently covered
// by W03; here failures target only the worker's reached journal consumers.
func runIssue174PortScenario(t *testing.T, m *PrepareService, p preparedRequest, job, kind string, r *issue174WorkflowRuntime) preparecost.Outcome {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if kind == "cancelled" {
		r.afterInvoke = func(engineRuntime.StepCaptureIdentity) {
			if r.invocations != 1 {
				return
			}
			q := m.queue.(*issue174CompletePortsJournal)
			_, err := q.SQLiteStore.RequestJobCancellation(ctx, job, m.normalTimestamp())
			if err != nil {
				t.Fatal("normal cancellation prerequisite failed", err)
			}
			cancel()
		}
	}
	runner := m.registerRunner(job, cancel)
	defer func() { close(runner.done); m.unregisterRunner(job) }()
	return (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, runner, p, job)
}

func observeIssue174CompletePorts(m *PrepareService, r *issue174WorkflowRuntime, trace *issue174WorkflowTrace) {
	observeIssue174Workflow(m, r, trace)
	m.queue = &issue174CompletePortsJournal{m.queue.(*issue174WorkflowJournal)}
}

func TestIssue174CompleteWorkerJournalPortRefusals(t *testing.T) {
	for _, kind := range []string{"working", "plan", "explain", "hit", "fresh", "failure", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			m, p, job, _, r := newIssue174PortScenario(t, kind)
			control := &issue174WorkflowTrace{}
			observeIssue174CompletePorts(m, r, control)
			outcome := runIssue174PortScenario(t, m, p, job, kind, r)
			calls := append([]string(nil), control.calls...)
			status, found := m.Get(job)
			want := preparecost.Succeeded
			statusWant := StatusSucceeded
			if kind == "failure" {
				want, statusWant = preparecost.Failed, StatusFailed
			}
			if kind == "cancelled" {
				want, statusWant = preparecost.Cancelled, StatusFailed
			}
			if outcome != want || !found || status.Status != statusWant || status.FinishedAt == nil {
				t.Fatal("complete normal-port control failed", kind, outcome, status.Error)
			}
			maxInvocations, maxStarts := r.invocations, r.starts
			observed := 0
			for index, boundary := range calls {
				if !strings.HasPrefix(boundary, "journal:") {
					continue
				} // Existing W02 qualifies the earlier observing adapter.
				observed++
				t.Run(boundary, func(t *testing.T) {
					m, p, job, db, r := newIssue174PortScenario(t, kind)
					trace := &issue174WorkflowTrace{fail: boundary}
					observeIssue174CompletePorts(m, r, trace)
					outcome := runIssue174PortScenario(t, m, p, job, kind, r)
					workerCalls := append([]string(nil), trace.calls...)
					trace.fail = ""
					status, found := m.Get(job)
					if outcome != preparecost.Failed || !found || status.Status != "recovery_required" || status.FinishedAt != nil || status.Result != nil || status.CacheExplainResult != nil || status.Error == nil || status.Error.Details != "" || strings.Contains(status.Error.Message, errIssue174WorkflowRefused.Error()) {
						t.Fatal("refused journal port granted terminal outcome or leaked private cause", boundary, outcome, status.Error)
					}
					if len(workerCalls) != index+1 || !reflect.DeepEqual(workerCalls, calls[:index+1]) {
						t.Fatal("journal refusal missed its exact prefix or advanced", boundary, workerCalls, calls[:index+1])
					}
					if r.invocations > maxInvocations || r.starts > maxStarts {
						t.Fatal("journal refusal repeated native SQL or allocated a replacement database")
					}
					var terminal int
					if err := db.QueryRow("SELECT count(*) FROM prepare_jobs WHERE job_id=? AND (finished_at IS NOT NULL OR result_json IS NOT NULL OR cache_explain_result_json IS NOT NULL)", job).Scan(&terminal); err != nil || terminal != 0 {
						t.Fatal("journal refusal persisted terminal success", err)
					}
				})
			}
			if observed == 0 {
				t.Fatal("control reached no additional journal port")
			}
		})
	}
}
