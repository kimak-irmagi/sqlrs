// Audited reuse: approved issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// NW07–NW09: issue174-worker-continuation-2026-11-17.md. These tests
// qualify worker decisions and adapter order, not native proof or SQL settlement.
var errIssue174Continuation = errors.New("private continuation boundary refused")

// Admission observations forward every successful call to the actual SQLite
// store. A planning-read refusal is the positive control for completed binding.
type issue174AdmissionJournal struct {
	*queue.SQLiteStore
	fault          string
	running, reads int
}

func (q *issue174AdmissionJournal) UpdateJob(ctx context.Context, id string, u queue.JobUpdate) error {
	if u.Status != nil && *u.Status == StatusRunning {
		q.running++
		if q.fault == "running-write" {
			return errIssue174Continuation
		}
	}
	return q.SQLiteStore.UpdateJob(ctx, id, u)
}
func (q *issue174AdmissionJournal) GetLiquibaseExecutionForJob(ctx context.Context, id string) (queue.LiquibaseExecutionRecord, bool, error) {
	q.reads++
	if q.fault == "binding-read" || q.reads == 2 {
		return queue.LiquibaseExecutionRecord{}, false, errIssue174Continuation
	}
	return q.SQLiteStore.GetLiquibaseExecutionForJob(ctx, id)
}

// A narrowed Store deliberately lacks normal capabilities while still saving
// the real nonterminal pause. Unexpected runtime effects hit nil capabilities.
type issue174NarrowQueue struct{ queue.Store }
type issue174AdmissionRuntime struct {
	normalLiquibaseRuntime
	engineRuntime.Runtime
}

func TestIssue174NormalWorkerAdmissionRefusal(t *testing.T) {
	for _, fault := range []string{"journal-capability", "runtime-capability", "managed-identity", "running-write", "binding-read", "planning-read"} {
		t.Run(fault, func(t *testing.T) {
			m, p, job, _, _ := costTrimBindingFixture(t)
			base := m.queue.(*queue.SQLiteStore)
			q := &issue174AdmissionJournal{SQLiteStore: base, fault: fault}
			m.queue = q
			m.runtime = &issue174AdmissionRuntime{}
			switch fault {
			case "journal-capability":
				m.queue = &issue174NarrowQueue{Store: base}
			case "runtime-capability":
				m.runtime = &fakeRuntime{}
			case "managed-identity":
				p.managed.IdentityDigest = ""
			}
			admitted, found, err := base.GetLiquibaseJobBinding(t.Context(), job.JobID)
			if err != nil || !found {
				t.Fatal("admitted input missing", err)
			}
			manifest, err := m.containerLiquibase.Sources.ReadManifest(inputbundle.BundleRef{ManifestDigest: admitted.BundleManifestDigest})
			if err != nil {
				t.Fatal(err)
			}
			locator := filepath.Join(m.stateStoreRoot, "jobs", job.JobID, "retained-locator")
			if err := os.MkdirAll(filepath.Dir(locator), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(locator, []byte("owned locator"), 0600); err != nil {
				t.Fatal(err)
			}
			recorder := preparecost.NewRecorder(true, 1)
			ctx, finish := preparecost.Start(preparecost.WithRecorder(t.Context(), recorder), preparecost.Worker)
			outcome := (&jobCoordinator{m: m}).runObservedContainerLiquibase(ctx, &jobRunner{}, p, job.JobID)
			finish(outcome)
			report := recorder.Finish()
			if outcome != preparecost.Failed || !report.Complete || len(report.Spans) == 0 || report.Spans[0].Outcome != preparecost.Failed {
				t.Fatal("pause became success or invalid cost evidence", outcome, report)
			}
			wantRunning, wantReads := 0, 0
			switch fault {
			case "running-write":
				wantRunning = 1
			case "binding-read":
				wantRunning, wantReads = 1, 1
			case "planning-read":
				wantRunning, wantReads = 1, 2
			}
			if q.running != wantRunning || q.reads != wantReads {
				t.Fatal("wrong reached boundary or retry", q.running, q.reads)
			}
			if len(m.liquibase.(*fakeLiquibaseRunner).runs) != 0 || len(m.psql.(*fakePsqlRunner).runs) != 0 {
				t.Fatal("normal admission refusal fell back to a host SQL runner")
			}
			saved, found, err := base.GetJob(t.Context(), job.JobID)
			if err != nil || !found || saved.Status != "recovery_required" || saved.FinishedAt != nil || saved.ResultJSON != nil || saved.CacheExplainResultJSON != nil || saved.ErrorJSON == nil {
				t.Fatal("pause changed terminal state", saved, err)
			}
			var problem ErrorResponse
			if err := json.Unmarshal([]byte(*saved.ErrorJSON), &problem); err != nil {
				t.Fatal(err)
			}
			if problem.Code != "recovery_required" || problem.Message != "Liquibase work requires reconciliation" || problem.Details != "" || strings.Contains(*saved.ErrorJSON, errIssue174Continuation.Error()) {
				t.Fatal("pause disclosed private cause", problem)
			}
			events, err := base.ListEventsSince(t.Context(), job.JobID, 0)
			if err != nil {
				t.Fatal(err)
			}
			wantEvents := 1
			if fault == "binding-read" || fault == "planning-read" {
				wantEvents = 2
			}
			if len(events) != wantEvents {
				t.Fatal("wrong public event sequence", events)
			}
			for i, e := range events {
				if e.ResultJSON != nil {
					t.Fatal("pause published a result")
				}
				if i == len(events)-1 {
					if e.Type != "error" || e.Status == nil || *e.Status != "recovery_required" || e.ErrorJSON == nil || *e.ErrorJSON != *saved.ErrorJSON {
						t.Fatal("wrong pause event", e)
					}
				} else if e.Type != "status" || e.Status == nil || *e.Status != StatusRunning {
					t.Fatal("wrong running event", e)
				}
			}
			tasks, err := base.ListTasks(t.Context(), job.JobID)
			if err != nil || len(tasks) != 0 {
				t.Fatal("pause appended executable tasks", tasks, err)
			}
			// Query the actual initialized DB through an independent handle.
			db, err := sql.Open("sqlite", filepath.Join(m.stateStoreRoot, "state.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			for _, table := range []string{"prepare_clones", "prepare_step_attempts", "prepare_liquibase_job_finalizations", "instances"} {
				var count int
				if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
					t.Fatal("pause allocated, executed or finalized", table, count, err)
				}
			}
			after, found, err := base.GetLiquibaseJobBinding(t.Context(), job.JobID)
			if err != nil || !found || after.RequestedTag != admitted.RequestedTag || after.BundleManifestDigest != admitted.BundleManifestDigest {
				t.Fatal("pause lost immutable admitted input", err)
			}
			data, err := os.ReadFile(locator)
			if err != nil || string(data) != "owned locator" {
				t.Fatal("pause removed durable locator", err)
			}
			if info, err := os.Stat(m.containerLiquibase.Sources.Root); err != nil || !info.IsDir() {
				t.Fatal("pause removed owned source store", err)
			}
			afterManifest, err := m.containerLiquibase.Sources.ReadManifest(inputbundle.BundleRef{ManifestDigest: admitted.BundleManifestDigest})
			if err != nil || !reflect.DeepEqual(manifest, afterManifest) {
				t.Fatal("pause changed immutable admitted manifest", err)
			}
		})
	}
}

type issue174ExplanationStore struct {
	store.Store
	err   error
	reads int
}

func (s *issue174ExplanationStore) GetState(ctx context.Context, id string) (store.StateEntry, bool, error) {
	s.reads++
	if s.err != nil {
		return store.StateEntry{}, false, s.err
	}
	return s.Store.GetState(ctx, id)
}

// The explanation observer delegates cache metadata reads to real SQLite.
// Decision/finalization success below is a consumer-order observation only.
type issue174ExplanationJournal struct {
	*queue.SQLiteStore
	t                                             *testing.T
	fault, job, state, planDigest, decisionDigest string
	want                                          planningcodec.Decision
	intent                                        queue.FinalizationSnapshot
	calls                                         []string
}

func (q *issue174ExplanationJournal) hit(name string) error {
	q.calls = append(q.calls, name)
	if q.fault == name {
		return errIssue174Continuation
	}
	return nil
}
func (q *issue174ExplanationJournal) GetLiquibaseExecutionForJob(ctx context.Context, id string) (queue.LiquibaseExecutionRecord, bool, error) {
	if id != q.job {
		q.t.Fatal("execution read changed job")
	}
	if err := q.hit("execution"); err != nil {
		return queue.LiquibaseExecutionRecord{}, false, err
	}
	if q.fault == "execution-absent" {
		return queue.LiquibaseExecutionRecord{}, false, nil
	}
	return q.SQLiteStore.GetLiquibaseExecutionForJob(ctx, id)
}
func (q *issue174ExplanationJournal) SavePlanningDecision(_ context.Context, id string, d planningcodec.Decision, at string) (string, string, error) {
	if id != q.job || !reflect.DeepEqual(d, q.want) || at == "" {
		q.t.Fatal("explanation decision lost exact cache/image/signature fields", d, q.want)
	}
	if err := q.hit("decision"); err != nil {
		return "", "", err
	}
	encoded, digest, err := planningcodec.CanonicalDecision(d)
	if err != nil || digest != q.decisionDigest {
		q.t.Fatal("observed decision does not match its canonical digest", err)
	}
	return encoded, digest, nil
}
func (q *issue174ExplanationJournal) BeginFinalization(_ context.Context, id string, o finalizationcodec.Outcome, at string) (queue.FinalizationSnapshot, error) {
	want := finalizationcodec.Outcome{Kind: finalizationcodec.CacheExplainSuccess, EventProfile: finalizationcodec.Result, Explanation: &finalizationcodec.ExplanationReference{PlanDigest: q.planDigest, DecisionDigest: q.decisionDigest}}
	if id != q.job || !reflect.DeepEqual(o, want) || at == "" {
		q.t.Fatal("explanation finalization changed exact references", o)
	}
	if err := q.hit("begin"); err != nil {
		return queue.FinalizationSnapshot{}, err
	}
	encoded, digest, err := finalizationcodec.Encode(o)
	if err != nil {
		q.t.Fatal(err)
	}
	q.intent = queue.FinalizationSnapshot{JobID: id, Outcome: o, CanonicalJSON: encoded, Digest: digest, CreatedAt: at}
	return q.intent, nil
}
func (q *issue174ExplanationJournal) CheckLiquibaseProjectionCleanup(_ context.Context, i queue.FinalizationSnapshot) error {
	if !reflect.DeepEqual(i, q.intent) {
		q.t.Fatal("cleanup changed exact selected explanation")
	}
	return q.hit("projection-authority")
}
func (q *issue174ExplanationJournal) ConfirmProjectionsRemoved(ctx context.Context, i queue.FinalizationSnapshot, v queue.LiquibaseProjectionAbsenceVerifier, at string) (queue.FinalizationSnapshot, error) {
	if !reflect.DeepEqual(i, q.intent) {
		q.t.Fatal("confirmation changed explanation")
	}
	if err := q.hit("confirm"); err != nil {
		return queue.FinalizationSnapshot{}, err
	}
	if err := v.VerifyLiquibaseProjectionsAbsent(ctx, i); err != nil {
		return queue.FinalizationSnapshot{}, err
	}
	i.ProjectionsRemovedAt = at
	return i, nil
}
func (q *issue174ExplanationJournal) CommitFinalization(_ context.Context, i queue.FinalizationSnapshot, at, expires string) error {
	want := q.intent
	want.ProjectionsRemovedAt = at
	a, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		q.t.Fatal(err)
	}
	b, err := time.Parse(time.RFC3339Nano, expires)
	if err != nil || b.Sub(a) != 24*time.Hour || !reflect.DeepEqual(i, want) {
		q.t.Fatal("commit lost cleanup confirmation, retention or exact outcome", i)
	}
	return q.hit("commit")
}

// Cache-hit fixtures keep real lineage, physical ownership, state binding,
// access seal and marker checks enabled; no native proof is manufactured.
func issue174ExplanationState(t *testing.T, m *PrepareService, p preparedRequest, id string, seal, marker bool) {
	t.Helper()
	err := m.store.CreateState(t.Context(), store.StateCreate{StateID: id, StateFingerprint: id, ImageID: p.effectiveImageID(), PrepareKind: "lb", CreatedAt: m.normalTimestamp(), LineageRef: p.managed.LineageRef, IdentityDigest: p.managed.IdentityDigest})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(m.stateStoreRoot, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("INSERT INTO liquibase_state_bindings(state_id,execution_fingerprint) VALUES(?,?)", id, p.liquibaseFingerprint); err != nil {
		t.Fatal(err)
	}
	if seal {
		op, err := m.access.Assign(t.Context(), "explanation-state", filepath.Join(m.stateStoreRoot, "explanation-state"), p.managed.Key, p.managed.IdentityBinding)
		if err != nil {
			t.Fatal(err)
		}
		binding := managedidentity.RuntimeBinding{IdentityBinding: p.managed.IdentityBinding, PhysicalIdentity: op.PhysicalIdentity, RuntimeRef: "explanation-database"}
		if err := m.access.Attach(t.Context(), op, binding); err != nil {
			t.Fatal(err)
		}
		if err := m.access.RecordSeal(t.Context(), id, op, binding); err != nil {
			t.Fatal(err)
		}
	}
	if marker {
		paths, err := resolveStatePaths(m.stateStoreRoot, p.effectiveImageID(), id, m.statefs)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(paths.stateDir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(statefs.PublishedMarkerPath(paths.stateDir, snapshotKind(m.statefs)), []byte("ok"), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestIssue174NormalExplanationOutcome(t *testing.T) {
	for _, variant := range []string{"miss", "hit", "signature", "cache-lookup", "unsealed", "missing-marker", "execution-absent", "execution", "decision", "begin", "projection-authority", "confirm", "commit"} {
		t.Run(variant, func(t *testing.T) {
			m, input, job, _, _ := costTrimBindingFixture(t)
			p, cleanup, err := m.bindContainerLiquibase(t.Context(), job.JobID, input)
			costTrimBindingCleanup(t, cleanup)
			if err != nil {
				t.Fatal(err)
			}
			base := m.queue.(*queue.SQLiteStore)
			record, found, err := base.GetLiquibaseExecutionForJob(t.Context(), job.JobID)
			if err != nil || !found {
				t.Fatal(err)
			}
			state := strings.Repeat("d", 64)
			if variant == "hit" || variant == "unsealed" || variant == "missing-marker" {
				issue174ExplanationState(t, m, p, state, variant != "unsealed", variant != "missing-marker")
			}
			savedStore := &issue174ExplanationStore{Store: m.store}
			m.store = savedStore
			if variant == "cache-lookup" {
				savedStore.err = errIssue174Continuation
			}
			tasks := []PlanTask{{TaskID: "one", Type: "state_execute", Input: &TaskInput{Kind: "image", ID: p.managed.Key}, TaskHash: "task-hash", ChangesetID: "one", ChangesetAuthor: "sqlrs", ChangesetPath: "db/main.sql"}}
			signature, problem := m.computeJobSignatureFromPlan(p, tasks)
			if problem != nil {
				t.Fatal(problem)
			}
			q := &issue174ExplanationJournal{SQLiteStore: base, t: t, fault: variant, job: job.JobID, state: state, planDigest: "sha256:" + strings.Repeat("a", 64), decisionDigest: "sha256:" + strings.Repeat("b", 64), want: planningcodec.Decision{Decision: "miss", ReasonCode: "no_matching_state", Signature: signature, ResolvedImageID: p.effectiveImageID(), LiquibaseImageDigest: record.ImageManifestDigest}}
			if variant == "hit" {
				q.want.Decision = "hit"
				q.want.ReasonCode = "exact_state_match"
				q.want.MatchedStateID = state
			}
			_, q.decisionDigest, err = planningcodec.CanonicalDecision(q.want)
			if err != nil {
				t.Fatal(err)
			}
			m.queue = q
			if variant == "signature" {
				p.request.ImageID = ""
				p.resolvedImageID = ""
			}
			projection := p.liquibaseProjection.root
			err = m.finishNormalLiquibaseExplanation(t.Context(), q, job.JobID, p, queue.PlanningResult{PlanDigest: q.planDigest}, tasks, state)
			wantCalls := []string{"execution", "decision", "begin", "projection-authority", "confirm", "projection-authority", "commit"}
			if variant == "miss" || variant == "hit" {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				if err == nil {
					t.Fatal("refused explanation succeeded")
				}
				switch variant {
				case "signature", "cache-lookup", "unsealed", "missing-marker":
					wantCalls = nil
				case "execution-absent", "execution":
					wantCalls = wantCalls[:1]
				case "decision":
					wantCalls = wantCalls[:2]
				case "begin":
					wantCalls = wantCalls[:3]
				case "projection-authority":
					wantCalls = wantCalls[:4]
				case "confirm":
					wantCalls = wantCalls[:5]
				}
				if variant == "execution" || variant == "execution-absent" {
					if !errors.Is(err, queue.ErrLiquibaseBinding) {
						t.Fatal("unreadable/absent binding granted authority", err)
					}
				} else if variant != "signature" && variant != "unsealed" && variant != "missing-marker" && !errors.Is(err, errIssue174Continuation) {
					t.Fatal("refusal lost reached cause", err)
				}
			}
			if !reflect.DeepEqual(q.calls, wantCalls) {
				t.Fatal("wrong explanation order or retry", q.calls, wantCalls)
			}
			wantReads := 1
			if variant == "signature" {
				wantReads = 0
			}
			if savedStore.reads != wantReads {
				t.Fatal("wrong point-in-time cache lookup count", savedStore.reads)
			}
			_, statErr := os.Stat(projection)
			removed := variant == "miss" || variant == "hit" || variant == "confirm" || variant == "commit"
			if removed && !errors.Is(statErr, os.ErrNotExist) || !removed && statErr != nil {
				t.Fatal("projection cleanup crossed its authority boundary", statErr)
			}
			actual, err := base.ListTasks(t.Context(), job.JobID)
			if err != nil || len(actual) != 0 {
				t.Fatal("explanation appended apply tasks", err)
			}
		})
	}
}

// Only this capability is available: any attempted DB stop/removal/absence
// would call an unimplemented method and fail rather than silently succeeding.
type issue174TransferredRuntime struct {
	normalLiquibaseRuntime
	ids []string
	err error
	ctx context.Context
}

func (r *issue174TransferredRuntime) VerifyContainerAbsent(ctx context.Context, id string) error {
	r.ids = append(r.ids, id)
	r.ctx = ctx
	return r.err
}
func TestIssue174TransferredSessionAbsenceAuthority(t *testing.T) {
	for _, variant := range []string{"valid", "job", "session", "clone-id", "generation", "fingerprint", "name", "config", "helper", "protected", "runner", "clone-plan", "database", "refusal", "cancellation"} {
		t.Run(variant, func(t *testing.T) {
			s := queue.LiquibaseSessionRecord{SessionID: "session", JobID: "job", CloneID: "clone", WorkerGeneration: 3, ExecutionFingerprint: "fingerprint", PlannedRunnerName: "planned-runner", RunnerConfigDigest: "config", CaptureHelperDigest: "helper", ProtectedConfigRef: "input", RunnerID: "transferred-runner"}
			clone := queue.ClonePlan{ID: "clone", Generation: 2, Ref: "jobs/job/owned-copy", PlannedRuntimeName: "database-name"}
			r := &issue174TransferredRuntime{}
			v := normalLiquibaseAbsence{runtime: r, session: s, clone: clone, database: "published-database"}
			id := "published-database"
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			switch variant {
			case "job":
				s.JobID = "foreign"
			case "session":
				s.SessionID = "foreign"
			case "clone-id":
				s.CloneID = "foreign"
			case "generation":
				s.WorkerGeneration++
			case "fingerprint":
				s.ExecutionFingerprint = "foreign"
			case "name":
				s.PlannedRunnerName = "foreign"
			case "config":
				s.RunnerConfigDigest = "foreign"
			case "helper":
				s.CaptureHelperDigest = "foreign"
			case "protected":
				s.ProtectedConfigRef = "foreign"
			case "runner":
				s.RunnerID = "foreign"
			case "clone-plan":
				clone.Generation++
			case "database":
				id = "foreign"
			case "refusal":
				r.err = errIssue174Continuation
			case "cancellation":
				cancel()
				r.err = context.Canceled
			}
			err := v.VerifyTransferredLiquibaseSession(ctx, s, clone, id)
			if variant == "valid" || variant == "refusal" || variant == "cancellation" {
				if !errors.Is(err, r.err) || !reflect.DeepEqual(r.ids, []string{"transferred-runner"}) || r.ctx != ctx {
					t.Fatal("transferred absence changed context, cause or observed the DB", err, r.ids)
				}
			} else if !errors.Is(err, queue.ErrLiquibaseFinalization) || len(r.ids) != 0 {
				t.Fatal("changed owner reached runtime", err, r.ids)
			}
		})
	}
}
