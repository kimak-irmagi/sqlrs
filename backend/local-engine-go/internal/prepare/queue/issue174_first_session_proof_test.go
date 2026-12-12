// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J01/J02/P03: the existing trusted first-session proof rechecks a completed,
// physically released preview and the exact bound uncached continuation. This
// exercises the existing store contract without installing a recovery dispatcher.
func newIssue174FirstSessionProof(t *testing.T) (*issue174MatrixSeed, queue.LiquibaseSessionLaunch) {
	t.Helper()
	planning := newIssue174PlanningMatrix(t, "complete")
	handoffCheck(t, planning.call(t, planning.seed.f))
	p := planning.p
	probe := p.retireCapture(t)
	handoffCheck(t, p.q.ReleasePlanningClone(t.Context(), p.attempt, 1, probe))
	launch := p.firstLaunch(t)
	launch.Clone.ID = "issue174-first-fresh-clone"
	launch.Clone.Generation = 2
	launch.Clone.Ref = "jobs/" + p.attempt.JobID + "/runtime_first_fresh"
	launch.Clone.PlannedRuntimeName = "sqlrs-db-issue174-first-fresh"
	launch.Session.CloneID = launch.Clone.ID
	launch.RequireFirstSessionProof = true
	snapshot := filepath.Join(t.TempDir(), "first-session-history.db")
	_, err := p.db.ExecContext(t.Context(), "VACUUM INTO ?", snapshot)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: planning.seed.f, snapshot: snapshot, kind: "first-session", phase: "admit"}, launch
}

// J01/J02: corrupt one returned task observation over the unchanged completed
// history. A first-session admission cannot infer a chain from partial or
// contradictory task identities. See the approved coverage programme's journal
// family and the reusable-container no-history proof.
func TestIssue174FirstSessionTaskObservation(t *testing.T) {
	seed, launch := newIssue174FirstSessionProof(t)
	positive, native := seed.copy(t)
	before := mainPathJournalRows(t, positive.peer)
	session, err := positive.q.PlanLiquibaseSession(t.Context(), launch)
	handoffCheck(t, err)
	assertIssue174FirstSessionProof(t, positive, before, session)
	const tasks = "SELECT job_id,task_id,position,type,status,planner_kind,input_kind,input_id,image_id,resolved_image_id,task_hash,output_state_id,cached,instance_mode,changeset_id,changeset_author,changeset_path"
	cases := []struct {
		name        string
		row, column int
		value       driver.Value
	}{
		{"plan-identity", 0, 1, "foreign"}, {"plan-incomplete", 0, 4, "queued"},
		{"scan", 1, 2, struct{}{}}, {"missing-execution", 1, 3, "prepare_instance"},
		{"missing-input-kind", 1, 6, nil}, {"missing-input-id", 1, 7, nil}, {"missing-output", 1, 11, nil},
		{"missing-change-id", 1, 14, nil}, {"foreign-change-id", 1, 14, "foreign"},
		{"missing-author", 1, 15, nil}, {"foreign-author", 1, 15, "foreign"},
		{"missing-path", 1, 16, nil}, {"foreign-path", 1, 16, "foreign"},
		{"missing-hash", 1, 10, nil}, {"empty-hash", 1, 10, ""},
		{"foreign-source-kind", 1, 6, "state"}, {"foreign-source-id", 1, 7, "foreign"},
		{"failed-candidate", 1, 4, "failed"},
		{"broken-chain-kind", 2, 6, "image"}, {"broken-chain-id", 2, 7, "foreign"},
		{"success-after-candidate", 2, 4, "succeeded"}, {"failed-after-candidate", 2, 4, "failed"},
		{"running-after-candidate", 3, 4, "running"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			f, _ := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			var file string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
			c := &issue174OwnerObservation{handoffReplyConnector: handoffReplyConnector{path: file, native: native.native}, prefix: tasks, column: item.column, value: item.value, skipRows: item.row}
			db := sql.OpenDB(c)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { _ = db.Close() })
			q, err := queue.New(db)
			handoffCheck(t, err)
			got, err := q.PlanLiquibaseSession(t.Context(), launch)
			if err == nil || c.hits != 1 || !reflect.DeepEqual(got, queue.LiquibaseSessionRecord{}) {
				t.Fatal("contradictory first-session task granted admission", err, c.hits)
			}
			f.unchanged(t, before)
		})
	}
}

func assertIssue174FirstSessionProof(t *testing.T, f *issue174FailureFixture, before map[string]string, want queue.LiquibaseSessionRecord) {
	t.Helper()
	after := mainPathJournalRows(t, f.peer)
	for table, raw := range before {
		if table != "prepare_clones" && table != "prepare_liquibase_sessions" && table != "prepare_artifact_leases" && after[table] != raw {
			t.Fatal("first admission changed prior/foreign history", table)
		}
	}
	got, found, err := f.q.ReadLiquibaseSession(t.Context(), want.SessionID)
	handoffCheck(t, err)
	if !found || !reflect.DeepEqual(got, want) || got.CursorKind != "image" || got.CursorID != got.StartID || got.RunnerPhase != "planned" || got.DBPhase != "running" {
		t.Fatal("first proof did not preserve exact admitted session")
	}
	var oldReleased, newAllocated int
	handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_clones WHERE job_id=? AND phase='released'", want.JobID).Scan(&oldReleased))
	handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_clones WHERE job_id=? AND phase='allocated'", want.JobID).Scan(&newAllocated))
	if oldReleased != 1 || newAllocated != 1 {
		t.Fatal("first proof reused preview or duplicated working clone", oldReleased, newAllocated)
	}
}

func TestIssue174FirstSessionProofMatrix(t *testing.T) {
	seed, launch := newIssue174FirstSessionProof(t)
	f, c := seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	c.record = true
	session, err := f.q.PlanLiquibaseSession(t.Context(), launch)
	handoffCheck(t, err)
	c.record = false
	assertIssue174FirstSessionProof(t, f, before, session)
	for index, read := range c.reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
				f, refused := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				refused.record, refused.failAt, refused.stream = true, index+1, stream
				got, err := f.q.PlanLiquibaseSession(t.Context(), launch)
				refused.record = false
				if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || !reflect.DeepEqual(got, queue.LiquibaseSessionRecord{}) {
					t.Fatal("unreadable first proof escaped as authority", err, refused.hits)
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
			got, err := f.q.PlanLiquibaseSession(t.Context(), launch)
			refused.record = false
			if err == nil || refused.hits != 1 || len(refused.writes) != index+1 || refused.writes[index].query != write.query || !reflect.DeepEqual(got, queue.LiquibaseSessionRecord{}) {
				t.Fatal("refused first proof wrote partial admission", err)
			}
			f.unchanged(t, before)
		})
	}
}
