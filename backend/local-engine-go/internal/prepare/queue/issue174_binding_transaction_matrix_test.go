// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J01/J02/T01/T02: admission and immutable binding are atomic prerequisites,
// including the mounted-driver lease. Every reached refusal follows a real
// successful control with all installed schema guards retained.
type issue174BindingSeed struct {
	*issue174MatrixSeed
	action  string
	job     queue.JobRecord
	record  queue.LiquibaseExecutionRecord
	binding queue.ExecutionBinding
}

func (s *issue174BindingSeed) call(t *testing.T, f *issue174FailureFixture) error {
	t.Helper()
	switch s.action {
	case "admit":
		return f.q.AdmitLiquibaseJob(t.Context(), s.job, s.record.RequestedTag, s.record.BundleManifestDigest)
	case "embedded", "mounted":
		return f.q.BindLiquibaseExecution(t.Context(), s.job.JobID, s.record)
	case "step", "step-repeat":
		return f.q.BindStep(t.Context(), f.session.JobID, "execute-next", s.binding, mainPathJournalUTC)
	}
	t.Fatal("unknown binding boundary")
	return nil
}

func newIssue174BindingSeed(t *testing.T, action string) *issue174BindingSeed {
	t.Helper()
	db, q, foreign, _ := mainPathSessionJournal(t)
	job, found, err := q.GetJob(t.Context(), foreign.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("missing normally admitted foreign owner")
	}
	record, found, err := q.GetLiquibaseExecutionForJob(t.Context(), foreign.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("missing pinned foreign execution")
	}
	job.JobID, job.Status, job.StartedAt, job.Signature = "issue174-binding-matrix", "queued", nil, nil
	s := &issue174BindingSeed{action: action, job: job, record: record,
		issue174MatrixSeed: &issue174MatrixSeed{f: &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: db, q: q, session: foreign}}}}
	if action == "mounted" {
		s.record.ExecutionFingerprint, s.record.DriverMode, s.record.DriverArtifactRef = pgDigest("7"), "mounted", pgDigest("8")
	}
	if action == "embedded" || action == "mounted" {
		handoffCheck(t, q.AdmitLiquibaseJob(t.Context(), job, record.RequestedTag, record.BundleManifestDigest))
	}
	if strings.HasPrefix(action, "step") {
		s.binding, err = queue.ProjectLiquibaseStepBinding(record, `["update-count","1"]`, strings.Repeat("5", 64), "2", "author", "change.sql", strings.Repeat("3", 64))
		handoffCheck(t, err)
		if action == "step-repeat" {
			handoffCheck(t, s.call(t, s.f))
		}
	}
	s.snapshot = filepath.Join(t.TempDir(), "binding-prerequisite.db")
	_, err = db.ExecContext(t.Context(), "VACUUM INTO ?", s.snapshot)
	handoffCheck(t, err)
	return s
}

func (s *issue174BindingSeed) assertControl(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	// A repeat may verify the existing binding but cannot rewrite its history.
	if s.action == "step-repeat" {
		issue174ConsumerUnchanged(t, f.peer, before)
		return
	}
	after := issue174ConsumerInventory(t, f.peer)
	allowed := map[string]bool{}
	switch s.action {
	case "admit":
		allowed["prepare_jobs"], allowed["liquibase_job_bindings"], allowed["prepare_artifact_leases"] = true, true, true
		yes, err := f.q.ConfirmLiquibaseAdmission(t.Context(), s.job, s.record.RequestedTag, s.record.BundleManifestDigest)
		handoffCheck(t, err)
		if !yes {
			t.Fatal("successful admission lost its exact tuple")
		}
	case "embedded", "mounted":
		allowed["prepare_jobs"], allowed["liquibase_job_bindings"], allowed["liquibase_execution_bindings"], allowed["prepare_artifact_leases"] = true, true, true, true
		got, found, err := f.q.GetLiquibaseExecutionForJob(t.Context(), s.job.JobID)
		handoffCheck(t, err)
		if !found || !reflect.DeepEqual(got, s.record) {
			t.Fatal("successful binding lost immutable execution")
		}
		if s.action == "mounted" {
			var count int
			handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_artifact_leases WHERE owner_id=? AND artifact_kind='driver' AND artifact_digest=?", s.job.JobID, s.record.DriverArtifactRef).Scan(&count))
			if count != 1 {
				t.Fatal("mounted driver lost its durable exact lease")
			}
		}
	default:
		allowed["prepare_execution_bindings"], allowed["prepare_step_bindings"] = true, true
		var digest string
		handoffCheck(t, f.peer.QueryRow("SELECT execution_digest FROM prepare_step_bindings WHERE job_id=? AND task_id='execute-next'", f.session.JobID).Scan(&digest))
		if digest != s.binding.Digest {
			t.Fatal("successful step lost its exact binding")
		}
	}
	for table, old := range before {
		if !allowed[table] && after[table] != old {
			t.Fatal("binding changed unrelated authority", table)
		}
		if !allowed[table] {
			continue
		}
		for _, encoded := range strings.Split(old, "\n") {
			if encoded == "" {
				continue
			}
			var row []any
			handoffCheck(t, json.Unmarshal([]byte(encoded), &row))
			if (table == "prepare_jobs" || table == "liquibase_job_bindings") && len(row) > 0 && row[0] == s.job.JobID && (s.action == "embedded" || s.action == "mounted") {
				continue
			}
			retained := false
			for _, candidate := range strings.Split(after[table], "\n") {
				if candidate == encoded {
					retained = true
					break
				}
			}
			if !retained {
				t.Fatal("binding rewrote an existing immutable/foreign row", table)
			}
		}
	}
}

func TestIssue174BindingReachedTransactionRefusals(t *testing.T) {
	for _, action := range []string{"admit", "embedded", "mounted", "step", "step-repeat"} {
		t.Run(action, func(t *testing.T) {
			seed := newIssue174BindingSeed(t, action)
			f, c := issue174ZeroRowCopy(t, seed.issue174MatrixSeed)
			before := issue174ConsumerInventory(t, f.peer)
			c.record = true
			handoffCheck(t, seed.call(t, f))
			c.record = false
			seed.assertControl(t, f, before)
			for index, read := range c.reads {
				for _, stream := range []bool{false, true} {
					t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
						f, refused := issue174ZeroRowCopy(t, seed.issue174MatrixSeed)
						before := issue174ConsumerInventory(t, f.peer)
						refused.record, refused.failAt, refused.stream = true, index+1, stream
						err := seed.call(t, f)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.reads) != index+1 || refused.reads[index] != read {
							t.Fatal("unreadable binding prerequisite was accepted", err, refused.hits)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					})
				}
			}
			for index, write := range c.writes {
				t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
					f, refused := issue174ZeroRowCopy(t, seed.issue174MatrixSeed)
					before := issue174ConsumerInventory(t, f.peer)
					refused.record, refused.readonlyAt = true, index+1
					err := seed.call(t, f)
					refused.record = false
					var coded interface{ Code() int }
					if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
						t.Fatal("binding READONLY was not rolled back", err, refused.nativeError)
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}
