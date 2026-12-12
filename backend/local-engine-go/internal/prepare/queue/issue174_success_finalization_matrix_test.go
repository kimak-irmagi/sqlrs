// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T01/T02: include successful working-instance publication, not just failure
// and plan/explanation writers. Existing normal handoff builders provide every
// state, seal, grant and transfer row. Observation doubles qualify SQL ownership
// and settlement only; physical projection/native acceptance stays independent.
type issue174SuccessFinalizationSeed struct {
	*issue174MatrixSeed
	working workingHandoffFixture
	phase   string
}

func newIssue174SuccessFinalizationSeed(t *testing.T, phase string) *issue174SuccessFinalizationSeed {
	t.Helper()
	w := newWorkingHandoffFixture(t)
	w.ready(t)
	outcome := finalizationcodec.Outcome{Kind: finalizationcodec.PrepareSuccess, EventProfile: finalizationcodec.StatusResult, Prepare: &finalizationcodec.PrepareReference{InstanceID: w.entry.InstanceID, StateID: w.entry.StateID}}
	canonical, digest, err := finalizationcodec.Encode(outcome)
	handoffCheck(t, err)
	f := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, w.db, w.q, w.session), intent: queue.FinalizationSnapshot{JobID: w.session.JobID, Outcome: outcome, CanonicalJSON: canonical, Digest: digest, CreatedAt: w.entry.CreatedAt, InstancePin: w.entry.InstanceID}}
	if phase != "publish" {
		f.intent, err = w.q.PublishWorkingInstanceAndBeginFinalization(t.Context(), w.session, w.entry, w.binding, w.op)
		handoffCheck(t, err)
		handoffCheck(t, w.q.RetireTransferredLiquibaseSession(t.Context(), w.session, &handoffAbsence{db: w.db, session: w.session, database: w.binding.RuntimeRef}, mainPathJournalUTC))
	}
	if phase == "commit" {
		f.intent, err = w.q.ConfirmProjectionsRemoved(t.Context(), f.intent, &handoffProjectionProbe{db: w.db}, mainPathJournalUTC)
		handoffCheck(t, err)
	}
	file := filepath.Join(t.TempDir(), "normal-success-finalization.db")
	_, err = w.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174SuccessFinalizationSeed{issue174MatrixSeed: &issue174MatrixSeed{f: f, snapshot: file}, working: w, phase: phase}
}

func (s *issue174SuccessFinalizationSeed) copy(t *testing.T) (*issue174FailureFixture, *issue174LifecycleConnector) {
	t.Helper()
	return (&issue174LifecycleSeed{issue174MatrixSeed: s.issue174MatrixSeed}).copy(t)
}

func (s *issue174SuccessFinalizationSeed) call(t *testing.T, f *issue174FailureFixture, c *issue174LifecycleConnector) (queue.FinalizationSnapshot, error) {
	t.Helper()
	c.probes = func() int { return 0 }
	switch s.phase {
	case "publish":
		return f.q.PublishWorkingInstanceAndBeginFinalization(t.Context(), s.working.session, s.working.entry, s.working.binding, s.working.op)
	case "confirm":
		probe := &handoffProjectionProbe{db: f.db}
		c.probes = func() int { return probe.calls }
		return f.q.ConfirmProjectionsRemoved(t.Context(), f.intent, probe, mainPathJournalUTC)
	case "commit":
		return queue.FinalizationSnapshot{}, f.q.CommitFinalization(t.Context(), f.intent, issue174Later, "2026-11-08T12:00:01Z")
	}
	t.Fatal("unknown successful finalization phase")
	return queue.FinalizationSnapshot{}, nil
}

func (s *issue174SuccessFinalizationSeed) expected(t *testing.T, f *issue174FailureFixture) queue.FinalizationSnapshot {
	t.Helper()
	want := f.intent
	if s.phase == "confirm" {
		want.ProjectionsRemovedAt = mainPathJournalUTC
	}
	if s.phase == "commit" {
		want.InstancePin = ""
	}
	return want
}

func (s *issue174SuccessFinalizationSeed) assertReturned(t *testing.T, f *issue174FailureFixture, got queue.FinalizationSnapshot) {
	t.Helper()
	want := s.expected(t, f)
	if s.phase == "commit" {
		want = queue.FinalizationSnapshot{}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("successful publication/projection returned incomplete immutable intent")
	}
}

// This oracle uses only the independent peer. An indeterminate API result is
// checked separately and is never replaced with a synthetic successful result.
func (s *issue174SuccessFinalizationSeed) assertControl(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	after := issue174ConsumerInventory(t, f.peer)
	if reflect.DeepEqual(before, after) {
		t.Fatal("success writer reported a transition without a durable effect")
	}
	want := s.expected(t, f)
	actual, found, err := f.q.LoadFinalization(t.Context(), f.intent.JobID)
	handoffCheck(t, err)
	if !found || !reflect.DeepEqual(actual, want) {
		t.Fatal("success writer did not retain the exact selected intent")
	}
	pin, err := f.q.HasPublicationPin(t.Context(), s.working.entry.InstanceID)
	handoffCheck(t, err)
	if pin != (s.phase != "commit") {
		t.Fatal("publication pin was released before terminal commit or retained afterward")
	}
	allowed := map[string]bool{"prepare_liquibase_job_finalizations": true}
	if s.phase == "publish" {
		for _, table := range []string{"instances", "states", "prepare_tasks", "prepare_liquibase_session_disposals", "prepare_liquibase_capture_retirements"} {
			allowed[table] = true
		}
	}
	if s.phase == "publish" {
		oldStates := f.namedRows(t, "states", before["states"])
		newStates := f.namedRows(t, "states", after["states"])
		if len(newStates) != len(oldStates) {
			t.Fatal("instance publication added or removed a state")
		}
		for _, prior := range oldStates {
			wantState := make(map[string]any, len(prior))
			for key, value := range prior {
				wantState[key] = value
			}
			if prior["state_id"] == s.working.entry.StateID {
				uses, _ := prior["use_count"].(float64)
				wantState["use_count"], wantState["last_used_at"] = uses+1, s.working.entry.CreatedAt
			}
			preserved := false
			for _, state := range newStates {
				if reflect.DeepEqual(state, wantState) {
					preserved = true
				}
			}
			if !preserved {
				t.Fatal("publication changed state provenance or did not record exactly one use")
			}
		}
	}
	if s.phase == "commit" {
		for _, table := range []string{"prepare_jobs", "prepare_tasks", "prepare_events", "prepare_artifact_leases", "sqlite_sequence"} {
			allowed[table] = true
		}
	}
	for table, raw := range before {
		if !allowed[table] && after[table] != raw {
			t.Fatal("success writer changed unrelated runtime/access/state authority", table)
		}
		if !allowed[table] || table == "sqlite_sequence" {
			continue
		}
		oldRows, newRows := f.namedRows(t, table, raw), f.namedRows(t, table, after[table])
		for _, old := range oldRows {
			if old["job_id"] != "main-path-job" && old["session_id"] != "main-path-session" && old["clone_id"] != "main-path-clone" {
				continue
			}
			preserved := false
			for _, row := range newRows {
				if reflect.DeepEqual(old, row) {
					preserved = true
				}
			}
			if !preserved {
				t.Fatal("success writer changed another job's complete history", table)
			}
		}
	}
	var instanceID, stateID, runtime string
	handoffCheck(t, f.peer.QueryRow("SELECT instance_id,state_id,runtime_id FROM instances WHERE instance_id=?", s.working.entry.InstanceID).Scan(&instanceID, &stateID, &runtime))
	if instanceID != s.working.entry.InstanceID || stateID != s.working.entry.StateID || runtime != s.working.binding.RuntimeRef {
		t.Fatal("success writer changed the published instance's exact runtime/state")
	}
	var terminal int
	handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_events WHERE job_id=? AND task_id IS NULL AND (type='result' OR status IN ('succeeded','failed'))", f.intent.JobID).Scan(&terminal))
	if s.phase != "commit" {
		if terminal != 0 {
			t.Fatal("publication/projection emitted premature terminal events")
		}
		return
	}
	job, found, err := f.q.GetJob(t.Context(), f.intent.JobID)
	handoffCheck(t, err)
	if !found || job.Status != "succeeded" || job.FinishedAt == nil || *job.FinishedAt != issue174Later || job.ResultJSON == nil || job.ErrorJSON != nil || terminal != 2 {
		t.Fatal("terminal success lost its first time, logical result or single event pair")
	}
	var result map[string]any
	handoffCheck(t, json.Unmarshal([]byte(*job.ResultJSON), &result))
	if result["dsn"] != "" || result["instance_id"] != s.working.entry.InstanceID || result["state_id"] != s.working.entry.StateID || result["image_id"] != s.working.entry.ImageID || result["prepare_kind"] != "lb" {
		t.Fatal("durable success result lost logical references or persisted live credentials")
	}
}

func TestIssue174SuccessfulFinalizationReadAndStatementRefusal(t *testing.T) {
	for _, phase := range []string{"publish", "confirm", "commit"} {
		t.Run(phase, func(t *testing.T) {
			seed := newIssue174SuccessFinalizationSeed(t, phase)
			positive, c := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			c.record = true
			got, err := seed.call(t, positive, c)
			c.record = false
			handoffCheck(t, err)
			seed.assertReturned(t, positive, got)
			seed.assertControl(t, positive, before)
			for index, read := range c.reads {
				for _, mode := range []string{"query", "stream"} {
					t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
						f, refused := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						refused.record, refused.failAt, refused.stream = true, index+1, mode == "stream"
						partial, err := seed.call(t, f, refused)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || !reflect.DeepEqual(partial, queue.FinalizationSnapshot{}) {
							t.Fatal("unreadable successful finalization gained partial authority", err, refused.hits)
						}
						if refused.probes() != read.probes {
							t.Fatal("unreadable success authority repeated or advanced a metadata observation")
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
					partial, err := seed.call(t, f, refused)
					refused.record = false
					var coded interface{ Code() int }
					if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query || !reflect.DeepEqual(partial, queue.FinalizationSnapshot{}) {
						t.Fatal("success READONLY refusal missed its statement or escaped partial authority", err, refused.nativeError)
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}

func TestIssue174SuccessfulFinalizationSettlement(t *testing.T) {
	for _, phase := range []string{"publish", "confirm", "commit"} {
		t.Run(phase, func(t *testing.T) {
			seed := newIssue174SuccessFinalizationSeed(t, phase)
			positive, c := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			got, err := seed.call(t, positive, c)
			handoffCheck(t, err)
			seed.assertReturned(t, positive, got)
			seed.assertControl(t, positive, before)
			for _, fault := range []string{"busy", "lost-reply", "unreadable", "contradictory"} {
				t.Run(fault, func(t *testing.T) {
					f, control := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					var held *sql.Tx
					if fault == "busy" {
						var err error
						held, err = f.peer.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
						handoffCheck(t, err)
						defer held.Rollback()
						var count int
						handoffCheck(t, held.QueryRow("SELECT count(*) FROM prepare_jobs").Scan(&count))
					} else {
						control.armOnWrite = true
						if fault == "unreadable" {
							control.field = "unavailable"
						}
						if fault == "contradictory" {
							control.field = "outcome_digest"
						}
					}
					control.record = true
					got, err := seed.call(t, f, control)
					control.record = false
					if held != nil {
						handoffCheck(t, held.Rollback())
					}
					if control.probes() != c.probes() {
						t.Fatal("success settlement repeated its external observation")
					}
					if fault == "busy" {
						var coded interface{ Code() int }
						if !errors.As(err, &coded) || coded.Code() != 5 || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
							t.Fatal("success settlement did not reach actual COMMIT BUSY", err)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
						return
					}
					if control.commits != 1 {
						t.Fatal("did not lose one actual success COMMIT response", control.commits, err)
					}
					if fault == "lost-reply" {
						handoffCheck(t, err)
						seed.assertReturned(t, f, got)
					} else if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || control.handoffReplyConnector.reads == 0 || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
						t.Fatal("unverified success settlement lost uncertainty", err)
					}
					control.field = ""
					seed.assertControl(t, f, before)
				})
			}
		})
	}
}
