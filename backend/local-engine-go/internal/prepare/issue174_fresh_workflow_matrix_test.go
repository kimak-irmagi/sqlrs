// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
)

// W01/W02 and pending NW05/NW06 consumer observations. Actual successful cold
// publication followed by public deletion leaves two real retained prefixes.
// The second admitted job disposes its source-mismatched preview and starts a
// fresh database for the remaining suffix. ManagedAccess remains an explicit
// observer; these cases do not replace the separate native Docker controls.
func newIssue174FreshWorkflow(t *testing.T) (*PrepareService, preparedRequest, string, *sql.DB, *issue174WorkflowRuntime) {
	t.Helper()
	m, p, job, db, r := newIssue174Workflow(t)
	if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
		t.Fatal("normal cold prefix prerequisite failed")
	}
	status, found := m.Get(job)
	if !found || status.Result == nil {
		t.Fatal("cold prefix prerequisite has no result")
	}
	d, err := deletion.NewManager(deletion.Options{StateDeletionFence: m.GuardStateDeletion, Store: m.store, Runtime: m.runtime, StateFS: m.statefs, Access: m.access, StateStoreRoot: m.stateStoreRoot})
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"instance", "state"} {
		var result deletion.DeleteResult
		var found bool
		if kind == "instance" {
			result, found, err = d.DeleteInstance(t.Context(), status.Result.InstanceID, deletion.DeleteOptions{})
		} else {
			result, found, err = d.DeleteState(t.Context(), status.Result.StateID, deletion.DeleteOptions{})
		}
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("public deletion did not retain a usable real prefix", kind, err)
		}
	}
	next := job + "-fresh-refusal"
	p = admitIssue174WorkflowAgain(t, m, p, next, "prepare")
	return m, p, next, db, r
}

type issue174FreshWorkflowJournal struct{ *issue174WorkflowJournal }

func (q *issue174FreshWorkflowJournal) NextCloneGeneration(ctx context.Context, job string) (int, error) {
	if err := q.trace.hit("fresh-generation"); err != nil {
		return 0, err
	}
	return q.SQLiteStore.NextCloneGeneration(ctx, job)
}
func (q *issue174FreshWorkflowJournal) PlanLiquibaseSession(ctx context.Context, launch queue.LiquibaseSessionLaunch) (queue.LiquibaseSessionRecord, error) {
	if err := q.trace.hit("fresh-session-plan"); err != nil {
		return queue.LiquibaseSessionRecord{}, err
	}
	return q.SQLiteStore.PlanLiquibaseSession(ctx, launch)
}
func (q *issue174FreshWorkflowJournal) ActivateLiquibaseSessionClone(ctx context.Context, s queue.LiquibaseSessionRecord, name, id string) error {
	if err := q.trace.hit("fresh-activate"); err != nil {
		return err
	}
	return q.SQLiteStore.ActivateLiquibaseSessionClone(ctx, s, name, id)
}
func (q *issue174FreshWorkflowJournal) RequestLiquibaseSessionRunnerCreate(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("fresh-runner-create"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestLiquibaseSessionRunnerCreate(ctx, s)
}
func (q *issue174FreshWorkflowJournal) AttachLiquibaseSessionRunner(ctx context.Context, s queue.LiquibaseSessionRecord, id string) error {
	if err := q.trace.hit("fresh-runner-attach"); err != nil {
		return err
	}
	return q.SQLiteStore.AttachLiquibaseSessionRunner(ctx, s, id)
}
func (q *issue174FreshWorkflowJournal) RequestLiquibaseSessionRunnerStart(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("fresh-runner-start"); err != nil {
		return err
	}
	return q.SQLiteStore.RequestLiquibaseSessionRunnerStart(ctx, s)
}
func (q *issue174FreshWorkflowJournal) MarkLiquibaseSessionRunnerRunning(ctx context.Context, s queue.LiquibaseSessionRecord) error {
	if err := q.trace.hit("fresh-runner-running"); err != nil {
		return err
	}
	return q.SQLiteStore.MarkLiquibaseSessionRunnerRunning(ctx, s)
}
func observeIssue174FreshWorkflow(m *PrepareService, r *issue174WorkflowRuntime, trace *issue174WorkflowTrace) {
	observeIssue174Workflow(m, r, trace)
	m.queue = &issue174FreshWorkflowJournal{m.queue.(*issue174WorkflowJournal)}
}

func TestIssue174FreshWorkflowReachedRefusals(t *testing.T) {
	m, p, job, db, r := newIssue174FreshWorkflow(t)
	trace := &issue174WorkflowTrace{}
	observeIssue174FreshWorkflow(m, r, trace)
	if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
		status, _ := m.Get(job)
		t.Fatal("fresh suffix control failed", status.Error)
	}
	status, found := m.Get(job)
	var children, disposed int
	if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_invocations WHERE job_id=?", job).Scan(&children); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_planning_db_ownership WHERE job_id=? AND disposal_evidence_id IS NOT NULL AND disposed_at IS NOT NULL", job).Scan(&disposed); err != nil {
		t.Fatal(err)
	}
	if !found || status.Result == nil || status.Status != StatusSucceeded || r.invocations != 4 || r.starts != 3 || children != 1 || disposed != 1 || len(r.databases) != 1 || len(r.containers) != 0 {
		t.Fatal("fresh suffix replaced its database, replayed prefix, or lost ownership", r.invocations, r.starts, children, disposed)
	}
	begin := -1
	for i, boundary := range trace.calls {
		if strings.HasPrefix(boundary, "fresh-generation:") {
			begin = i
			break
		}
	}
	if begin < 0 || trace.counts["fresh-session-plan"] != 1 || trace.counts["fresh-activate"] != 1 || trace.counts["fresh-runner-running"] != 1 {
		t.Fatal("fresh control did not reach complete admission/readiness")
	}
	for index, boundary := range trace.calls {
		if index < begin {
			continue
		} // Earlier preview/retention boundaries have W02 controls.
		t.Run(boundary, func(t *testing.T) {
			m, p, job, db, r := newIssue174FreshWorkflow(t)
			traceFault := &issue174WorkflowTrace{fail: boundary}
			observeIssue174FreshWorkflow(m, r, traceFault)
			outcome := runIssue174Workflow(t, m, p, job)
			calls := append([]string(nil), traceFault.calls...)
			traceFault.fail = ""
			status, found := m.Get(job)
			if outcome != preparecost.Failed || !found || status.Status != "recovery_required" || status.Result != nil || status.Error == nil || status.Error.Details != "" || strings.Contains(status.Error.Message, errIssue174WorkflowRefused.Error()) {
				t.Fatal("fresh refusal reported success or leaked private cause", outcome, status.Error)
			}
			if len(calls) < index+1 || !reflect.DeepEqual(calls[:index+1], trace.calls[:index+1]) {
				t.Fatal("fresh refusal missed its actual successful prefix", calls, trace.calls[:index+1])
			}
			extra := calls[index+1:]
			if len(extra) > 0 && !(strings.HasPrefix(boundary, "access-verify:") && len(extra) == 1 && strings.HasPrefix(extra[0], "database-stop:")) {
				t.Fatal("fresh refusal advanced another business phase", boundary, extra)
			}
			if r.invocations < 3 || r.invocations > 4 || r.starts > 3 {
				t.Fatal("fresh refusal repeated prefix or allocated another database")
			}
			var terminal int
			if err := db.QueryRow("SELECT count(*) FROM prepare_jobs WHERE job_id=? AND (finished_at IS NOT NULL OR result_json IS NOT NULL)", job).Scan(&terminal); err != nil || terminal != 0 {
				t.Fatal("fresh refusal persisted terminal success", err)
			}
			var prefixes int
			if err := db.QueryRow("SELECT count(*) FROM states WHERE prepare_kind='lb'").Scan(&prefixes); err != nil || prefixes < 2 {
				t.Fatal("fresh refusal lost retained cache provenance", prefixes, err)
			}
		})
	}
}
