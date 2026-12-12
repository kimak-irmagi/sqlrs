package queue_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// RF01–RF03: constructed consumer state, explicitly authorized by
// issue174-consumer-fixture-proposal-2026-11-24.md. Normal builders provide all
// available history. Only missing producer transitions use the recorded SQL.
// These are current-schema metadata fixtures, not released/native histories.
type issue174ConsumerFixture struct {
	*issue174FailureFixture
	steps int
}

// construct keeps all guards active and records ordered SQL plus input and
// schema digests in the test transcript. A rejected transition is a fixture
// prerequisite failure, never permission to disable a guard.
func (f *issue174ConsumerFixture) construct(t *testing.T, query string, args ...any) {
	t.Helper()
	var foreignKeys, ignoredChecks int
	handoffCheck(t, f.db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys))
	handoffCheck(t, f.db.QueryRow("PRAGMA ignore_check_constraints").Scan(&ignoredChecks))
	if foreignKeys != 1 || ignoredChecks != 0 {
		t.Fatal("constructed consumer state requires active schema guards")
	}
	rows, err := f.db.Query("SELECT type,name,tbl_name,coalesce(sql,'') FROM sqlite_schema ORDER BY type,name")
	handoffCheck(t, err)
	h := sha256.New()
	for rows.Next() {
		var kind, name, table, ddl string
		handoffCheck(t, rows.Scan(&kind, &name, &table, &ddl))
		encoded, err := json.Marshal([]string{kind, name, table, ddl})
		handoffCheck(t, err)
		_, _ = h.Write(encoded)
	}
	handoffCheck(t, rows.Err())
	handoffCheck(t, rows.Close())
	inputs, err := json.Marshal(args)
	handoffCheck(t, err)
	f.steps++
	t.Logf("constructed consumer state step=%d schema_sha256=%x input_sha256=%x SQL=%s", f.steps, h.Sum(nil), sha256.Sum256(inputs), query)
	result, err := f.db.Exec(query, args...)
	handoffCheck(t, err)
	n, err := result.RowsAffected()
	handoffCheck(t, err)
	if n != 1 {
		t.Fatal("constructed transition did not affect exactly one row", n)
	}
	check, err := f.db.Query("PRAGMA foreign_key_check")
	handoffCheck(t, err)
	if check.Next() {
		t.Fatal("constructed state has a foreign-key violation")
	}
	handoffCheck(t, check.Err())
	handoffCheck(t, check.Close())
}

type issue174ConsumerVariant struct {
	childState, nonstartEvidence string
	unknownPolicy                string
}

func newIssue174Consumer(t *testing.T, reason string) *issue174ConsumerFixture {
	t.Helper()
	return newIssue174ConsumerVariant(t, reason, issue174ConsumerVariant{})
}

func newIssue174ConsumerVariant(t *testing.T, reason string, variant issue174ConsumerVariant) *issue174ConsumerFixture {
	t.Helper()
	if reason == "unknown_discard" && variant.unknownPolicy == "" {
		f := &issue174ConsumerFixture{issue174FailureFixture: newIssue174Failure(t, "stopped")}
		f.construct(t, `INSERT INTO prepare_liquibase_session_disposals(session_id,reason,authority_ref,requested_at,runner_id,db_runtime_id)
SELECT ?, 'unknown_discard', CAST(evidence_id AS TEXT), ?, ?, ? FROM prepare_attempt_evidence
WHERE job_id=? AND task_id=? AND attempt_no=? AND kind='executor_inspection'
AND json_extract(facts_json,'$.observation.runner_stopped')=1`, f.session.SessionID, mainPathJournalUTC, f.session.RunnerID, f.database, f.session.JobID, f.invocation.Attempt.TaskID, f.invocation.Attempt.AttemptNo)
		return f
	}
	p := newPlanningDBFixture(t, 0)
	states := []string{strings.Repeat("5", 64), strings.Repeat("6", 64), strings.Repeat("7", 64)}
	if reason == "cache_selected" {
		// Independently publish the exact target with the normal state writer.
		// It belongs to the unrelated original job, not the constructed selection.
		source, found, err := p.q.ReadLiquibaseSession(t.Context(), "main-path-session")
		handoffCheck(t, err)
		if !found {
			t.Fatal("missing independent publisher")
		}
		i := mainPathNextInvocation(t, p.q, source, pgDigest("9"), "execute", "rf-source")
		mainPathPublishStep(t, p.db, p.q, source, i, strings.Repeat("2", 64))
		states = []string{strings.Repeat("2", 64), strings.Repeat("3", 64), strings.Repeat("4", 64)}
	}
	p.complete(t)
	p.retireCapture(t)
	var launch queue.LiquibaseSessionLaunch
	if variant.unknownPolicy == "" {
		launch = p.firstLaunchWithStates(t, states)
	} else {
		launch = issue174ConsumerPolicyLaunch(t, p, states, variant.unknownPolicy)
		variant.childState = "completed"
	}
	s, err := p.q.TransferPlanningDBToFirstSession(t.Context(), launch)
	handoffCheck(t, err)
	handoffCheck(t, p.q.RequestLiquibaseSessionRunnerCreate(t.Context(), s))
	s.RunnerID = strings.Repeat("c", 64)
	handoffCheck(t, p.q.AttachLiquibaseSessionRunner(t.Context(), s, s.RunnerID))
	handoffCheck(t, p.q.RequestLiquibaseSessionRunnerStart(t.Context(), s))
	handoffCheck(t, p.q.MarkLiquibaseSessionRunnerRunning(t.Context(), s))
	s.RunnerPhase = "running"
	_, err = p.q.RecordLiquibaseSessionReadiness(t.Context(), s, mainPathJournalReady{db: p.db, want: s}, mainPathJournalUTC)
	handoffCheck(t, err)
	i, err := p.q.PlanLiquibaseSessionInvocation(t.Context(), s, "one", launch.ExecutionDigest, mainPathInvocationPlan("rf-child"))
	handoffCheck(t, err)
	if variant.childState == "started" || variant.childState == "completed" {
		handoffCheck(t, p.q.RequestLiquibaseSessionExec(t.Context(), s, i, mainPathJournalUTC))
		if variant.childState == "completed" {
			_, err := p.q.CompleteLiquibaseSessionInvocation(t.Context(), s, i, queue.LiquibaseInvocationCompletion{ExitCode: 7, ManifestDigest: pgDigest("e"), ManifestBytes: 500}, mainPathJournalUTC)
			handoffCheck(t, err)
		}
	}
	handoffCheck(t, p.q.RequestLiquibaseSessionRunnerStop(t.Context(), s))
	handoffCheck(t, p.q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), s))
	handoffCheck(t, p.q.MarkLiquibaseSessionRunnerStopped(t.Context(), s))
	s, _, err = p.q.ReadLiquibaseSession(t.Context(), s.SessionID)
	handoffCheck(t, err)
	base := issue174PublishedPeer(t, p.db, p.q, s)
	f := &issue174ConsumerFixture{issue174FailureFixture: &issue174FailureFixture{issue174DisposalFixture: base, invocation: i,
		retireOperation: func(t *testing.T) { t.Helper(); handoffCheck(t, p.access.RetireOperation(t.Context(), p.op)) }}}
	if reason == "cache_selected" {
		f.construct(t, `INSERT INTO prepare_liquibase_cache_selections(job_id,task_id,attempt_no,session_id,clone_id,worker_generation,execution_digest,target_state_id,selected_at) VALUES(?,?,?,?,?,?,?,?,?)`, s.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo, s.SessionID, s.CloneID, s.WorkerGeneration, i.Attempt.ExecutionDigest, states[0], mainPathJournalUTC)
		key, err := json.Marshal([]any{s.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo})
		handoffCheck(t, err)
		f.construct(t, `INSERT INTO prepare_liquibase_session_disposals(session_id,reason,authority_ref,requested_at,runner_id,db_runtime_id) VALUES(?,'cache_selected',?,?,?,?)`, s.SessionID, string(key), mainPathJournalUTC, s.RunnerID, f.database)
	} else if reason == "unknown_discard" {
		f.construct(t, `INSERT INTO prepare_liquibase_session_disposals(session_id,reason,authority_ref,requested_at,runner_id,db_runtime_id)
SELECT ?, 'unknown_discard', CAST(evidence_id AS TEXT), ?, ?, ? FROM prepare_attempt_evidence
WHERE job_id=? AND task_id=? AND attempt_no=? AND kind='executor_inspection'
AND json_extract(facts_json,'$.observation.runner_stopped')=1`, s.SessionID, mainPathJournalUTC, s.RunnerID, f.database, s.JobID, i.Attempt.TaskID, i.Attempt.AttemptNo)
	} else {
		a := i.Attempt
		envelope := map[string]any{"clone_id": a.CloneID, "execution_digest": a.ExecutionDigest, "observation": map[string]any{"session_id": s.SessionID, "runner_id": s.RunnerID, "never_started": true}}
		switch variant.nonstartEvidence {
		case "clone":
			envelope["clone_id"] = "foreign"
		case "execution":
			envelope["execution_digest"] = pgDigest("b")
		case "observation":
			envelope["observation"] = nil
		}
		facts, err := json.Marshal(envelope)
		handoffCheck(t, err)
		scope := fmt.Sprintf("attempt-scope-v1\n%s\n%s\n%d\n%s\n%s", a.JobID, a.TaskID, a.AttemptNo, a.CloneID, a.ExecutionDigest)
		scopeDigest, factsDigest := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(scope))), fmt.Sprintf("sha256:%x", sha256.Sum256(facts))
		if variant.nonstartEvidence == "scope" {
			scopeDigest = pgDigest("b")
		}
		if variant.nonstartEvidence == "checksum" {
			factsDigest = pgDigest("b")
		}
		f.construct(t, `INSERT INTO prepare_attempt_evidence(job_id,task_id,attempt_no,kind,scope_digest,facts_json,facts_digest,worker_generation,observed_at) VALUES(?,?,?,'never_started',?,?,?,?,?)`, a.JobID, a.TaskID, a.AttemptNo, scopeDigest, string(facts), factsDigest, a.WorkerGeneration, mainPathJournalUTC)
		f.construct(t, `INSERT INTO prepare_liquibase_session_disposals(session_id,reason,authority_ref,requested_at,runner_id,db_runtime_id,nonstart_basis,nonstart_scope_digest,nonstart_observation_digest,nonstart_observed_at)
SELECT ?, 'proven_nonstart', CAST(evidence_id AS TEXT), ?, ?, ?, 'attempt',scope_digest,facts_digest,observed_at FROM prepare_attempt_evidence WHERE job_id=? AND task_id=? AND attempt_no=? AND kind='never_started'`, s.SessionID, mainPathJournalUTC, s.RunnerID, f.database, a.JobID, a.TaskID, a.AttemptNo)
	}
	f.intent, err = p.q.SelectLiquibaseJobFailure(t.Context(), s.JobID, handoffFailure(), issue174Later)
	handoffCheck(t, err)
	return f
}

// Use the normal task/binding/session writers to pin a different declared
// policy. An immutable existing binding is never edited to create a fault.
func issue174ConsumerPolicyLaunch(t *testing.T, p *planningDBFixture, states []string, policy string) queue.LiquibaseSessionLaunch {
	t.Helper()
	imageKind, stateKind := "image", "state"
	tasks := []queue.TaskRecord{{JobID: p.attempt.JobID, TaskID: "plan", Position: 0, Type: "plan", Status: "succeeded"}}
	for i, name := range []string{"one", "two", "three"} {
		kind, input := imageKind, p.clone.SourceImageID
		if i > 0 {
			kind, input = stateKind, states[i-1]
		}
		change := p.changes[i]
		tasks = append(tasks, queue.TaskRecord{JobID: p.attempt.JobID, TaskID: name, Position: i + 1, Type: "state_execute", Status: "queued", InputKind: &kind, InputID: &input, OutputStateID: &states[i], TaskHash: &change.SQLHash, ChangesetID: &change.ID, ChangesetAuthor: &change.Author, ChangesetPath: &change.Path})
	}
	tasks = append(tasks, queue.TaskRecord{JobID: p.attempt.JobID, TaskID: "prepare-instance", Position: 4, Type: "prepare_instance", Status: "queued", InputKind: &stateKind, InputID: &states[2]})
	handoffCheck(t, p.q.AppendPlanningSuffix(t.Context(), p.attempt.JobID, tasks))
	running := "running"
	handoffCheck(t, p.q.UpdateTask(t.Context(), p.attempt.JobID, "one", queue.TaskUpdate{Status: &running}))
	b := queue.ExecutionBinding{Digest: pgDigest("8"), PrepareKind: "lb", CommandDigest: pgDigest("8"), InputManifestDigest: p.record.BundleManifestDigest, ExecutorImageDigest: p.record.ImageManifestDigest, TargetIdentityDigest: p.record.TargetIdentityDigest, PolicyRevision: "lb-container-v2", EffectScope: "unknown", AdapterBindingDigest: p.record.ExecutionFingerprint}
	if policy == "clone-confined" {
		b.EffectScope = "clone_confined"
	}
	if policy == "clone-confined" || policy == "enforced" {
		b.EnforcementDigest = pgDigest("7")
	}
	handoffCheck(t, p.q.BindStep(t.Context(), p.attempt.JobID, "one", b, mainPathJournalUTC))
	return queue.LiquibaseSessionLaunch{Session: queue.LiquibaseSessionRecord{SessionID: "retained-session", JobID: p.attempt.JobID, CloneID: p.clone.ID, SessionNo: 1, WorkerGeneration: 1, ExecutionFingerprint: p.record.ExecutionFingerprint, StartKind: "image", StartID: p.clone.SourceImageID, StartPosition: 1, PlannedRunnerName: "sqlrs-lb-retained-session", RunnerConfigDigest: pgDigest("8"), CaptureHelperDigest: pgDigest("6"), ProtectedConfigRef: "retained-session-input", CreatedAt: mainPathJournalUTC}, Clone: p.clone, FirstTaskID: "one", ExecutionDigest: b.Digest, HelperLeaseID: "retained-session-helper"}
}

// assertSaved preserves every original row; the only allowed additions are
// complete capture-retirement intents. It never asserts native absence.
func (f *issue174ConsumerFixture) assertSaved(t *testing.T, before map[string]string) {
	t.Helper()
	after := issue174ConsumerInventory(t, f.peer)
	for table, old := range before {
		if table != "prepare_liquibase_capture_retirements" && after[table] != old {
			t.Fatal("consumer changed original authority/history", table)
		}
	}
	old := f.namedRows(t, "prepare_liquibase_capture_retirements", before["prepare_liquibase_capture_retirements"])
	got := f.namedRows(t, "prepare_liquibase_capture_retirements", after["prepare_liquibase_capture_retirements"])
	if len(got) != len(old)+1 {
		t.Fatal("missing exact capture retirement")
	}
	var own int
	for _, row := range got {
		if row["session_id"] != f.session.SessionID {
			continue
		}
		own++
		key, err := json.Marshal([]any{"lb-capture-disposal-v1", f.session.SessionID, f.session.JobID, f.invocation.Attempt.TaskID, f.invocation.Attempt.AttemptNo})
		handoffCheck(t, err)
		want := map[string]any{"retirement_ref": fmt.Sprintf("capture-disposal-%x", sha256.Sum256(key)), "job_id": f.session.JobID, "task_id": f.invocation.Attempt.TaskID, "attempt_no": float64(f.invocation.Attempt.AttemptNo), "session_id": f.session.SessionID, "reason": "session_disposal", "requested_at": issue174Later, "verified_at": nil, "absence_kind": nil}
		if !reflect.DeepEqual(row, want) {
			t.Fatal("incomplete retirement intent")
		}
	}
	if own != 1 {
		t.Fatal("wrong session retirement count", own)
	}
	for _, prior := range old {
		found := false
		for _, current := range got {
			if reflect.DeepEqual(prior, current) {
				found = true
			}
		}
		if !found {
			t.Fatal("consumer changed prior capture history")
		}
	}
}

func TestIssue174ConsumerPositiveControls(t *testing.T) {
	for _, reason := range []string{"cache_selected", "proven_nonstart", "unknown_discard"} {
		t.Run(reason, func(t *testing.T) {
			f := newIssue174Consumer(t, reason)
			before := issue174ConsumerInventory(t, f.peer)
			handoffCheck(t, f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later))
			f.assertSaved(t, before)
			after := issue174ConsumerInventory(t, f.peer)
			handoffCheck(t, f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later))
			issue174ConsumerUnchanged(t, f.peer, after)
		})
	}
}

// Include SQLite's AUTOINCREMENT state as well as every application table.
// Independent peers must see no consumed evidence IDs after a refused writer.
func issue174ConsumerInventory(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	result := mainPathJournalRows(t, db)
	var sequence string
	handoffCheck(t, db.QueryRow(`SELECT coalesce(group_concat(row,char(10)),'') FROM (SELECT json_array(name,seq) AS row FROM sqlite_sequence ORDER BY name)`).Scan(&sequence))
	result["sqlite_sequence"] = sequence
	return result
}

func issue174ConsumerUnchanged(t *testing.T, db *sql.DB, before map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(issue174ConsumerInventory(t, db), before) {
		t.Fatal("consumer changed complete independent inventory")
	}
}

func TestIssue174NonstartConsumerRefusesContradictoryHistory(t *testing.T) {
	variants := map[string]issue174ConsumerVariant{
		"planned-control": {},
		"started":         {childState: "started"},
		"completed":       {childState: "completed"},
		"scope":           {nonstartEvidence: "scope"},
		"checksum":        {nonstartEvidence: "checksum"},
		"clone":           {nonstartEvidence: "clone"},
		"execution":       {nonstartEvidence: "execution"},
		"observation":     {nonstartEvidence: "observation"},
	}
	// Establish the valid control before constructing any contradictory history.
	for _, name := range []string{"planned-control", "started", "completed", "scope", "checksum", "clone", "execution", "observation"} {
		t.Run(name, func(t *testing.T) {
			f := newIssue174ConsumerVariant(t, "proven_nonstart", variants[name])
			before := issue174ConsumerInventory(t, f.peer)
			err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
			if name == "planned-control" {
				handoffCheck(t, err)
				f.assertSaved(t, before)
			} else {
				if err == nil {
					t.Fatal("contradictory nonstart history gained cleanup authority")
				}
				issue174ConsumerUnchanged(t, f.peer, before)
			}
		})
	}
}

func TestIssue174UnknownConsumerRequiresPinnedUnknownPolicy(t *testing.T) {
	for _, policy := range []string{"unknown-control", "clone-confined", "enforced"} {
		t.Run(policy, func(t *testing.T) {
			f := newIssue174ConsumerVariant(t, "unknown_discard", issue174ConsumerVariant{unknownPolicy: policy})
			before := issue174ConsumerInventory(t, f.peer)
			err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
			if policy == "unknown-control" {
				handoffCheck(t, err)
				f.assertSaved(t, before)
			} else {
				if err == nil {
					t.Fatal("different effect policy gained unknown-discard authority")
				}
				issue174ConsumerUnchanged(t, f.peer, before)
			}
		})
	}
}

func TestIssue174UnknownConsumerRefusesAmbiguousStopAnchor(t *testing.T) {
	f := newIssue174Consumer(t, "unknown_discard")
	// Qualify the original authority before introducing a second schema-valid
	// stop observation. Its existence cannot select an arbitrary minimum anchor.
	before := issue174ConsumerInventory(t, f.peer)
	handoffCheck(t, f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later))
	f.assertSaved(t, before)
	f.construct(t, `INSERT INTO prepare_attempt_evidence(job_id,task_id,attempt_no,kind,scope_digest,facts_json,facts_digest,worker_generation,observed_at)
SELECT job_id,task_id,attempt_no,kind,scope_digest,facts_json,facts_digest,worker_generation,observed_at FROM prepare_attempt_evidence
WHERE job_id=? AND task_id=? AND attempt_no=? AND kind='executor_inspection' AND json_extract(facts_json,'$.observation.runner_stopped')=1`, f.session.JobID, f.invocation.Attempt.TaskID, f.invocation.Attempt.AttemptNo)
	before = issue174ConsumerInventory(t, f.peer)
	if err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later); err == nil {
		t.Fatal("ambiguous stop chain gained disposal authority")
	}
	issue174ConsumerUnchanged(t, f.peer, before)
}

// Persisted identities are protected before consumer reads as well. These
// cases prove actual immutable guards; they do not claim malformed persisted
// tuples passed admission or count unreachable malformed-read branches as hit.
func TestIssue174ConsumerAuthorityIsImmutable(t *testing.T) {
	for _, reason := range []string{"cache_selected", "proven_nonstart", "unknown_discard"} {
		t.Run(reason, func(t *testing.T) {
			f := newIssue174Consumer(t, reason)
			before := issue174ConsumerInventory(t, f.peer)
			handoffCheck(t, f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later))
			f.assertSaved(t, before)
			before = issue174ConsumerInventory(t, f.peer)
			queries := []string{
				`UPDATE prepare_liquibase_session_disposals SET authority_ref='foreign' WHERE session_id=?`,
				`UPDATE prepare_liquibase_session_disposals SET requested_at='invalid-time' WHERE session_id=?`,
				`UPDATE prepare_liquibase_session_disposals SET runner_id='foreign' WHERE session_id=?`,
				`UPDATE prepare_liquibase_session_disposals SET nonstart_observed_at='invalid-time' WHERE session_id=?`,
			}
			if reason == "cache_selected" {
				queries = append(queries,
					`UPDATE prepare_liquibase_cache_selections SET selected_at='invalid-time' WHERE session_id=?`,
					`UPDATE prepare_liquibase_cache_selections SET execution_digest='foreign' WHERE session_id=?`,
					`UPDATE prepare_liquibase_cache_selections SET target_state_id='foreign' WHERE session_id=?`,
					`UPDATE prepare_liquibase_cache_selections SET successor_session_id='foreign' WHERE session_id=?`,
					`UPDATE prepare_liquibase_cache_selections SET released_at='invalid-time',release_outcome_digest='foreign' WHERE session_id=?`)
			}
			for index, query := range queries {
				t.Run(fmt.Sprintf("guard_%02d", index+1), func(t *testing.T) {
					if _, err := f.db.Exec(query, f.session.SessionID); err == nil {
						t.Fatal("schema admitted changed disposal authority")
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}
