// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J01/J02: lost admission replies can be settled only by the complete original
// job/source/lease tuple. Readback never repairs missing or conflicting facts.
// See the approved coverage programme and the binding journal SP15 contract.
func TestIssue174AdmissionReadback(t *testing.T) {
	db, q, foreign, _ := mainPathSessionJournal(t)
	job, found, err := q.GetJob(t.Context(), foreign.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("missing real source job")
	}
	record, found, err := q.GetLiquibaseExecutionForJob(t.Context(), job.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("missing real source binding")
	}
	job.JobID, job.Status, job.StartedAt, job.Signature = "issue174-admission", "queued", nil, nil
	handoffCheck(t, q.AdmitLiquibaseJob(t.Context(), job, record.RequestedTag, record.BundleManifestDigest))
	seed := &issue174MatrixSeed{f: &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, db, q, foreign)}, snapshot: filepath.Join(t.TempDir(), "admitted.db")}
	_, err = db.ExecContext(t.Context(), "VACUUM INTO ?", seed.snapshot)
	handoffCheck(t, err)
	f, control := seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	control.record = true
	confirmed, err := f.q.ConfirmLiquibaseAdmission(t.Context(), job, record.RequestedTag, record.BundleManifestDigest)
	handoffCheck(t, err)
	control.record = false
	if !confirmed {
		t.Fatal("complete actual admission was not confirmed")
	}
	f.unchanged(t, before)
	for index, read := range control.reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
				f, c := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				c.record, c.failAt, c.stream = true, index+1, stream
				confirmed, err := f.q.ConfirmLiquibaseAdmission(t.Context(), job, record.RequestedTag, record.BundleManifestDigest)
				c.record = false
				if confirmed || err == nil || c.hits != 1 || len(c.reads) != index+1 || c.reads[index] != read {
					t.Fatal("unreadable admission granted confirmation", confirmed, err)
				}
				f.unchanged(t, before)
			})
		}
	}
	cases := []struct {
		name   string
		change func(*queue.JobRecord)
	}{
		{"owner", func(j *queue.JobRecord) { j.JobID = "foreign" }},
		{"status", func(j *queue.JobRecord) { j.Status = "running" }},
		{"purpose", func(j *queue.JobRecord) { j.Purpose = "cache_explain" }},
		{"kind", func(j *queue.JobRecord) { j.PrepareKind = "psql" }},
		{"image", func(j *queue.JobRecord) { j.ImageID = "postgres:16" }},
		{"plan-only", func(j *queue.JobRecord) { j.PlanOnly = true }},
		{"created", func(j *queue.JobRecord) { j.CreatedAt = issue174Later }},
		{"resolved-image", func(j *queue.JobRecord) { j.ResolvedImageID = pgDigest("0") }},
		{"lineage", func(j *queue.JobRecord) { j.LineageRef = "foreign" }},
		{"identity", func(j *queue.JobRecord) { j.IdentityDigest = "foreign" }},
		{"request", func(j *queue.JobRecord) { s := "{}"; j.RequestJSON = &s }},
		{"result", func(j *queue.JobRecord) { s := "{}"; j.ResultJSON = &s }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			f, _ := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			other := job
			item.change(&other)
			confirmed, err := f.q.ConfirmLiquibaseAdmission(t.Context(), other, record.RequestedTag, record.BundleManifestDigest)
			handoffCheck(t, err)
			if confirmed {
				t.Fatal("different admission was confirmed")
			}
			f.unchanged(t, before)
		})
	}
	for _, item := range []struct{ name, tag, bundle string }{
		{"tag", "different", record.BundleManifestDigest}, {"bundle", record.RequestedTag, pgDigest("0")},
	} {
		t.Run(item.name, func(t *testing.T) {
			f, _ := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			confirmed, err := f.q.ConfirmLiquibaseAdmission(t.Context(), job, item.tag, item.bundle)
			handoffCheck(t, err)
			if confirmed {
				t.Fatal("different source was confirmed")
			}
			f.unchanged(t, before)
		})
	}
}
