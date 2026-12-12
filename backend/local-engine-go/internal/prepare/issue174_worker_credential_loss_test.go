// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

type issue174BootstrapLossJournal struct {
	*queue.SQLiteStore
	transferred func()
	read        func(queue.LiquibaseSessionRecord)
}

func (q *issue174BootstrapLossJournal) TransferPlanningDBToFirstSession(ctx context.Context, l queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	got, err := q.SQLiteStore.TransferPlanningDBToFirstSession(ctx, l)
	if err == nil && q.transferred != nil {
		q.transferred()
	}
	return got, err
}
func (q *issue174BootstrapLossJournal) ReadLiquibaseSession(ctx context.Context, id string) (queue.LiquibaseSessionRecord, bool, error) {
	got, found, err := q.SQLiteStore.ReadLiquibaseSession(ctx, id)
	if err == nil && found && q.read != nil {
		q.read(got)
	}
	return got, found, err
}

// W02/O03: actual credential loss after a reached successful owned boundary
// must stop each subsequent consumer. Observers forward the genuine SQLite and
// ManagedAccess fixture operations; no native success/absence proof is claimed.
func TestIssue174WorkerCredentialLossBoundaries(t *testing.T) {
	for _, phase := range []string{"planning", "session", "cache-result", "working-result"} {
		for _, lost := range []bool{false, true} {
			name := "available"
			if lost {
				name = "lost"
			}
			t.Run(phase+"/"+name, func(t *testing.T) {
				scenario := "working"
				if phase == "cache-result" {
					scenario = "hit"
				}
				m, p, job, db, r := newIssue174PortScenario(t, scenario)
				initialStarts, initialSQL, initialPasswords := r.starts, r.invocations, r.passwords
				var initialInstances int
				if err := db.QueryRow("SELECT count(*) FROM instances").Scan(&initialInstances); err != nil {
					t.Fatal(err)
				}
				barriers := 0
				privatePath := ""
				observe := func() {
					if barriers != 0 {
						return
					}
					binding, _, err := m.access.Bootstrap(t.Context(), p.managed.IdentityBinding, false)
					if err != nil {
						t.Fatal("owned credential boundary prerequisite failed", err)
					}
					privatePath = filepath.Join(m.stateStoreRoot, "secrets", binding.Ref()+".json")
					if _, err := os.Stat(privatePath); err != nil {
						t.Fatal("real credential file was absent before reached barrier", err)
					}
					barriers++
					if lost {
						if err := os.Remove(privatePath); err != nil {
							t.Fatal(err)
						}
					}
				}
				q := &issue174BootstrapLossJournal{SQLiteStore: m.queue.(*queue.SQLiteStore)}
				if phase == "session" {
					q.transferred = observe
				}
				if phase == "working-result" {
					q.read = func(s queue.LiquibaseSessionRecord) {
						if s.JobID == job && s.RunnerPhase == "stopped" && s.DBPhase == "running" && s.CursorKind == "state" && r.invocations == initialSQL+3 {
							observe()
						}
					}
				}
				m.queue = q
				access := m.managedAccess
				m.managedAccess = &issue174AccessObserver{verify: func(ctx context.Context, c dbms.ManagedConnection) (dbms.ManagedAccessProof, error) {
					proof, err := access.Verify(ctx, c)
					if err == nil && (phase == "planning" && r.starts == initialStarts+1 || phase == "cache-result" && r.starts == initialStarts+2) {
						observe()
					}
					return proof, err
				}, ensure: access.EnsurePassword}
				outcome := runIssue174Workflow(t, m, p, job)
				status, found := m.Get(job)
				if barriers != 1 || !found || m.getRunner(job) != nil {
					t.Fatal("credential consumer missed its single reached barrier or worker completion", barriers)
				}
				if !lost {
					if outcome != preparecost.Succeeded || status.Status != StatusSucceeded || status.Result == nil {
						t.Fatal("credential boundary positive control failed", phase, outcome, status.Error)
					}
					return
				}
				if outcome != preparecost.Failed || status.Status != "recovery_required" || status.FinishedAt != nil || status.Result != nil || status.Error == nil || status.Error.Code != "recovery_required" || status.Error.Details != "" {
					t.Fatal("credential loss granted publication or leaked private cause", outcome, status.Error)
				}
				if _, err := os.Stat(privatePath); !os.IsNotExist(err) {
					t.Fatal("worker regenerated a missing private credential", err)
				}
				expectedSQL := initialSQL
				if phase == "working-result" {
					expectedSQL += 3
				}
				expectedStarts := initialStarts + 1
				if phase == "cache-result" {
					expectedStarts++
				}
				if r.invocations != expectedSQL || r.starts != expectedStarts || r.passwords != initialPasswords {
					t.Fatal("credential loss replayed SQL, replaced DB or activated credentials", r.invocations, r.starts, r.passwords)
				}
				var instances, finalizations int
				if err := db.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil {
					t.Fatal(err)
				}
				if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_job_finalizations WHERE job_id=?", job).Scan(&finalizations); err != nil {
					t.Fatal(err)
				}
				if instances != initialInstances || finalizations != 0 {
					t.Fatal("credential loss persisted new publication authority", instances, finalizations)
				}
			})
		}
	}
}
