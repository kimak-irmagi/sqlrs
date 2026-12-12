package prepare

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// J01 and NW01–NW03 implement issue174-worker-iteration-2026-11-14.md.
// These doubles qualify worker order and identity, not SQL/native durability.
var errIssue174Worker = errors.New("issue174 worker boundary refused")

func TestIssue174LiquibaseRunErrorWSLMapping(t *testing.T) {
	setWSLForTest(t, true)
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	conversions := 0
	execCommand = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		if name != "wslpath" || !reflect.DeepEqual(args, []string{"-u", `C:\Java`}) {
			t.Fatalf("unexpected conversion: %s %q", name, args)
		}
		conversions++
		if runtime.GOOS == "windows" {
			return exec.CommandContext(ctx, "cmd", "/c", "echo /mnt/c/Java")
		}
		return exec.CommandContext(ctx, "sh", "-c", "echo /mnt/c/Java")
	}
	lb := &fakeLiquibaseRunner{output: "boom", err: context.Canceled}
	m := newManagerWithDeps(t, &fakeStore{}, newQueueStore(t), &testDeps{liquibase: lb})
	p := preparedRequest{request: Request{PrepareKind: "lb", LiquibaseEnv: map[string]string{"JAVA_HOME": `C:\Java`}}}
	problem := m.executeLiquibaseStep(t.Context(), "job-1", p, &jobRuntime{instance: engineRuntime.Instance{ID: "container-1", Host: "127.0.0.1", Port: 5432}}, taskState{})
	if problem == nil || !strings.Contains(problem.Message, "liquibase execution failed") || conversions != 1 || len(lb.runs) != 1 || lb.runs[0].Env["JAVA_HOME"] != "/mnt/c/Java" {
		t.Fatalf("mapped run-error contract: problem=%+v conversions=%d runs=%+v", problem, conversions, lb.runs)
	}
}

// issue174WorkerTrace refuses exactly one observed boundary and checks cleanup
// contexts. An absent capability remains nil so unexpected fallback calls fail.
type issue174WorkerTrace struct {
	t           *testing.T
	calls       []string
	fail        int
	independent bool
}

func (v *issue174WorkerTrace) hit(ctx context.Context, name string) error {
	v.t.Helper()
	if ctx.Err() != nil {
		v.t.Fatalf("cancelled boundary %s: %v", name, ctx.Err())
	}
	if v.independent {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > 91*time.Second {
			v.t.Fatalf("cleanup context is not independently bounded at %s", name)
		}
	}
	v.calls = append(v.calls, name)
	if v.fail == len(v.calls) {
		return errIssue174Worker
	}
	return nil
}

type issue174WorkerRuntime struct {
	normalLiquibaseRuntime
	engineRuntime.Runtime
	trace   *issue174WorkerTrace
	session queue.LiquibaseSessionRecord
	status  string
}

func (r *issue174WorkerRuntime) VerifyContainerAbsent(ctx context.Context, id string) error {
	return r.trace.hit(ctx, "absent:"+id)
}
func (r *issue174WorkerRuntime) Stop(ctx context.Context, id string) error {
	return r.trace.hit(ctx, "db-stop:"+id)
}
func (r *issue174WorkerRuntime) RemoveStoppedContainer(ctx context.Context, id string) error {
	return r.trace.hit(ctx, "remove:"+id)
}
func (r *issue174WorkerRuntime) InspectNamedContainer(ctx context.Context, name string) (engineRuntime.ContainerInspection, bool, error) {
	if name != r.session.PlannedRunnerName {
		r.trace.t.Fatalf("wrong runner name %q", name)
	}
	err := r.trace.hit(ctx, "inspect:"+r.status)
	return engineRuntime.ContainerInspection{ID: r.session.RunnerID, Status: r.status}, true, err
}
func (r *issue174WorkerRuntime) SignalContainer(ctx context.Context, id string) error {
	if id != r.session.RunnerID {
		r.trace.t.Fatalf("wrong signalled runner %q", id)
	}
	err := r.trace.hit(ctx, "signal:"+id)
	if err == nil {
		r.status = "exited"
	}
	return err
}

// issue174WorkerJournal observes only the worker's protocol. Real SQLite QD
// tests independently qualify these writers; this does not emulate their SQL.
type issue174WorkerJournal struct {
	normalLiquibaseJournal
	trace     *issue174WorkerTrace
	session   queue.LiquibaseSessionRecord
	clone     queue.ClonePlan
	intent    queue.FinalizationSnapshot
	readCount int
	missing   bool
}

func (q *issue174WorkerJournal) exact(s queue.LiquibaseSessionRecord) {
	q.trace.t.Helper()
	if !sameLiquibaseSessionIdentity(s, q.session) || s.RunnerID != q.session.RunnerID {
		q.trace.t.Fatalf("worker changed exact saved session: %+v", s)
	}
}
func (q *issue174WorkerJournal) ReadLiquibaseSession(ctx context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	if id != q.session.SessionID {
		q.trace.t.Fatalf("wrong session read %q", id)
	}
	q.readCount++
	err := q.trace.hit(ctx, fmt.Sprintf("read:%d", q.readCount))
	return q.session, !(q.missing && q.readCount == 2), err
}
func (q *issue174WorkerJournal) RequestLiquibaseSessionRunnerStop(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	q.exact(s)
	err := q.trace.hit(ctx, "stop-request")
	if err == nil {
		q.session.RunnerPhase = "stop_requested"
	}
	return err
}
func (q *issue174WorkerJournal) AcknowledgeLiquibaseSessionRunnerStop(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	q.exact(s)
	err := q.trace.hit(ctx, "stop-ack")
	if err == nil {
		q.session.RunnerPhase = "stop_acknowledged"
	}
	return err
}
func (q *issue174WorkerJournal) MarkLiquibaseSessionRunnerStopped(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	q.exact(s)
	err := q.trace.hit(ctx, "stop-observed")
	if err == nil {
		q.session.RunnerPhase = "stopped"
	}
	return err
}
func (q *issue174WorkerJournal) RecordLiquibaseSessionDisposalDBAbsent(ctx context.Context, s queue.LiquibaseSessionRecord, v queue.CloneAbsenceVerifier, at string) error {
	q.exact(s)
	if _, err := time.Parse(time.RFC3339Nano, at); err != nil {
		q.trace.t.Fatal(err)
	}
	if err := q.trace.hit(ctx, "record-db"); err != nil {
		return err
	}
	return v.VerifyReleasedClone(ctx, q.clone, "database")
}
func (q *issue174WorkerJournal) RetireLiquibaseSessionPrivateCapture(ctx context.Context, s queue.LiquibaseSessionRecord, v queue.LiquibaseSessionAbsenceVerifier, _ string) error {
	q.exact(s)
	if err := q.trace.hit(ctx, "retire-capture"); err != nil {
		return err
	}
	return v.VerifyReleasedLiquibaseSession(ctx, s, q.clone, "database")
}
func (q *issue174WorkerJournal) SelectLiquibaseJobFailure(ctx context.Context, job string, o finalizationcodec.Outcome, _ string) (queue.FinalizationSnapshot, error) {
	if job != q.session.JobID || o.Kind != finalizationcodec.Failure || o.Problem == nil || o.Problem.Code != "liquibase_failed" {
		q.trace.t.Fatalf("wrong failure intent: %+v", o)
	}
	q.intent = queue.FinalizationSnapshot{JobID: job, Outcome: o}
	return q.intent, q.trace.hit(ctx, "select-failure")
}
func (q *issue174WorkerJournal) RequestLiquibaseSessionCancellation(ctx context.Context, s queue.LiquibaseSessionRecord, i queue.LiquibaseInvocationRecord, _ string) error {
	q.exact(s)
	if i.SessionID != s.SessionID {
		q.trace.t.Fatal("wrong cancelled invocation")
	}
	return q.trace.hit(ctx, "request-cancel")
}
func (q *issue174WorkerJournal) SaveLiquibaseSessionFailureDisposal(ctx context.Context, i queue.FinalizationSnapshot, s queue.LiquibaseSessionRecord, _ string) error {
	q.exact(s)
	if !reflect.DeepEqual(i, q.intent) {
		q.trace.t.Fatal("changed selected failure")
	}
	return q.trace.hit(ctx, "save-disposal")
}
func (q *issue174WorkerJournal) SaveLiquibaseSessionCancellationDisposal(ctx context.Context, s queue.LiquibaseSessionRecord, _ queue.LiquibaseInvocationRecord, _ string) error {
	q.exact(s)
	return q.trace.hit(ctx, "save-disposal")
}
func (q *issue174WorkerJournal) DiscardSelectedLiquibaseFailureSession(ctx context.Context, i queue.FinalizationSnapshot, s queue.LiquibaseSessionRecord, v queue.LiquibaseSessionAbsenceVerifier, _ string) error {
	q.exact(s)
	if !reflect.DeepEqual(i, q.intent) {
		q.trace.t.Fatal("changed retirement intent")
	}
	if err := q.trace.hit(ctx, "discard"); err != nil {
		return err
	}
	return v.VerifyReleasedLiquibaseSession(ctx, s, q.clone, "database")
}
func (q *issue174WorkerJournal) DiscardCancelledLiquibaseSession(ctx context.Context, s queue.LiquibaseSessionRecord, _ queue.LiquibaseInvocationRecord, v queue.LiquibaseSessionAbsenceVerifier, _ string) error {
	q.exact(s)
	if err := q.trace.hit(ctx, "discard"); err != nil {
		return err
	}
	return v.VerifyReleasedLiquibaseSession(ctx, s, q.clone, "database")
}
func (q *issue174WorkerJournal) BeginFinalization(ctx context.Context, job string, o finalizationcodec.Outcome, _ string) (queue.FinalizationSnapshot, error) {
	if job != q.session.JobID || o.Kind != finalizationcodec.Cancelled || o.Problem == nil || o.Problem.Code != "cancelled" {
		q.trace.t.Fatalf("wrong cancellation outcome: %+v", o)
	}
	q.intent = queue.FinalizationSnapshot{JobID: job, Outcome: o}
	return q.intent, q.trace.hit(ctx, "begin-cancel")
}
func (q *issue174WorkerJournal) CheckLiquibaseProjectionCleanup(ctx context.Context, i queue.FinalizationSnapshot) error {
	if !reflect.DeepEqual(i, q.intent) {
		q.trace.t.Fatal("changed cleanup outcome")
	}
	return q.trace.hit(ctx, "projection-authority")
}
func (q *issue174WorkerJournal) ConfirmProjectionsRemoved(ctx context.Context, i queue.FinalizationSnapshot, v queue.LiquibaseProjectionAbsenceVerifier, _ string) (queue.FinalizationSnapshot, error) {
	if err := q.trace.hit(ctx, "confirm-projections"); err != nil {
		return queue.FinalizationSnapshot{}, err
	}
	return i, v.VerifyLiquibaseProjectionsAbsent(ctx, i)
}
func (q *issue174WorkerJournal) CommitFinalization(ctx context.Context, i queue.FinalizationSnapshot, at, expires string) error {
	if !reflect.DeepEqual(i, q.intent) {
		q.trace.t.Fatal("changed final outcome")
	}
	a, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		q.trace.t.Fatal(err)
	}
	b, err := time.Parse(time.RFC3339Nano, expires)
	if err != nil || b.Sub(a) != 24*time.Hour {
		q.trace.t.Fatal("wrong final retention", err)
	}
	return q.trace.hit(ctx, "commit-final")
}

// issue174WorkerFixture uses a real owned access operation and protected files;
// the surrounding journal/runtime boundaries are explicitly local doubles.
func issue174WorkerFixture(t *testing.T) (*PrepareService, *issue174WorkerJournal, *issue174WorkerRuntime, *normalLiquibaseWorking) {
	t.Helper()
	m, p, _, _, _ := managedExecutionFixture(t)
	trace := &issue174WorkerTrace{t: t}
	s := queue.LiquibaseSessionRecord{SessionID: "session", JobID: "job", CloneID: "clone", WorkerGeneration: 1, RunnerID: "runner", RunnerPhase: "running", PlannedRunnerName: "runner-name", ExecutionFingerprint: "fingerprint", ProtectedConfigRef: "input"}
	clone := queue.ClonePlan{ID: s.CloneID, Ref: "copy", Generation: 1}
	q := &issue174WorkerJournal{trace: trace, session: s, clone: clone}
	r := &issue174WorkerRuntime{trace: trace, session: s, status: "running"}
	m.runtime = r
	m.queue = q
	m.containerLiquibase = &LiquibaseContainerDeps{MaterializedRoot: filepath.Join(t.TempDir(), "projections")}
	op, err := m.access.Assign(t.Context(), "issue174-operation", t.TempDir(), "source", p.managed.IdentityBinding)
	if err != nil {
		t.Fatal(err)
	}
	protected, err := effectiveconfig.CreateProtected(effectiveconfig.ProtectedOptions{Root: t.TempDir(), URL: "jdbc:postgresql://database/test", Username: "sqlrs", Password: "private"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = protected.Close() })
	helper := filepath.Join(t.TempDir(), "helper")
	if err := os.WriteFile(helper, []byte("owned helper"), 0600); err != nil {
		t.Fatal(err)
	}
	w := &normalLiquibaseWorking{session: s, clone: clone, protected: protected, helper: helper, invocation: queue.LiquibaseInvocationRecord{SessionID: s.SessionID}, rt: &jobRuntime{instance: engineRuntime.Instance{ID: "database"}, operation: op}}
	w.rt.cleanup = func() error { return trace.hit(context.Background(), "local-cleanup") }
	w.coordinator = &liquibaseSessionCoordinator{journal: q, runtime: r}
	return m, q, r, w
}

func TestIssue174NormalAbsenceAuthority(t *testing.T) {
	for _, planning := range []bool{false, true} {
		for _, variant := range []string{"valid", "clone", "database", "refusal"} {
			t.Run(fmt.Sprintf("planning_%t/%s", planning, variant), func(t *testing.T) {
				trace := &issue174WorkerTrace{t: t}
				r := &issue174WorkerRuntime{trace: trace}
				clone := queue.ClonePlan{ID: "clone", Generation: 1}
				v := normalLiquibaseAbsence{runtime: r, clone: clone, database: "database"}
				if planning {
					v.planning = queue.PlanningRecoverySnapshot{Clone: clone, CloneRuntimeID: "database"}
					v.planning.Attempt.JobID = "job"
				}
				id := "database"
				if variant == "clone" {
					clone.Generation++
				}
				if variant == "database" {
					id = "foreign"
				}
				if variant == "refusal" {
					trace.fail = 1
				}
				err := v.VerifyReleasedClone(t.Context(), clone, id)
				if variant == "valid" {
					if err != nil || !reflect.DeepEqual(trace.calls, []string{"absent:database"}) {
						t.Fatal("valid clone observation", err, trace.calls)
					}
				} else if variant == "refusal" {
					if !errors.Is(err, errIssue174Worker) {
						t.Fatal(err)
					}
				} else if err == nil || len(trace.calls) != 0 {
					t.Fatal("wrong clone authority reached runtime", err, trace.calls)
				}
			})
		}
	}
	for _, variant := range []string{"valid", "session", "runner", "clone", "database", "db-refusal", "runner-refusal"} {
		t.Run("session/"+variant, func(t *testing.T) {
			trace := &issue174WorkerTrace{t: t}
			r := &issue174WorkerRuntime{trace: trace}
			s := queue.LiquibaseSessionRecord{SessionID: "session", RunnerID: "runner", WorkerGeneration: 1}
			clone := queue.ClonePlan{ID: "clone"}
			v := normalLiquibaseAbsence{runtime: r, session: s, clone: clone, database: "database"}
			id := "database"
			switch variant {
			case "session":
				s.WorkerGeneration++
			case "runner":
				s.RunnerID = "foreign"
			case "clone":
				clone.ID = "foreign"
			case "database":
				id = "foreign"
			case "db-refusal":
				trace.fail = 1
			case "runner-refusal":
				trace.fail = 2
			}
			err := v.VerifyReleasedLiquibaseSession(t.Context(), s, clone, id)
			if variant == "valid" {
				if err != nil || !reflect.DeepEqual(trace.calls, []string{"absent:database", "absent:runner"}) {
					t.Fatal("wrong absence order", err, trace.calls)
				}
			} else if trace.fail > 0 {
				if !errors.Is(err, errIssue174Worker) || len(trace.calls) != trace.fail {
					t.Fatal("wrong refusal", err, trace.calls)
				}
			} else if !errors.Is(err, queue.ErrCommonAttempt) || len(trace.calls) != 0 {
				t.Fatal("wrong session reached runtime", err, trace.calls)
			}
		})
	}
}

func TestIssue174NormalDisposalOrdering(t *testing.T) {
	want := []string{"db-stop:database", "record-db", "absent:database", "remove:runner", "retire-capture", "absent:database", "absent:runner", "absent:database", "absent:runner", "local-cleanup"}
	for cut := 0; cut <= len(want); cut++ {
		t.Run(fmt.Sprintf("boundary_%d", cut), func(t *testing.T) {
			m, q, r, w := issue174WorkerFixture(t)
			q.trace.fail = cut
			_, err := m.disposeNormalLiquibaseSessionResources(t.Context(), q, r, w)
			if cut == 0 {
				if err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(w.protected.HostPath); !os.IsNotExist(err) {
					t.Fatal("protected settings survived cleanup", err)
				}
				if _, err := os.Stat(w.helper); !os.IsNotExist(err) {
					t.Fatal("helper survived cleanup", err)
				}
			} else {
				if !errors.Is(err, errIssue174Worker) {
					t.Fatal("wrong boundary error", err)
				}
				for _, p := range []string{w.protected.HostPath, w.helper} {
					if _, err := os.Stat(p); err != nil {
						t.Fatal("local file removed before successful fresh absence", err)
					}
				}
			}
			expected := want
			if cut > 0 {
				expected = want[:cut]
			}
			if !reflect.DeepEqual(q.trace.calls, expected) {
				t.Fatalf("calls=%v want=%v", q.trace.calls, expected)
			}
		})
	}
	for _, variant := range []string{"operation", "missing-helper", "helper-directory", "protected-directory", "cleanup-error"} {
		t.Run(variant, func(t *testing.T) {
			m, q, r, w := issue174WorkerFixture(t)
			switch variant {
			case "operation":
				w.rt.operation.PhysicalIdentity = "foreign"
			case "missing-helper":
				if err := os.Remove(w.helper); err != nil {
					t.Fatal(err)
				}
			case "helper-directory":
				if err := os.Remove(w.helper); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(w.helper, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(w.helper, "owned"), nil, 0600); err != nil {
					t.Fatal(err)
				}
			case "cleanup-error":
				w.rt.cleanup = func() error { return errIssue174Worker }
			case "protected-directory":
				if err := os.WriteFile(filepath.Join(filepath.Dir(w.protected.HostPath), "owned-extra"), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			_, err := m.disposeNormalLiquibaseSessionResources(t.Context(), q, r, w)
			if variant == "missing-helper" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil {
				t.Fatal("owned cleanup refusal lost")
			}
			if variant == "operation" && len(q.trace.calls) != 0 {
				t.Fatal("invalid operation reached native work", q.trace.calls)
			}
			if variant == "helper-directory" {
				var pathErr *os.PathError
				if !errors.As(err, &pathErr) || pathErr.Path != w.helper {
					t.Fatal("wrong actual file refusal", err)
				}
			}
			if variant == "protected-directory" {
				var pathErr *os.PathError
				if !errors.As(err, &pathErr) || pathErr.Path != filepath.Dir(w.protected.HostPath) {
					t.Fatal("wrong protected cleanup refusal", err)
				}
				if _, err := os.Stat(w.helper); err != nil {
					t.Fatal("helper removed after protected cleanup refusal", err)
				}
			}
		})
	}
}

func TestIssue174NormalFailureCancellationFinish(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		first := "select-failure"
		if cancelled {
			first = "request-cancel"
		}
		want := []string{first, "read:1", "stop-request", "inspect:running", "signal:runner", "stop-ack", "inspect:exited", "stop-observed", "inspect:exited", "read:2", "save-disposal", "db-stop:database", "record-db", "absent:database", "remove:runner", "retire-capture", "absent:database", "absent:runner", "absent:database", "absent:runner", "local-cleanup", "discard", "absent:database", "absent:runner"}
		if cancelled {
			want = append(want, "begin-cancel")
		}
		want = append(want, "projection-authority", "confirm-projections", "projection-authority", "commit-final")
		for cut := 0; cut <= len(want); cut++ {
			t.Run(fmt.Sprintf("cancel_%t/boundary_%d", cancelled, cut), func(t *testing.T) {
				m, q, r, w := issue174WorkerFixture(t)
				q.trace.fail = cut
				ctx := t.Context()
				if cancelled {
					c, cancel := context.WithCancel(ctx)
					cancel()
					ctx = c
					q.trace.independent = true
					w.rt.cleanup = func() error {
						q.trace.calls = append(q.trace.calls, "local-cleanup")
						if q.trace.fail == len(q.trace.calls) {
							return errIssue174Worker
						}
						return nil
					}
				}
				var err error
				if cancelled {
					err = m.finishNormalLiquibaseCancellation(ctx, q, r, w)
				} else {
					err = m.finishNormalLiquibaseFailure(ctx, q, r, w)
				}
				if cut == 0 {
					if err != nil {
						t.Fatal("valid ordinary finish", err)
					}
				} else if err == nil {
					t.Fatal("refused boundary became successful finalization")
				} else {
					// Stop inspection deliberately exposes safe public categories;
					// journal/write boundaries retain the original cause.
					categories := map[int]string{2: "saved Liquibase session identity is unavailable", 4: "exact Liquibase runner stop target is not proved", 5: "Liquibase runner stop acknowledgement is missing", 7: "exact Liquibase runner stop is not proved", 9: "Liquibase stopped runner inspection is unavailable"}
					if category, ok := categories[cut]; ok {
						if !strings.Contains(err.Error(), category) {
							t.Fatal("wrong stop refusal classification", err)
						}
					} else if cut == 10 {
						if !errors.Is(err, queue.ErrCommonAttempt) {
							t.Fatal("wrong stopped read refusal classification", err)
						}
					} else if !errors.Is(err, errIssue174Worker) {
						t.Fatal("lost original worker error", err)
					}
				}
				expected := want
				if cut > 0 {
					expected = want[:cut]
				}
				if !reflect.DeepEqual(q.trace.calls, expected) {
					t.Fatalf("err=%v calls=%v want=%v", err, q.trace.calls, expected)
				}
			})
		}
		t.Run(fmt.Sprintf("cancel_%t/missing-stopped-session", cancelled), func(t *testing.T) {
			m, q, r, w := issue174WorkerFixture(t)
			q.missing = true
			var err error
			if cancelled {
				err = m.finishNormalLiquibaseCancellation(t.Context(), q, r, w)
			} else {
				err = m.finishNormalLiquibaseFailure(t.Context(), q, r, w)
			}
			if !errors.Is(err, queue.ErrCommonAttempt) || !reflect.DeepEqual(q.trace.calls, want[:10]) {
				t.Fatal("missing stopped session authorised cleanup", err, q.trace.calls)
			}
		})
	}
}
