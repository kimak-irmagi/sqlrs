// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
)

// T01/T02/J02: a genuinely published managed instance keeps its access and
// publication pin through projection confirmation; only atomic terminal commit
// releases the pin. Copies preserve all normal publication/seal prerequisites.
func newIssue174MatrixPublished(t *testing.T, phase string) *issue174MatrixSeed {
	t.Helper()
	w := newWorkingHandoffFixture(t)
	w.ready(t)
	intent, err := w.q.PublishWorkingInstanceAndBeginFinalization(t.Context(), w.session, w.entry, w.binding, w.op)
	handoffCheck(t, err)
	handoffCheck(t, w.q.RetireTransferredLiquibaseSession(t.Context(), w.session, &handoffAbsence{db: w.db, session: w.session, database: w.binding.RuntimeRef}, mainPathJournalUTC))
	f := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, w.db, w.q, w.session), intent: intent}
	if phase == "commit" {
		f.intent, err = f.q.ConfirmProjectionsRemoved(t.Context(), f.intent, &issue174MatrixProjections{f: f}, mainPathJournalUTC)
		handoffCheck(t, err)
	}
	file := filepath.Join(t.TempDir(), "published-history.db")
	_, err = f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: f, snapshot: file, kind: "prepare-success", phase: phase}
}

func assertIssue174MatrixPublished(t *testing.T, s *issue174MatrixSeed, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	after := mainPathJournalRows(t, f.peer)
	allowed := map[string]bool{"prepare_liquibase_job_finalizations": true}
	if s.phase == "commit" {
		for _, table := range []string{"prepare_jobs", "prepare_tasks", "prepare_events", "prepare_artifact_leases"} {
			allowed[table] = true
		}
	}
	for table, raw := range before {
		if !allowed[table] && after[table] != raw {
			t.Fatal("publication finalizer changed unrelated history", table)
		}
	}
	var canonical, digest, removed string
	var pin sql.NullString
	handoffCheck(t, f.peer.QueryRow("SELECT outcome_json,outcome_digest,projections_removed_at,instance_pin FROM prepare_liquibase_job_finalizations WHERE job_id=?", f.intent.JobID).Scan(&canonical, &digest, &removed, &pin))
	if canonical != f.intent.CanonicalJSON || digest != f.intent.Digest || removed == "" || pin.Valid != (s.phase != "commit") {
		t.Fatal("publication finalization lost outcome, proof or pin")
	}
	if pin.Valid && pin.String != f.intent.Outcome.Prepare.InstanceID {
		t.Fatal("publication pin changed owner")
	}
	var instances, active int
	handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM instances WHERE instance_id=? AND state_id=?", f.intent.Outcome.Prepare.InstanceID, f.intent.Outcome.Prepare.StateID).Scan(&instances))
	handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM instance_access WHERE instance_ref=? AND stage='verified'", f.intent.Outcome.Prepare.InstanceID).Scan(&active))
	if instances != 1 || active != 1 {
		t.Fatal("finalization lost published instance or active access", instances, active)
	}
	if s.phase == "commit" {
		var status, dsn, instance, state string
		handoffCheck(t, f.peer.QueryRow("SELECT status,json_extract(result_json,'$.dsn'),json_extract(result_json,'$.instance_id'),json_extract(result_json,'$.state_id') FROM prepare_jobs WHERE job_id=?", f.intent.JobID).Scan(&status, &dsn, &instance, &state))
		if status != "succeeded" || dsn != "" || instance != f.intent.Outcome.Prepare.InstanceID || state != f.intent.Outcome.Prepare.StateID {
			t.Fatal("publication terminal result changed logical identity or stored access")
		}
	}
}

func TestIssue174PublishedTransactionMatrix(t *testing.T) {
	for _, phase := range []string{"confirm", "commit"} {
		t.Run(phase, func(t *testing.T) {
			seed := newIssue174MatrixPublished(t, phase)
			f, c := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			c.record = true
			handoffCheck(t, seed.call(t, f, c))
			c.record = false
			assertIssue174MatrixPublished(t, seed, f, before)
			for index, read := range c.reads {
				for _, stream := range []bool{false, true} {
					t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
						f, refused := seed.copy(t)
						before := mainPathJournalRows(t, f.peer)
						refused.record, refused.failAt, refused.stream = true, index+1, stream
						err := seed.call(t, f, refused)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || refused.probes() != read.probes {
							t.Fatal("publication authority read refusal advanced", err)
						}
						f.unchanged(t, before)
					})
				}
			}
			for index, write := range c.writes {
				if write.affected == 0 {
					continue
				}
				t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
					f, refused := seed.copy(t)
					before := mainPathJournalRows(t, f.peer)
					refused.record, refused.abortAt = true, index+1
					err := seed.call(t, f, refused)
					refused.record = false
					if err == nil || refused.hits != 1 || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
						t.Fatal("publication ABORT missed its reached boundary", err)
					}
					f.unchanged(t, before)
				})
			}
		})
	}
}
