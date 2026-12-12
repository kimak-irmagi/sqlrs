// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
	sqlitedriver "modernc.org/sqlite"
)

// J01/J02/P01/P02/T02, issue174-coverage-program-2026-11-18.md: exercise the
// complete current journal lifecycle with normal writers, not synthetic SQL
// histories. Runtime observations qualify metadata only, not native execution.
var issue174LifecycleMain = []string{"transfer", "create", "attach", "request-start", "running", "ready", "plan-child", "request-exec", "complete-child", "db-stop", "publish", "restart", "db-ready"}
var issue174LifecycleStop = []string{"stop-request", "stop-ack", "stopped"}

type issue174LifecycleSeed struct {
	*issue174MatrixSeed
	launch                 queue.LiquibaseSessionLaunch
	entry                  store.StateCreate
	stateDir, action       string
	completion, quiescence int64
}

type issue174LifecycleResult struct {
	Session    queue.LiquibaseSessionRecord
	Invocation queue.LiquibaseInvocationRecord
	Ready      queue.LiquibaseSessionReadiness
	Evidence   int64
}

type issue174LifecycleReady struct {
	mainPathJournalReady
	calls *int
}

func (v issue174LifecycleReady) VerifyLiquibaseSessionReady(ctx context.Context, s queue.LiquibaseSessionRecord) (string, int64, error) {
	*v.calls++
	return v.mainPathJournalReady.VerifyLiquibaseSessionReady(ctx, s)
}

func (s *issue174LifecycleSeed) call(t *testing.T, f *issue174FailureFixture, probes *int) (issue174LifecycleResult, error) {
	t.Helper()
	q, ctx := f.q, t.Context()
	var result issue174LifecycleResult
	var err error
	switch s.action {
	case "transfer":
		result.Session, err = q.TransferPlanningDBToFirstSession(ctx, s.launch)
	case "create":
		err = q.RequestLiquibaseSessionRunnerCreate(ctx, f.session)
	case "attach":
		err = q.AttachLiquibaseSessionRunner(ctx, f.session, strings.Repeat("c", 64))
	case "request-start":
		err = q.RequestLiquibaseSessionRunnerStart(ctx, f.session)
	case "running":
		err = q.MarkLiquibaseSessionRunnerRunning(ctx, f.session)
	case "ready":
		result.Ready, err = q.RecordLiquibaseSessionReadiness(ctx, f.session, issue174LifecycleReady{mainPathJournalReady: mainPathJournalReady{db: f.db, want: f.session}, calls: probes}, mainPathJournalUTC)
	case "plan-child":
		result.Invocation, err = q.PlanLiquibaseSessionInvocation(ctx, f.session, "one", s.launch.ExecutionDigest, mainPathInvocationPlan("lifecycle-child"))
	case "request-exec":
		err = q.RequestLiquibaseSessionExec(ctx, f.session, f.invocation, mainPathJournalUTC)
	case "complete-child":
		result.Evidence, err = q.CompleteLiquibaseSessionInvocation(ctx, f.session, f.invocation, queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: pgDigest("e"), ManifestBytes: 500}, mainPathJournalUTC)
	case "db-stop":
		result.Evidence, err = q.RecordLiquibaseSessionDBStopped(ctx, f.session, f.invocation, f.clone.PlannedRuntimeName, f.database, mainPathJournalUTC)
	case "publish":
		err = q.PublishLiquibaseSessionState(ctx, f.session, f.invocation, s.entry, s.stateDir, "copy", s.completion, s.quiescence, mainPathJournalUTC)
	case "restart":
		err = q.RequestLiquibaseSessionDBRestart(ctx, f.session)
	case "db-ready":
		err = q.MarkLiquibaseSessionDBReady(ctx, f.session, f.clone.PlannedRuntimeName, f.database)
	case "stop-request":
		err = q.RequestLiquibaseSessionRunnerStop(ctx, f.session)
	case "stop-ack":
		err = q.AcknowledgeLiquibaseSessionRunnerStop(ctx, f.session)
	case "stopped":
		err = q.MarkLiquibaseSessionRunnerStopped(ctx, f.session)
	default:
		t.Fatal("unknown normal lifecycle action")
	}
	return result, err
}

func newIssue174LifecycleSeed(t *testing.T, action string) *issue174LifecycleSeed {
	t.Helper()
	p := newPlanningDBFixture(t, 0)
	p.complete(t)
	p.retireCapture(t)
	launch := p.firstLaunch(t)
	var file string
	handoffCheck(t, p.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	f := &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: p.db, peer: peer, q: p.q, session: launch.Session, clone: launch.Clone, database: p.op.RuntimeRef}}
	job, found, err := p.q.GetJob(t.Context(), launch.Session.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("normal lifecycle lost admitted job")
	}
	state := strings.Repeat("5", 64)
	dir := filepath.Join(t.TempDir(), state)
	handoffCheck(t, os.Mkdir(dir, 0700))
	handoffCheck(t, os.WriteFile(statefs.PublishedMarkerPath(dir, "copy"), []byte("ok"), 0600))
	s := &issue174LifecycleSeed{issue174MatrixSeed: &issue174MatrixSeed{f: f}, launch: launch, stateDir: dir,
		entry: store.StateCreate{StateID: state, StateFingerprint: state, ImageID: job.ResolvedImageID, PrepareKind: "lb", PrepareArgsNormalized: "fixture update-count", CreatedAt: mainPathJournalUTC, LineageRef: job.LineageRef, IdentityDigest: job.IdentityDigest, LiquibaseExecutionFingerprint: launch.Session.ExecutionFingerprint}}
	steps := append([]string(nil), issue174LifecycleMain...)
	for _, stop := range issue174LifecycleStop {
		if action == stop {
			steps = append(append([]string(nil), issue174LifecycleMain[:9]...), issue174LifecycleStop...)
			break
		}
	}
	reached := false
	for _, step := range steps {
		s.action = step
		if step == action {
			reached = true
			break
		}
		probes := 0
		result, err := s.call(t, f, &probes)
		handoffCheck(t, err)
		if step == "plan-child" {
			f.invocation = result.Invocation
		}
		if step == "complete-child" {
			s.completion = result.Evidence
		}
		if step == "db-stop" {
			s.quiescence = result.Evidence
		}
		f.session, found, err = f.q.ReadLiquibaseSession(t.Context(), launch.Session.SessionID)
		handoffCheck(t, err)
		if !found {
			t.Fatal("normal lifecycle lost current session")
		}
	}
	if !reached {
		t.Fatal("lifecycle action has no current normal-history path")
	}
	s.snapshot = filepath.Join(t.TempDir(), "normal-lifecycle.db")
	_, err = p.db.ExecContext(t.Context(), "VACUUM INTO ?", s.snapshot)
	handoffCheck(t, err)
	return s
}

// The shared matrix forwards real reads/writes. The extra query_only guard
// refuses a reached statement even when its UPDATE matches no rows.
type issue174LifecycleConnector struct {
	issue174MatrixConnector
	readonlyAt, writesReached int
	nativeError               error
}

func (c *issue174LifecycleConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174LifecycleConn{issue174MatrixConn: &issue174MatrixConn{handoffReplyConn: raw.(*handoffReplyConn), control: &c.issue174MatrixConnector}, lifecycle: c}, nil
}

type issue174LifecycleConn struct {
	*issue174MatrixConn
	lifecycle *issue174LifecycleConnector
}

func (c *issue174LifecycleConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if !c.lifecycle.record || issue174MatrixDML.FindStringSubmatch(query) == nil {
		return c.issue174MatrixConn.ExecContext(ctx, query, args)
	}
	c.lifecycle.writesReached++
	if c.lifecycle.writesReached != c.lifecycle.readonlyAt {
		return c.issue174MatrixConn.ExecContext(ctx, query, args)
	}
	native := c.Conn.(driver.ExecerContext)
	if _, err := native.ExecContext(ctx, "PRAGMA query_only=ON", nil); err != nil {
		return nil, err
	}
	result, err := c.issue174MatrixConn.ExecContext(ctx, query, args)
	c.lifecycle.hits++
	c.lifecycle.nativeError = err
	_, reset := native.ExecContext(context.Background(), "PRAGMA query_only=OFF", nil)
	return result, errors.Join(err, reset)
}

func (s *issue174LifecycleSeed) copy(t *testing.T) (*issue174FailureFixture, *issue174LifecycleConnector) {
	t.Helper()
	data, err := os.ReadFile(s.snapshot)
	handoffCheck(t, err)
	file := filepath.Join(t.TempDir(), "case.db")
	handoffCheck(t, os.WriteFile(file, data, 0600))
	c := &issue174LifecycleConnector{issue174MatrixConnector: issue174MatrixConnector{handoffReplyConnector: handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}}}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	f := *s.f
	d := *s.f.issue174DisposalFixture
	d.db, d.peer, d.q = db, peer, q
	f.issue174DisposalFixture = &d
	return &f, c
}

// Positive controls require a durable phase change for the exact normal owner,
// preserve every other job, and independently check new observation checksums.
func (s *issue174LifecycleSeed) assertControl(t *testing.T, f *issue174FailureFixture, result issue174LifecycleResult, before map[string]string) {
	t.Helper()
	after := issue174ConsumerInventory(t, f.peer)
	if reflect.DeepEqual(before, after) {
		t.Fatal("normal lifecycle writer falsely succeeded without a durable transition")
	}
	current, found, err := f.q.ReadLiquibaseSession(t.Context(), s.launch.Session.SessionID)
	handoffCheck(t, err)
	if !found || current.JobID != s.launch.Session.JobID || current.CloneID != s.launch.Session.CloneID || current.WorkerGeneration != s.launch.Session.WorkerGeneration || current.ExecutionFingerprint != s.launch.Session.ExecutionFingerprint || current.ProtectedConfigRef != s.launch.Session.ProtectedConfigRef {
		t.Fatal("normal lifecycle changed immutable session ownership")
	}
	phase := map[string]string{"transfer": "planned", "create": "create_requested", "attach": "created", "request-start": "start_requested", "running": "running", "stop-request": "stop_requested", "stop-ack": "stop_acknowledged", "stopped": "stopped"}[s.action]
	if phase != "" && current.RunnerPhase != phase {
		t.Fatal("normal lifecycle did not save the expected runner phase", current.RunnerPhase, phase)
	}
	if s.action == "ready" && (result.Ready.SessionID != current.SessionID || result.Ready.RunnerID != current.RunnerID || result.Ready.ReadyDigest != pgDigest("7") || result.Ready.ReadyBytes != 100 || result.Ready.VerifiedAt != mainPathJournalUTC) {
		t.Fatal("readiness lost its complete proof")
	}
	if s.action == "plan-child" && (result.Invocation.SessionID != current.SessionID || result.Invocation.Attempt.JobID != current.JobID || result.Invocation.Attempt.TaskID != "one" || result.Invocation.Attempt.CloneID != current.CloneID || result.Invocation.Attempt.ExecutionDigest != s.launch.ExecutionDigest || result.Invocation.Attempt.Phase != "planned") {
		t.Fatal("planned child lost exact immutable owner")
	}
	if s.action == "complete-child" || s.action == "db-stop" {
		if result.Evidence < 1 {
			t.Fatal("completed observation returned no durable evidence")
		}
	}
	if s.action == "db-stop" && current.DBPhase != "stopped" || s.action == "restart" && current.DBPhase != "restart_requested" || s.action == "db-ready" && current.DBPhase != "running" {
		t.Fatal("normal lifecycle lost database phase")
	}
	if s.action == "publish" && (current.CursorKind != "state" || current.CursorID != s.entry.StateID || current.CursorPosition != s.launch.Session.StartPosition+1) {
		t.Fatal("publication did not move the exact cursor")
	}
	for table, raw := range before {
		if table == "sqlite_sequence" {
			continue
		}
		oldRows := f.namedRows(t, table, raw)
		newRows := f.namedRows(t, table, after[table])
		for _, row := range oldRows {
			if row["job_id"] != "main-path-job" && row["session_id"] != "main-path-session" && row["clone_id"] != "main-path-clone" {
				continue
			}
			preserved := false
			for _, candidate := range newRows {
				if reflect.DeepEqual(row, candidate) {
					preserved = true
				}
			}
			if !preserved {
				t.Fatal("normal lifecycle changed another job's complete history", table)
			}
		}
	}
	for _, row := range f.namedRows(t, "prepare_attempt_evidence", after["prepare_attempt_evidence"]) {
		if row["job_id"] != current.JobID || row["task_id"] != "one" {
			continue
		}
		facts := row["facts_json"].(string)
		if row["facts_digest"] != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(facts))) {
			t.Fatal("normal lifecycle produced an invalid evidence checksum")
		}
		var envelope struct {
			CloneID   string `json:"clone_id"`
			Execution string `json:"execution_digest"`
		}
		handoffCheck(t, json.Unmarshal([]byte(facts), &envelope))
		if envelope.CloneID != current.CloneID || envelope.Execution != s.launch.ExecutionDigest || row["worker_generation"] != float64(current.WorkerGeneration) {
			t.Fatal("normal lifecycle observation belongs to another owner")
		}
	}
	check, err := f.peer.Query("PRAGMA foreign_key_check")
	handoffCheck(t, err)
	if check.Next() {
		t.Fatal("normal lifecycle broke foreign-key ownership")
	}
	handoffCheck(t, check.Err())
	handoffCheck(t, check.Close())
}

func TestIssue174SessionLifecycleControls(t *testing.T) {
	for _, action := range append(append([]string(nil), issue174LifecycleMain...), issue174LifecycleStop...) {
		t.Run(action, func(t *testing.T) {
			seed := newIssue174LifecycleSeed(t, action)
			f, c := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			probes := 0
			c.probes = func() int { return probes }
			c.record = true
			result, err := seed.call(t, f, &probes)
			c.record = false
			handoffCheck(t, err)
			seed.assertControl(t, f, result, before)
		})
	}
}

func TestIssue174SessionLifecycleReadAndStatementRefusal(t *testing.T) {
	for _, action := range append(append([]string(nil), issue174LifecycleMain...), issue174LifecycleStop...) {
		t.Run(action, func(t *testing.T) {
			seed := newIssue174LifecycleSeed(t, action)
			positive, c := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			probes := 0
			c.probes = func() int { return probes }
			c.record = true
			result, err := seed.call(t, positive, &probes)
			c.record = false
			handoffCheck(t, err)
			seed.assertControl(t, positive, result, before)
			reads := append([]issue174MatrixRead(nil), c.reads...)
			writes := append([]issue174MatrixWrite(nil), c.writes...)
			if len(writes) == 0 {
				t.Fatal("normal lifecycle control reached no durable write")
			}
			for index, read := range reads {
				for _, mode := range []string{"query", "stream"} {
					t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
						f, refused := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						probes := 0
						refused.probes = func() int { return probes }
						refused.record, refused.failAt, refused.stream = true, index+1, mode == "stream"
						got, err := seed.call(t, f, &probes)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read {
							t.Fatal("unreadable lifecycle authority succeeded or missed its reached read", err, refused.hits)
						}
						if !reflect.DeepEqual(got, issue174LifecycleResult{}) {
							t.Fatal("unreadable lifecycle authority returned a partial result")
						}
						if probes != read.probes {
							t.Fatal("read refusal advanced or repeated the readiness observation", probes, read.probes)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					})
				}
			}
			for index, write := range writes {
				t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
					f, refused := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					probes := 0
					refused.record, refused.readonlyAt = true, index+1
					got, err := seed.call(t, f, &probes)
					refused.record = false
					var coded interface{ Code() int }
					if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
						t.Fatal("real READONLY missed its lifecycle statement or advanced", err, refused.nativeError)
					}
					if !reflect.DeepEqual(got, issue174LifecycleResult{}) {
						t.Fatal("refused lifecycle statement returned a partial result")
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}
