package queue_test

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// Capture the actual shared reader's statement, not a separately copied query.
// Every row still comes from real SQLite; the recorder adds no ownership facts.
type issue171OwnerQueryRecorder struct {
	*sql.DB
	published string
}

func (r *issue171OwnerQueryRecorder) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if strings.HasPrefix(query, "SELECT j.prepare_kind,") {
		r.published = query
	}
	return r.DB.QueryContext(ctx, query, args...)
}

// A02 measures the real query plan with large unrelated terminal history.
// Terminal failed admissions have no SQL/result/owner and are created through
// the queue writer; the positive output comes from actual normal publications.
// Requirements: issue171 delivery plan section 4A, CC04 indexed active traversal.
func TestIssue171A02PublishedOutputOwnersIndexedHistory(t *testing.T) {
	f := newWorkingHandoffFixtureSteps(t, 3)
	output := strings.Repeat("5", 64)
	origin, found, err := f.q.GetJob(t.Context(), f.session.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("real owner job missing")
	}
	for i := 0; i < 1000; i++ {
		handoffCheck(t, f.q.CreateJob(t.Context(), queue.JobRecord{JobID: fmt.Sprintf("issue171-unrelated-terminal-%04d", i), Status: "failed", PrepareKind: "psql", ImageID: origin.ImageID, ResolvedImageID: origin.ResolvedImageID, LineageRef: origin.LineageRef, IdentityDigest: origin.IdentityDigest, CreatedAt: mainPathJournalUTC}))
	}
	before := mainPathJournalRows(t, f.db)
	recorder := &issue171OwnerQueryRecorder{DB: f.db}
	held, err := store.ReadPrepareStateProtection(t.Context(), recorder, output)
	if err != nil || !held || recorder.published == "" {
		t.Fatal("real active publication/query missing", held, err)
	}
	rows, err := f.db.QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+recorder.published, output)
	handoffCheck(t, err)
	var details []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		handoffCheck(t, rows.Scan(&id, &parent, &unused, &detail))
		details = append(details, detail)
	}
	handoffCheck(t, rows.Err())
	handoffCheck(t, rows.Close())
	plan := strings.Join(details, "\n")
	if !strings.Contains(plan, "SEARCH j USING INDEX idx_prepare_jobs_status") || !strings.Contains(plan, "SEARCH t USING INDEX idx_prepare_tasks_job") || strings.Contains(plan, "SCAN j") || strings.Contains(plan, "SCAN t") {
		t.Fatal("owner query traverses terminal history instead of indexed active jobs", plan)
	}
	var file string
	handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&file))
	for reopen := 0; reopen < 2; reopen++ {
		issue171ReadPublishedOwner(t, file, output, true)
	}
	if !reflect.DeepEqual(before, mainPathJournalRows(t, f.db)) {
		t.Fatal("indexed ownership lookup changed durable history")
	}
	if held, err := store.ReadPrepareStateProtection(t.Context(), recorder, strings.Repeat("f", 64)); err != nil || held {
		t.Fatal("unrelated terminal history fabricated an owner", held, err)
	}
}
