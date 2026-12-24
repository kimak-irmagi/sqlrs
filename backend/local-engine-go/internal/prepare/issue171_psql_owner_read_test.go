package prepare

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

// SA02 in issue171-a-coverage-2026-12-22.md. Project only the selected
// fields of an actual unfinished owner's row. Leave the catalog unchanged.
type issue171OwnerProjection struct {
	*sql.DB
	unreadable           bool
	jobImage, stateImage string
}

func (r issue171OwnerProjection) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	// Give the original result a column list so duplicate SQL column names
	// cannot cause a different field to be substituted.
	projected := `WITH owner(kind,step,published,stateKind,executionKind,jobLineage,stateLineage,jobIdentity,stateIdentity,jobImage,stateImage) AS (` + q + `)
 SELECT CASE WHEN ? THEN NULL ELSE kind END, step,published,stateKind,executionKind,
 jobLineage,stateLineage,jobIdentity,stateIdentity,?,? FROM owner`
	return r.DB.QueryContext(ctx, projected, append(args, r.unreadable, r.jobImage, r.stateImage)...)
}

func TestIssue171SA02PsqlOwnerRead(t *testing.T) {
	m, p, _, db, runtime := newIssue174Workflow(t)
	m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: runtime, stopped: map[string]bool{}}
	m.async = false
	m.psql = &fakePsqlRunner{output: "SELECT 1\n"}
	original := m.queue.(*queue.SQLiteStore)
	observed := 0
	m.queue = &issue171PsqlOwnerJournal{SQLiteStore: original, after: func(ctx context.Context, job, task string) {
		tasks, err := original.ListTasks(ctx, job)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range tasks {
			if entry.TaskID != task || entry.OutputStateID == nil {
				continue
			}
			id := *entry.OutputStateID
			observed++
			if held, err := store.ReadPrepareStateProtection(ctx, db, id); !held || err != nil {
				t.Fatal("actual psql owner missing", held, err)
			}
			digest := "sha256:" + strings.Repeat("a", 64)
			for _, tc := range []struct {
				name, jobImage, stateImage string
				invalid                    bool
			}{
				{"unreadable", digest, digest, true},
				{"plain", digest, digest, false},
				{"alias", "mirror@" + digest, "postgres@" + digest, false},
				{"different", "mirror@" + digest, "postgres@sha256:" + strings.Repeat("b", 64), true},
			} {
				reader := issue171OwnerProjection{DB: db, unreadable: tc.name == "unreadable", jobImage: tc.jobImage, stateImage: tc.stateImage}
				held, err := store.ReadPrepareStateProtection(ctx, reader, id)
				if tc.invalid {
					if held || err == nil {
						t.Fatal(tc.name, "invalid ownership accepted", held, err)
					}
					if tc.name == "different" && !strings.Contains(err.Error(), "inconsistent managed identity") {
						t.Fatal(tc.name, err)
					}
					if tc.name == "unreadable" && !strings.Contains(err.Error(), "Scan error") {
						t.Fatal(tc.name, err)
					}
				} else if !held || err != nil {
					t.Fatal(tc.name, "image equivalence lost", held, err)
				}
			}
		}
	}}
	a, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
	if err != nil {
		t.Fatal(err)
	}
	status, ok := m.Get(a.JobID)
	if observed != 1 || !ok || status.Status != StatusSucceeded || status.Result == nil {
		t.Fatal("publication failed", observed, status.Error)
	}
	if held, err := store.ReadPrepareStateProtection(t.Context(), db, status.Result.StateID); held || err != nil {
		t.Fatal("completed output remained pinned", held, err)
	}
}
