// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
)

// W02/O03: a prior startup proof is not snapshot/publication authority.
// Existing ManagedAccess/StateFS/DBMS ports retain real journal/filesystem calls;
// the seal refusal is an actual additional SQLite ABORT trigger.
type issue174SnapshotFS struct {
	statefs.StateFS
	refuse bool
	calls  int
}

func (f *issue174SnapshotFS) EnsureStateDir(ctx context.Context, path string) error {
	f.calls++
	if f.refuse {
		return errIssue174WorkflowRefused
	}
	return f.StateFS.EnsureStateDir(ctx, path)
}

type issue174SnapshotDBMS struct {
	dbms.Connector
	prepares, resumes int
}

func (d *issue174SnapshotDBMS) PrepareSnapshot(ctx context.Context, i engineRuntime.Instance) error {
	d.prepares++
	if sink := engineRuntime.LogSinkFromContext(ctx); sink != nil {
		sink("snapshot-stop-observation")
	}
	return d.Connector.PrepareSnapshot(ctx, i)
}
func (d *issue174SnapshotDBMS) ResumeSnapshot(ctx context.Context, i engineRuntime.Instance) error {
	d.resumes++
	if sink := engineRuntime.LogSinkFromContext(ctx); sink != nil {
		sink("snapshot-resume-observation")
	}
	return d.Connector.ResumeSnapshot(ctx, i)
}

func TestIssue174SnapshotPublicationAuthority(t *testing.T) {
	for _, kind := range []string{"lb", "psql"} {
		for _, mode := range []string{"control", "snapshot-proof", "seal-refused", "state-directory"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				m, p, job, db, r := newIssue174Workflow(t)
				fs := &issue174SnapshotFS{StateFS: m.statefs, refuse: mode == "state-directory"}
				connector := &issue174SnapshotDBMS{Connector: m.dbms}
				m.statefs, m.dbms = fs, connector
				access := m.managedAccess
				verifications := 0
				refusedProof := false
				m.managedAccess = &issue174AccessObserver{verify: func(ctx context.Context, c dbms.ManagedConnection) (dbms.ManagedAccessProof, error) {
					proof, err := access.Verify(ctx, c)
					verifications++
					if mode == "snapshot-proof" && !refusedProof && err == nil && (kind == "psql" && verifications == 2 || kind == "lb" && r.invocations == 1) {
						refusedProof = true
						return dbms.ManagedAccessProof{}, errIssue174WorkflowRefused
					}
					return proof, err
				}, ensure: access.EnsurePassword}
				if mode == "seal-refused" {
					if _, err := db.Exec("CREATE TRIGGER issue174_snapshot_seal_denied BEFORE INSERT ON managed_state_seals BEGIN SELECT RAISE(ABORT,'issue174 seal refusal'); END"); err != nil {
						t.Fatal(err)
					}
				}
				var outcome preparecost.Outcome
				sql := &fakePsqlRunner{output: "SELECT 1\n"}
				if kind == "lb" {
					outcome = runIssue174Workflow(t, m, p, job)
				} else {
					m.async = false
					job = "issue174-snapshot-psql"
					m.idGen = func() (string, error) { return job, nil }
					m.psql = sql
					a, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
					if err != nil || a.JobID != job {
						t.Fatal("snapshot refusal bypassed admission", err)
					}
				}
				status, found := m.Get(job)
				if !found || m.getRunner(job) != nil {
					t.Fatal("snapshot consumer lost its public job/worker completion")
				}
				if mode == "control" {
					if status.Status != StatusSucceeded || status.Result == nil || kind == "lb" && outcome != preparecost.Succeeded || fs.calls == 0 || connector.prepares == 0 {
						t.Fatal("snapshot authority positive control failed", status.Error)
					}
					if kind == "psql" {
						events, err := m.queue.ListEventsSince(t.Context(), job, 0)
						if err != nil {
							t.Fatal(err)
						}
						foundStop, foundResume := false, false
						for _, event := range events {
							if event.Message == nil {
								continue
							}
							foundStop = foundStop || strings.Contains(*event.Message, "snapshot-stop-observation")
							foundResume = foundResume || strings.Contains(*event.Message, "snapshot-resume-observation")
						}
						if !foundStop || !foundResume {
							t.Fatal("snapshot log sink lost stop/resume diagnostics")
						}
					}
					return
				}
				expected := StatusFailed
				expectedCode := "internal_error"
				if kind == "lb" {
					expected = "recovery_required"
					expectedCode = "recovery_required"
				}
				if status.Status != expected || status.Result != nil || status.Error == nil || status.Error.Code != expectedCode || kind == "lb" && (outcome != preparecost.Failed || status.Error.Details != "") {
					t.Fatal("snapshot refusal published or lost safe classification", outcome, status.Error)
				}
				if mode == "snapshot-proof" && (!refusedProof || connector.prepares != 0) {
					t.Fatal("failed fresh proof reached snapshot preparation", verifications, connector.prepares)
				}
				if mode == "seal-refused" && connector.prepares != 1 {
					t.Fatal("seal refusal did not follow exact stopped snapshot preparation", connector.prepares)
				}
				if mode == "state-directory" && fs.calls != 1 {
					t.Fatal("state directory refusal was retried", fs.calls)
				}
				for _, table := range []string{"states", "instances"} {
					var count int
					if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
						t.Fatal("snapshot refusal published metadata", table, count, err)
					}
				}
				if kind == "psql" {
					wantSQL := 1
					if mode == "state-directory" {
						wantSQL = 0
					}
					if len(sql.runs) != wantSQL || len(r.databases) != 0 {
						t.Fatal("psql snapshot refusal replayed SQL or leaked runtime", len(sql.runs), len(r.databases))
					}
				} else if r.invocations != 1 || r.starts != 1 {
					t.Fatal("normal snapshot refusal repeated SQL or replaced its owned DB", r.invocations, r.starts)
				}
			})
		}
	}
}
