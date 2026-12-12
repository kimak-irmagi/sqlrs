// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
)

// T01/T02/J02: cancellation's pre-finalization writers have their own atomicity
// contracts. The terminal cancellation matrix starts after these transitions;
// it cannot qualify their read/DML failures. Build each earlier boundary with
// normal admission/intent/stop writers and keep every schema guard active.
type issue174CancelLifecycleSeed struct {
	*issue174MatrixSeed
	action string
}

var issue174CancelLifecycleActions = []string{"request", "save", "database", "capture", "discard"}

func (s *issue174CancelLifecycleSeed) call(t *testing.T, f *issue174FailureFixture, c *issue174LifecycleConnector) error {
	t.Helper()
	v := &issue174Absence{f: f.issue174DisposalFixture}
	c.probes = func() int { return v.calls }
	switch s.action {
	case "request":
		return f.q.RequestLiquibaseSessionCancellation(t.Context(), f.session, f.invocation, mainPathJournalUTC)
	case "save":
		return f.q.SaveLiquibaseSessionCancellationDisposal(t.Context(), f.session, f.invocation, mainPathJournalUTC)
	case "database":
		return f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, v, issue174Later)
	case "capture":
		return f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, v, issue174Later)
	case "discard":
		return f.q.DiscardCancelledLiquibaseSession(t.Context(), f.session, f.invocation, v, issue174Later)
	}
	t.Fatal("unknown cancellation lifecycle action")
	return nil
}
func newIssue174CancelLifecycle(t *testing.T, action string) *issue174CancelLifecycleSeed {
	t.Helper()
	db, q, session, execution := mainPathSessionJournal(t)
	i, err := q.PlanLiquibaseSessionInvocation(t.Context(), session, "execute", execution, mainPathInvocationPlan("cancel-lifecycle"))
	handoffCheck(t, err)
	template, found, err := q.GetJob(t.Context(), session.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("missing normal admission")
	}
	record, found, err := q.GetLiquibaseExecutionForJob(t.Context(), session.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("missing pinned execution")
	}
	template.JobID, template.Status, template.StartedAt, template.Signature = "cancel-lifecycle-foreign", "queued", nil, nil
	handoffCheck(t, q.AdmitLiquibaseJob(t.Context(), template, record.RequestedTag, record.BundleManifestDigest))
	handoffCheck(t, q.BindLiquibaseExecution(t.Context(), template.JobID, record))
	_, err = q.RequestJobCancellation(t.Context(), session.JobID, mainPathJournalUTC)
	handoffCheck(t, err)
	f := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, db, q, session), invocation: i}
	seed := &issue174CancelLifecycleSeed{issue174MatrixSeed: &issue174MatrixSeed{f: f}}
	reached := false
	for _, step := range issue174CancelLifecycleActions {
		seed.action = step
		if step == action {
			reached = true
			break
		}
		c := &issue174LifecycleConnector{}
		handoffCheck(t, seed.call(t, f, c))
		if step == "request" {
			handoffCheck(t, q.RequestLiquibaseSessionRunnerStop(t.Context(), f.session))
			handoffCheck(t, q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), f.session))
			handoffCheck(t, q.MarkLiquibaseSessionRunnerStopped(t.Context(), f.session))
			f.session.RunnerPhase = "stopped"
		}
	}
	if !reached {
		t.Fatal("unreachable cancellation boundary")
	}
	seed.snapshot = filepath.Join(t.TempDir(), "normal-cancellation-lifecycle.db")
	_, err = db.ExecContext(t.Context(), "VACUUM INTO ?", seed.snapshot)
	handoffCheck(t, err)
	return seed
}
func (s *issue174CancelLifecycleSeed) copy(t *testing.T) (*issue174FailureFixture, *issue174LifecycleConnector) {
	t.Helper()
	return (&issue174LifecycleSeed{issue174MatrixSeed: s.issue174MatrixSeed}).copy(t)
}
func (s *issue174CancelLifecycleSeed) assertControl(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	after := issue174ConsumerInventory(t, f.peer)
	if reflect.DeepEqual(before, after) {
		t.Fatal("cancellation writer reported a transition without a durable effect")
	}
	allowed := map[string]bool{}
	switch s.action {
	case "request":
		allowed["prepare_attempt_evidence"], allowed["sqlite_sequence"] = true, true
		var count int
		handoffCheck(t, f.peer.QueryRow(`SELECT count(*) FROM prepare_attempt_evidence WHERE job_id=? AND task_id=? AND attempt_no=? AND kind='cancellation_requested' AND worker_generation=? AND json_extract(facts_json,'$.clone_id')=? AND json_extract(facts_json,'$.execution_digest')=? AND json_extract(facts_json,'$.observation.session_id')=? AND json_extract(facts_json,'$.observation.runner_id')=?`, f.session.JobID, f.invocation.Attempt.TaskID, f.invocation.Attempt.AttemptNo, f.session.WorkerGeneration, f.session.CloneID, f.invocation.Attempt.ExecutionDigest, f.session.SessionID, f.session.RunnerID).Scan(&count))
		if count != 1 {
			t.Fatal("cancellation lost its exact attempt/session intent")
		}
	case "save":
		allowed["prepare_liquibase_session_disposals"], allowed["prepare_liquibase_capture_retirements"] = true, true
		var reason, authority, runner, database, at string
		handoffCheck(t, f.peer.QueryRow("SELECT reason,authority_ref,runner_id,db_runtime_id,requested_at FROM prepare_liquibase_session_disposals WHERE session_id=?", f.session.SessionID).Scan(&reason, &authority, &runner, &database, &at))
		if reason != "accepted_cancel" || authority != f.session.JobID || runner != f.session.RunnerID || database != f.database || at != mainPathJournalUTC {
			t.Fatal("cancellation disposal lost its original physical authority")
		}
		var missing int
		handoffCheck(t, f.peer.QueryRow(`SELECT count(*) FROM prepare_liquibase_capture_slots slot WHERE session_id=? AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_capture_retirements r WHERE r.session_id=slot.session_id AND r.job_id=slot.job_id AND r.task_id=slot.task_id AND r.attempt_no=slot.attempt_no AND r.reason='session_disposal' AND r.verified_at IS NULL)`, f.session.SessionID).Scan(&missing))
		if missing != 0 {
			t.Fatal("cancellation disposal omitted an exact unverified capture intent")
		}
	case "database", "capture":
		allowed["prepare_liquibase_session_disposals"] = true
		if s.action == "capture" {
			allowed["prepare_liquibase_capture_retirements"] = true
			allowed["prepare_liquibase_capture_slots"] = true
		}
		legacy := map[string]string{}
		for table := range mainPathJournalRows(t, f.peer) {
			legacy[table] = before[table]
		}
		expected := f.expectedPhase(t, legacy, s.action == "capture", issue174Later)
		for table, want := range expected {
			if after[table] != want {
				t.Fatal("cancellation absence/capture changed wrong authority", table)
			}
		}
	case "discard":
		for _, table := range []string{"prepare_clones", "prepare_step_attempts", "prepare_tasks", "prepare_liquibase_sessions", "prepare_liquibase_invocations", "prepare_artifact_leases", "prepare_attempt_evidence", "sqlite_sequence"} {
			allowed[table] = true
		}
		var phase, resolution, runner, clone, retired string
		handoffCheck(t, f.peer.QueryRow(`SELECT a.phase,a.resolution,s.runner_phase,c.phase,s.retired_at FROM prepare_step_attempts a JOIN prepare_liquibase_invocations i USING(job_id,task_id,attempt_no) JOIN prepare_liquibase_sessions s ON s.session_id=i.session_id JOIN prepare_clones c ON c.clone_id=s.clone_id WHERE a.job_id=? AND a.task_id=? AND a.attempt_no=?`, f.session.JobID, f.invocation.Attempt.TaskID, f.invocation.Attempt.AttemptNo).Scan(&phase, &resolution, &runner, &clone, &retired))
		if phase != "closed" || resolution != "discarded_clone" || runner != "retired" || clone != "released" || retired != issue174Later {
			t.Fatal("cancellation discard lost exact logical retirement")
		}
		var live int
		handoffCheck(t, f.peer.QueryRow(`SELECT (SELECT count(*) FROM prepare_liquibase_invocations WHERE session_id=?1 AND retired_at IS NOT ?2)+(SELECT count(*) FROM prepare_liquibase_capture_slots WHERE session_id=?1)`, f.session.SessionID, issue174Later).Scan(&live))
		if live != 0 {
			t.Fatal("cancellation discard left live invocation/capture ownership")
		}
		var taskStatus, finished, problem, message string
		handoffCheck(t, f.peer.QueryRow(`SELECT status,finished_at,json_extract(error_json,'$.code'),json_extract(error_json,'$.message') FROM prepare_tasks WHERE job_id=? AND task_id=?`, f.session.JobID, f.invocation.Attempt.TaskID).Scan(&taskStatus, &finished, &problem, &message))
		if taskStatus != "failed" || finished != issue174Later || problem != "cancelled" || message != "job cancelled" {
			t.Fatal("cancellation discard lost exact public task outcome")
		}
	}
	for table, raw := range before {
		if !allowed[table] && after[table] != raw {
			t.Fatal("cancellation changed unrelated persistent history", table)
		}
		if table == "sqlite_sequence" {
			continue
		}
		for _, old := range f.namedRows(t, table, raw) {
			if old["job_id"] != "cancel-lifecycle-foreign" {
				continue
			}
			unchanged := false
			for _, now := range f.namedRows(t, table, after[table]) {
				if reflect.DeepEqual(old, now) {
					unchanged = true
				}
			}
			if !unchanged {
				t.Fatal("cancellation changed the independently admitted foreign owner", table)
			}
		}
	}
	var terminal int
	handoffCheck(t, f.peer.QueryRow("SELECT (SELECT count(*) FROM prepare_liquibase_job_finalizations WHERE job_id=?1)+(SELECT count(*) FROM prepare_jobs WHERE job_id=?1 AND (finished_at IS NOT NULL OR result_json IS NOT NULL))", f.session.JobID).Scan(&terminal))
	if terminal != 0 {
		t.Fatal("private cancellation cleanup granted terminal outcome authority")
	}
}
func TestIssue174CancellationLifecycleReadAndStatementRefusal(t *testing.T) {
	for _, action := range issue174CancelLifecycleActions {
		t.Run(action, func(t *testing.T) {
			seed := newIssue174CancelLifecycle(t, action)
			f, c := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			c.record = true
			err := seed.call(t, f, c)
			c.record = false
			handoffCheck(t, err)
			seed.assertControl(t, f, before)
			for index, read := range c.reads {
				for _, stream := range []bool{false, true} {
					t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
						f, refused := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						refused.record, refused.failAt, refused.stream = true, index+1, stream
						err := seed.call(t, f, refused)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || refused.probes() != read.probes {
							t.Fatal("unreadable cancellation authority advanced or repeated observation", err)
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
					err := seed.call(t, f, refused)
					refused.record = false
					var coded interface{ Code() int }
					if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
						t.Fatal("cancellation missed actual READONLY boundary or advanced", err, refused.nativeError)
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}
