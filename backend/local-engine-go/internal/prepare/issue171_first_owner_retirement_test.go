package prepare

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

type issue171FirstOwnerFailure struct {
	*queue.SQLiteStore
	planned bool
	intent  queue.FinalizationSnapshot
	hits    int
}

func (q *issue171FirstOwnerFailure) PlanLiquibaseSession(ctx context.Context, l queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	var s queue.LiquibaseSessionRecord
	var err error
	if q.planned {
		s, err = q.SQLiteStore.PlanLiquibaseSession(ctx, l)
		if err != nil {
			return s, err
		}
	}
	q.hits++
	q.intent, err = q.SelectLiquibaseJobFailure(ctx, l.Session.JobID, finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.StatusError, Problem: &finalizationcodec.PublicError{Code: "storage_unavailable", Message: "application storage failure"}}, l.Session.CreatedAt)
	if err != nil {
		return s, err
	}
	return s, errors.New("test: selected failure before physical first-session creation")
}

// B06 distinguishes no working session from a genuinely admitted first session
// with no physical resources. Both use a normal saved plan and released preview;
// neither may be recast as a closed never-started working attempt for #170.
// Requirements: issue171 delivery section 4B, B06/JF05 no-session/planned-runner-no-db.
func TestIssue171B06FirstOwnerRetirement(t *testing.T) {
	for _, variant := range []string{"no-session", "planned-runner-no-db"} {
		t.Run(variant, func(t *testing.T) {
			m, p, job, db, runtime := newIssue174FreshWorkflow(t)
			truth := m.queue.(*queue.SQLiteStore)
			cut := &issue171FirstOwnerFailure{SQLiteStore: truth, planned: variant == "planned-runner-no-db"}
			m.queue = cut
			if runIssue174Workflow(t, m, p, job) != preparecost.Failed || cut.hits != 1 {
				t.Fatal("normal first-owner selection cut missing", cut.hits)
			}
			owners, err := truth.LoadLiquibaseFailureOwners(t.Context(), cut.intent)
			if err != nil {
				t.Fatal(err)
			}
			wantSessions := 0
			if cut.planned {
				wantSessions = 1
			}
			if len(owners.Sessions) != wantSessions {
				t.Fatal("first-owner prerequisite has unexpected sessions", len(owners.Sessions))
			}
			if cut.planned {
				s := owners.Sessions[0]
				if s.RunnerID != "" || s.RunnerPhase != "planned" || s.RetiredAt != nil {
					t.Fatal("actual planned owner missing")
				}
			}
			for _, attempt := range owners.Attempts {
				if attempt.Record.TaskID != "plan" {
					t.Fatal("first-owner fixture manufactured a working attempt")
				}
			}
			m.queue = truth
			m.containerLiquibase.Sources = inputbundle.Store{}
			m.containerLiquibase.Images, m.containerLiquibase.Drivers = nil, nil
			if err := os.Remove(filepath.Join(p.request.WorkDir, "changelog.sql")); err != nil {
				t.Fatal(err)
			}
			var file string
			if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file); err != nil {
				t.Fatal(err)
			}
			starts, calls, passwords := runtime.starts, runtime.invocations, runtime.passwords
			fresh, _ := issue171ReopenPrepare(t, m, file)
			if err := fresh.Recover(t.Context()); err != nil {
				t.Fatal(err)
			}
			status, found := fresh.Get(job)
			if !found || status.Status != StatusFailed || status.Error == nil || status.Error.Code != "storage_unavailable" || status.Result != nil {
				t.Fatal("known first-owner failure did not finish", status.Status, status.Error)
			}
			intent, found, err := truth.LoadFinalization(t.Context(), job)
			if err != nil || !found || intent.Digest != cut.intent.Digest || intent.CanonicalJSON != cut.intent.CanonicalJSON || intent.CreatedAt != cut.intent.CreatedAt {
				t.Fatal("first-owner cleanup replaced selected outcome", err)
			}
			if runtime.starts != starts || runtime.invocations != calls || runtime.passwords != passwords || len(runtime.databases) != 0 || len(runtime.containers) != 0 {
				t.Fatal("known first-owner failure launched work or retained runtime")
			}
			after := issue174ManagerInventory(t, issue174ManagerPeer(t, db))
			for reopen := 0; reopen < 2; reopen++ {
				again, _ := issue171ReopenPrepare(t, fresh, file)
				if err := again.Recover(t.Context()); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(after, issue174ManagerInventory(t, issue174ManagerPeer(t, db))) {
					t.Fatal("completed first-owner history changed on reopen")
				}
			}
		})
	}
}
