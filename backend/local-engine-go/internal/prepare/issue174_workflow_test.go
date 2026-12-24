// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// W01–W03/P01 in issue174-coverage-program-2026-11-18.md connect the actual
// SQLite/access/filesystem writers. Runtime and native access are observed;
// these tests do not claim that PostgreSQL or Liquibase executed natively.
type issue174WorkflowRuntime struct {
	*fakeRuntime
	t                                             *testing.T
	db                                            *sql.DB
	containers                                    map[string]engineRuntime.ContainerInspection
	names                                         map[string]string
	databases                                     map[string]engineRuntime.Instance
	starts, invocations, verifications, passwords int
	output                                        string
	childExitAt, childExitCode, uncertainAt       int
	afterInvoke                                   func(engineRuntime.StepCaptureIdentity)
}

// The ordinary first child uses an idle-only response; later children consume
// the existing combined idle/prune response through the bounded transport.
type issue174WorkflowCaptureTransport struct{ *combinedCoordinatorTransport }

func (r *issue174WorkflowCaptureTransport) Run(ctx context.Context, name string, args []string, input *string) (string, error) {
	if len(args) > 0 && args[0] == "exec" {
		return "sqlrs-step-idle-v1\n", nil
	}
	return r.combinedCoordinatorTransport.Run(ctx, name, args, input)
}

func issue174WorkflowDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func (r *issue174WorkflowRuntime) InitManagedBase(_ context.Context, req engineRuntime.ManagedInitRequest) error {
	// Real owned bytes allow independent copy/snapshot checks. The access
	// journal, rather than this fixture file, supplies identity provenance.
	return os.WriteFile(filepath.Join(req.DataDir, "workflow-data"), []byte("owned baseline\n"), 0600)
}

func (r *issue174WorkflowRuntime) StartManaged(_ context.Context, req engineRuntime.ManagedStartRequest) (engineRuntime.Instance, error) {
	r.starts++
	id := fmt.Sprintf("%064x", r.starts)
	binding := managedidentity.RuntimeBinding{IdentityBinding: req.Identity, PhysicalIdentity: req.PhysicalIdentity, RuntimeRef: id}
	i := engineRuntime.Instance{ID: id, Host: "127.0.0.1", Port: 5432, Binding: binding}
	r.databases[id] = i
	return i, nil
}

func (r *issue174WorkflowRuntime) InspectManaged(_ context.Context, b managedidentity.RuntimeBinding) (engineRuntime.Instance, error) {
	i, found := r.databases[b.RuntimeRef]
	if !found || i.Binding != b {
		return engineRuntime.Instance{}, fmt.Errorf("workflow runtime identity absent")
	}
	return i, nil
}

func (r *issue174WorkflowRuntime) Stop(_ context.Context, id string) error {
	delete(r.databases, id)
	return nil
}

func (r *issue174WorkflowRuntime) StopManaged(ctx context.Context, binding managedidentity.RuntimeBinding) error {
	if _, err := r.InspectManaged(ctx, binding); err != nil {
		return err
	}
	return r.Stop(ctx, binding.RuntimeRef)
}

func (r *issue174WorkflowRuntime) CreateContainer(_ context.Context, req engineRuntime.RunRequest) (string, error) {
	id := fmt.Sprintf("%064x", 100+len(r.names))
	r.names[req.Name] = id
	r.containers[id] = engineRuntime.ContainerInspection{ID: id, Status: "created"}
	return id, nil
}

func (r *issue174WorkflowRuntime) StartContainer(_ context.Context, id string) error {
	i := r.containers[id]
	i.Status = "running"
	r.containers[id] = i
	return nil
}

func (r *issue174WorkflowRuntime) WaitContainer(_ context.Context, id string) (string, int, error) {
	i := r.containers[id]
	i.Status = "exited"
	r.containers[id] = i
	return "", 0, nil
}

func (r *issue174WorkflowRuntime) InspectNamedContainer(ctx context.Context, name string) (engineRuntime.ContainerInspection, bool, error) {
	i, found := r.containers[r.names[name]]
	if !found {
		return i, false, nil
	}
	// Forward the exact persisted identity as the observed parent labels.
	var session, config, helper string
	var generation int
	err := r.db.QueryRowContext(ctx, `SELECT session_id,runner_config_digest,capture_helper_digest,worker_generation FROM prepare_liquibase_sessions WHERE planned_runner_name=? AND runner_id=?`, name, i.ID).Scan(&session, &config, &helper, &generation)
	if err == nil {
		i.SessionID, i.RunnerConfigDigest, i.CaptureHelperDigest = session, config, helper
		i.WorkerGeneration = fmt.Sprint(generation)
	} else if err != sql.ErrNoRows {
		return i, false, err
	}
	return i, true, nil
}

func (r *issue174WorkflowRuntime) SignalContainer(_ context.Context, id string) error {
	i := r.containers[id]
	i.Status = "exited"
	r.containers[id] = i
	return nil
}

func (r *issue174WorkflowRuntime) RemoveStoppedContainer(_ context.Context, id string) error {
	if r.containers[id].Status != "exited" {
		return fmt.Errorf("workflow attempted live parent removal")
	}
	delete(r.containers, id)
	return nil
}

func (r *issue174WorkflowRuntime) VerifyContainerAbsent(_ context.Context, id string) error {
	if _, found := r.containers[id]; found {
		return fmt.Errorf("workflow parent remains")
	}
	if _, found := r.databases[id]; found {
		return fmt.Errorf("workflow database remains")
	}
	return nil
}

func (r *issue174WorkflowRuntime) ReadCompleteLiquibaseOutput(ctx context.Context, name, id, _ string, want engineRuntime.CaptureIdentity, _ int64) (engineRuntime.CompleteCapture, error) {
	if r.names[name] != id || r.containers[id].Status != "exited" {
		return engineRuntime.CompleteCapture{}, fmt.Errorf("planner capture preceded stopped identity")
	}
	snapshot, found, err := queueForIssue174Workflow(r.t, r.db).LoadPlanningAttempt(ctx, want.JobID, want.AttemptNo)
	if err != nil || !found || snapshot.Attempt.ExecutorID != id || snapshot.Attempt.ExecutionDigest != want.ExecutionDigest || snapshot.Capture.HelperDigest != want.HelperDigest {
		return engineRuntime.CompleteCapture{}, fmt.Errorf("planner capture changed binding")
	}
	return engineRuntime.CompleteCapture{Stdout: []byte(r.output), StdoutDigest: issue174WorkflowDigest([]byte(r.output)), StderrDigest: issue174WorkflowDigest(nil)}, nil
}

func queueForIssue174Workflow(t *testing.T, db *sql.DB) *queue.SQLiteStore {
	t.Helper()
	q, err := queue.New(db)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func (r *issue174WorkflowRuntime) ReadLiquibaseSessionReadiness(ctx context.Context, name string, want engineRuntime.SessionReadinessIdentity) (engineRuntime.SessionReadiness, error) {
	i, found, err := r.InspectNamedContainer(ctx, name)
	if err != nil || !found || i.ID != want.RunnerID || i.SessionID != want.SessionID || i.RunnerConfigDigest != want.RunnerConfigDigest || i.CaptureHelperDigest != want.HelperDigest || i.WorkerGeneration != fmt.Sprint(want.WorkerGeneration) {
		return engineRuntime.SessionReadiness{}, fmt.Errorf("workflow readiness changed identity")
	}
	return engineRuntime.SessionReadiness{ReadyDigest: issue174WorkflowDigest([]byte(want.SessionID)), ReadyBytes: 128}, nil
}

func (r *issue174WorkflowRuntime) InvokeTrackedLiquibaseStep(ctx context.Context, name, _ string, id engineRuntime.StepCaptureIdentity, _ []string, limit int64) (engineRuntime.CompleteStepCapture, error) {
	r.invocations++
	if r.uncertainAt == r.invocations {
		return engineRuntime.CompleteStepCapture{}, fmt.Errorf("controlled transport outcome unavailable")
	}
	var admitted int
	err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM prepare_liquibase_invocations i JOIN prepare_step_attempts a USING(job_id,task_id,attempt_no) WHERE i.session_id=? AND i.invocation_ref=? AND a.job_id=? AND a.task_id=? AND a.attempt_no=? AND a.execution_digest=? AND i.complete_at IS NULL`, id.SessionID, id.InvocationRef, id.JobID, id.TaskID, id.AttemptNo, id.ExecutionDigest).Scan(&admitted)
	if err != nil || admitted != 1 {
		r.t.Fatalf("workflow child lacks exact admitted intent: count=%d error=%v", admitted, err)
	}
	exit := 0
	if r.childExitAt == r.invocations {
		exit = r.childExitCode
	}
	wire, err := combinedCoordinatorArchive(id, exit)
	if err != nil {
		return engineRuntime.CompleteStepCapture{}, err
	}
	transport := &issue174WorkflowCaptureTransport{&combinedCoordinatorTransport{identity: id, name: name, wire: wire}}
	// Obtain opaque combined-prune evidence from the actual runtime reader;
	// the observing transport does not claim real process/SQL execution.
	capture, err := engineRuntime.NewDocker(engineRuntime.Options{Runner: transport}).ReadCompleteLiquibaseStepOutput(ctx, name, id.RunnerID, "", id, limit)
	if err != nil {
		r.t.Fatal("controlled complete step read failed", err)
	}
	if r.afterInvoke != nil {
		r.afterInvoke(id)
	}
	return capture, nil
}

func (r *issue174WorkflowRuntime) VerifyLiquibaseCapturePruned(context.Context, string, engineRuntime.StepCaptureIdentity) error {
	return fmt.Errorf("unexpected duplicate capture observation")
}

func newIssue174Workflow(t *testing.T) (*PrepareService, preparedRequest, string, *sql.DB, *issue174WorkflowRuntime) {
	return newIssue174WorkflowPurpose(t, "prepare", false)
}

func newIssue174WorkflowPurpose(t *testing.T, purpose string, planOnly bool) (*PrepareService, preparedRequest, string, *sql.DB, *issue174WorkflowRuntime) {
	t.Helper()
	planOnly = planOnly || purpose == "cache_explain"
	m, base, db, _, _ := managedExecutionFixture(t)
	project := filepath.Join(m.stateStoreRoot, "workflow-project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	const changes = "--liquibase formatted sql\n--changeset sqlrs:1\nSELECT 1;\n--changeset sqlrs:2\nSELECT 2;\n--changeset sqlrs:3\nSELECT 3;\n"
	if err := os.WriteFile(filepath.Join(project, "changelog.sql"), []byte(changes), 0600); err != nil {
		t.Fatal(err)
	}
	resolver := &mainPathImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "latest", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: "sha256:" + strings.Repeat("c", 64), DigestRef: "liquibase/liquibase@sha256:" + strings.Repeat("c", 64)}}
	m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: &costTrimImageRuntime{}, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "workflow-bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "workflow-materialized")}
	p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, PlanOnly: planOnly, LiquibaseArgs: []string{"update", "--changelog-file", "changelog.sql"}})
	if err != nil {
		t.Fatal(err)
	}
	p.managed, p.resolvedImageID = base.managed, base.resolvedImageID
	job := queue.JobRecord{JobID: "issue174-workflow", Status: StatusQueued, Purpose: purpose, PlanOnly: planOnly, PrepareKind: "lb", ImageID: p.request.ImageID, PrepareArgsNormalized: &p.argsNormalized, ResolvedImageID: p.resolvedImageID, LineageRef: p.managed.LineageRef, IdentityDigest: p.managed.IdentityDigest, CreatedAt: "2026-11-18T00:00:00Z"}
	if err := m.admitContainerLiquibase(t.Context(), job, p); err != nil {
		t.Fatal(err)
	}
	r := &issue174WorkflowRuntime{fakeRuntime: &fakeRuntime{}, t: t, db: db, containers: map[string]engineRuntime.ContainerInspection{}, names: map[string]string{}, databases: map[string]engineRuntime.Instance{}, output: "-- Changeset changelog.sql::1::sqlrs\nSELECT 1;\n-- Changeset changelog.sql::2::sqlrs\nSELECT 2;\n-- Changeset changelog.sql::3::sqlrs\nSELECT 3;\n"}
	m.runtime = r
	m.statefs = statefs.NewManager(statefs.Options{Backend: "copy", StateStoreRoot: m.stateStoreRoot})
	m.managedAccess = &issue174AccessObserver{verify: func(ctx context.Context, c dbms.ManagedConnection) (dbms.ManagedAccessProof, error) {
		r.verifications++
		if _, err := r.InspectManaged(ctx, c.Binding); err != nil || len(c.Password) != 64 {
			t.Fatal("verification lost owned runtime/credential")
		}
		return dbms.ManagedAccessProof{Binding: c.Binding}, nil
	}, ensure: func(ctx context.Context, c dbms.ManagedConnection, password string) error {
		r.passwords++
		if _, err := r.InspectManaged(ctx, c.Binding); err != nil || len(c.Password) != 64 || len(password) != 64 || c.Password == password {
			t.Fatal("activation lost exact old/new access")
		}
		return nil
	}}
	return m, p, job.JobID, db, r
}

func TestIssue174ConnectedPlanningOutcomes(t *testing.T) {
	for _, variant := range []string{"plan", "empty-plan", "explain", "empty-explain"} {
		t.Run(variant, func(t *testing.T) {
			purpose := "prepare"
			planOnly := strings.Contains(variant, "plan")
			if !planOnly {
				purpose = "cache_explain"
			}
			m, p, job, db, r := newIssue174WorkflowPurpose(t, purpose, planOnly)
			if strings.HasPrefix(variant, "empty-") {
				r.output = ""
			}
			runner := m.registerRunner(job, func() {})
			defer func() { close(runner.done); m.unregisterRunner(job) }()
			outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(t.Context(), runner, p, job)
			status, found := m.Get(job)
			if outcome != preparecost.Succeeded || !found || status.Status != StatusSucceeded || status.Result != nil {
				t.Fatal("planning-only outcome did not finalize", outcome, status.Error)
			}
			if !planOnly && (status.CacheExplainResult == nil || status.CacheExplainResult.Decision != "miss") {
				t.Fatal("missing actual explanation result")
			}
			if r.starts != 1 || r.invocations != 0 || r.passwords != 0 || len(r.containers) != 0 || len(r.databases) != 0 {
				t.Fatal("planning-only allocated SQL/publication resources")
			}
			for _, table := range []string{"prepare_liquibase_sessions", "instances", "prepare_liquibase_capture_slots"} {
				var count int
				if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil {
					t.Fatal(err)
				}
				if count != 0 {
					t.Fatal("planning-only retained later resources", table, count)
				}
			}
			var kind string
			if err := db.QueryRow("SELECT outcome_kind FROM prepare_liquibase_job_finalizations WHERE job_id=?", job).Scan(&kind); err != nil {
				t.Fatal(err)
			}
			want := "cache_explain_success"
			if planOnly {
				want = "plan_success"
			}
			if kind != want {
				t.Fatal("wrong durable outcome", kind, want)
			}
		})
	}
}

func TestIssue174ConnectedWorkflow(t *testing.T) {
	m, p, job, db, r := newIssue174Workflow(t)
	runner := m.registerRunner(job, func() {})
	defer func() { close(runner.done); m.unregisterRunner(job) }()
	outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(t.Context(), runner, p, job)
	status, found := m.Get(job)
	if outcome != preparecost.Succeeded || !found || status.Status != StatusSucceeded || status.Result == nil {
		t.Fatal("connected workflow did not complete", outcome, status.Error)
	}
	if r.starts != 1 || r.invocations != 3 || r.passwords != 1 || r.verifications < 6 || len(r.containers) != 0 || len(r.databases) != 1 {
		t.Fatal("wrong complete flow", r.starts, r.invocations, r.passwords, r.verifications, len(r.containers), len(r.databases))
	}
	states, err := m.store.ListStates(t.Context(), store.StateFilters{})
	if err != nil || len(states) != 3 {
		t.Fatal("missing published states", len(states), err)
	}
	for _, entry := range states {
		dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, entry.StateID)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
		if err != nil || string(data) != "owned baseline\n" {
			t.Fatal("published snapshot lost independently checked owned bytes", entry.StateID, err)
		}
	}
	var published, slots, retired int
	if err := db.QueryRow(`SELECT count(*) FROM prepare_step_attempts WHERE job_id=? AND resolution='published'`, job).Scan(&published); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM prepare_liquibase_capture_slots WHERE job_id=?`, job).Scan(&slots); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=? AND retired_at IS NOT NULL`, job).Scan(&retired); err != nil {
		t.Fatal(err)
	}
	if published != 3 || slots != 0 || retired != 1 {
		t.Fatal("incomplete durable handoff", published, slots, retired)
	}
}

func runIssue174Workflow(t *testing.T, m *PrepareService, p preparedRequest, job string) preparecost.Outcome {
	t.Helper()
	runner := m.registerRunner(job, func() {})
	defer func() { close(runner.done); m.unregisterRunner(job) }()
	return (&jobCoordinator{m: m}).runObservedContainerLiquibase(t.Context(), runner, p, job)
}

// Re-admit unchanged immutable input under another actual job. No planning,
// state, binding, seal or outcome row is synthesized for the cache control.
func admitIssue174WorkflowAgain(t *testing.T, m *PrepareService, p preparedRequest, job, purpose string) preparedRequest {
	t.Helper()
	request := p.request
	request.PlanOnly = purpose == "cache_explain"
	fresh, err := m.prepareRequest(request)
	if err != nil {
		t.Fatal(err)
	}
	fresh.managed, fresh.resolvedImageID = p.managed, p.resolvedImageID
	p = fresh
	record := queue.JobRecord{JobID: job, Status: StatusQueued, Purpose: purpose, PlanOnly: p.request.PlanOnly, PrepareKind: "lb", ImageID: p.request.ImageID, PrepareArgsNormalized: &p.argsNormalized, ResolvedImageID: p.resolvedImageID, LineageRef: p.managed.LineageRef, IdentityDigest: p.managed.IdentityDigest, CreatedAt: m.normalTimestamp()}
	if err := m.admitContainerLiquibase(t.Context(), record, p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestIssue174ConnectedCacheHit(t *testing.T) {
	for _, purpose := range []string{"prepare", "cache_explain"} {
		t.Run(purpose, func(t *testing.T) {
			m, p, job, db, r := newIssue174Workflow(t)
			if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
				t.Fatal("cold cache prerequisite did not complete")
			}
			cold, _ := m.Get(job)
			if cold.Result == nil {
				t.Fatal("cold cache prerequisite lacks result")
			}
			second := job + "-hit"
			p = admitIssue174WorkflowAgain(t, m, p, second, purpose)
			if runIssue174Workflow(t, m, p, second) != preparecost.Succeeded {
				status, _ := m.Get(second)
				t.Fatal("exact cache hit did not complete", status.Error)
			}
			status, found := m.Get(second)
			if !found || status.Status != StatusSucceeded || r.invocations != 3 {
				t.Fatal("cache hit repeated SQL or failed")
			}
			var sessions int
			if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=?", second).Scan(&sessions); err != nil {
				t.Fatal(err)
			}
			if sessions != 0 || len(r.containers) != 0 {
				t.Fatal("full cache started a working session")
			}
			if purpose == "cache_explain" {
				if status.Result != nil || status.CacheExplainResult == nil || status.CacheExplainResult.Decision != "hit" || status.CacheExplainResult.MatchedStateID != cold.Result.StateID || r.starts != 2 || len(r.databases) != 1 {
					t.Fatal("cache explanation lost exact existing state")
				}
			} else {
				if status.Result == nil || status.Result.StateID != cold.Result.StateID || r.starts != 3 || r.passwords != 2 || len(r.databases) != 2 {
					t.Fatal("cache result replaced state or retained preview DB")
				}
			}
		})
	}
}

func TestIssue174ConnectedPartialCache(t *testing.T) {
	m, p, job, db, r := newIssue174Workflow(t)
	if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
		t.Fatal("cold prefix prerequisite failed")
	}
	status, _ := m.Get(job)
	if status.Result == nil {
		t.Fatal("cold prefix prerequisite lacks result")
	}
	deletes, err := deletion.NewManager(deletion.Options{StateDeletionFence: m.GuardStateDeletion, Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot})
	if err != nil {
		t.Fatal(err)
	}
	removed, found, err := deletes.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
	if err != nil || !found || removed.Outcome != deletion.OutcomeDeleted {
		t.Fatal("owned instance deletion failed", err)
	}
	removed, found, err = deletes.DeleteState(t.Context(), status.Result.StateID, deletion.DeleteOptions{})
	if err != nil || !found || removed.Outcome != deletion.OutcomeDeleted {
		t.Fatal("owned final-state deletion failed", err)
	}
	second := job + "-partial"
	p = admitIssue174WorkflowAgain(t, m, p, second, "prepare")
	if runIssue174Workflow(t, m, p, second) != preparecost.Succeeded {
		next, _ := m.Get(second)
		t.Fatal("partial cache did not complete", next.Error)
	}
	next, found := m.Get(second)
	if !found || next.Result == nil || next.Result.StateID != status.Result.StateID || r.invocations != 4 || r.starts != 3 || len(r.containers) != 0 || len(r.databases) != 1 {
		t.Fatal("partial cache repeated prefix or replaced working database", r.starts, r.invocations)
	}
	var tasks, children, disposed int
	if err := db.QueryRow(`SELECT count(*) FROM prepare_tasks WHERE job_id=? AND type='state_execute' AND status='succeeded'`, second).Scan(&tasks); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM prepare_liquibase_invocations WHERE job_id=?`, second).Scan(&children); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM prepare_liquibase_planning_db_ownership WHERE job_id=? AND disposal_evidence_id IS NOT NULL AND disposed_at IS NOT NULL`, second).Scan(&disposed); err != nil {
		t.Fatal(err)
	}
	if tasks != 3 || children != 1 || disposed != 1 {
		t.Fatal("partial cache lost exact suffix or preview disposal", tasks, children, disposed)
	}
}
