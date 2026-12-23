package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// After a genuine SQLite COMMIT loses its response, alter only the consumer's
// read response. The actual catalog/rows and transition guards remain intact.
type issue171SelectionReplyConnector struct {
	sqliteBoundaryConnector
	fields *issue174FieldsObservation
}

func (c issue171SelectionReplyConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.sqliteBoundaryConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue171SelectionReplyConn{sqliteBoundaryConn: raw.(*sqliteBoundaryConn), fields: c.fields}, nil
}

type issue171SelectionReplyConn struct {
	*sqliteBoundaryConn
	fields *issue174FieldsObservation
}

func (c *issue171SelectionReplyConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.sqliteBoundaryConn.QueryContext(ctx, query, args)
	c.fault.mu.Lock()
	committedReplyLost := c.fault.enabled && c.fault.fired
	c.fault.mu.Unlock()
	if err == nil && committedReplyLost && strings.HasPrefix(strings.TrimSpace(query), "SELECT selection.job_id") {
		return &issue174FieldsRows{Rows: rows, control: c.fields}, nil
	}
	return rows, err
}

// B02 requires the complete newly committed choice, including original time
// and disposition. Matching immutable IDs alone cannot settle a contradictory
// response. Refusal grants no physical cleanup; two clean opens recover truth.
// Requirements: issue171 delivery plan section 4B, CS07/CS08/CS10.
func TestIssue171B02SelectionSettlementConflictingReadback(t *testing.T) {
	for name, fields := range map[string]map[int]driver.Value{
		"selected-time":           {8: issue174Later},
		"transferred-disposition": {9: issue174Later},
		"released-disposition":    {11: issue174Later, 12: "sha256:" + strings.Repeat("e", 64)},
	} {
		t.Run(name, func(t *testing.T) {
			f := issue171NewSelectionFixture(t)
			_, err := f.q.CompleteLiquibaseSessionInvocation(t.Context(), f.session, f.invocation, queue.LiquibaseInvocationCompletion{ExitCode: 0, ManifestDigest: "sha256:" + strings.Repeat("e", 64), ManifestBytes: 500}, mainPathJournalUTC)
			handoffCheck(t, err)
			handoffCheck(t, f.q.RequestLiquibaseSessionRunnerStop(t.Context(), f.session))
			handoffCheck(t, f.q.AcknowledgeLiquibaseSessionRunnerStop(t.Context(), f.session))
			handoffCheck(t, f.q.MarkLiquibaseSessionRunnerStopped(t.Context(), f.session))
			f.session.RunnerPhase = "stopped"
			fault := &sqliteBoundaryFault{kind: "commit-after"}
			_, initial, path := copySQLiteFixtureWithFault(t, f.db, fault)
			handoffCheck(t, initial.Close())
			observer := &issue174FieldsObservation{fields: fields}
			db := sql.OpenDB(issue171SelectionReplyConnector{sqliteBoundaryConnector: sqliteBoundaryConnector{path: path, fault: fault}, fields: observer})
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { _ = db.Close() })
			q, err := queue.New(db)
			handoffCheck(t, err)
			before := mainPathJournalRows(t, db)
			fault.enabled = true
			_, err = q.SelectLiquibaseCacheTarget(t.Context(), f.session, f.invocation, f.target, f.dir, "copy", mainPathJournalUTC)
			fault.enabled = false
			if !errors.Is(err, queue.ErrLiquibaseCacheSelectionIndeterminate) || !fault.fired || observer.hits != 1 || observer.badShape {
				t.Fatal("contradictory readback granted selection authority", err, fault.fired, observer.hits)
			}
			handoffCheck(t, db.Close())
			var committed map[string]string
			for reopen := 0; reopen < 2; reopen++ {
				peer, err := sql.Open("sqlite", path)
				handoffCheck(t, err)
				t.Cleanup(func() { _ = peer.Close() })
				clean, err := queue.New(peer)
				handoffCheck(t, err)
				selection, err := clean.SelectLiquibaseCacheTarget(t.Context(), f.session, f.invocation, f.target, f.dir, "copy", issue174Later)
				handoffCheck(t, err)
				want := queue.LiquibaseCacheSelection{JobID: "main-path-job", TaskID: "execute", AttemptNo: 1, SessionID: "main-path-session", CloneID: "main-path-clone", WorkerGeneration: 1, ExecutionDigest: "sha256:" + strings.Repeat("9", 64), TargetStateID: strings.Repeat("2", 64), SelectedAt: mainPathJournalUTC}
				if !reflect.DeepEqual(selection, want) {
					t.Fatal("reconciliation changed original choice or time")
				}
				after := mainPathJournalRows(t, peer)
				for table, rows := range before {
					if table != "prepare_liquibase_cache_selections" && after[table] != rows {
						t.Fatal("selection settlement changed unrelated authority", table)
					}
				}
				if reopen != 0 && !reflect.DeepEqual(after, committed) {
					t.Fatal("reopen changed committed selection")
				}
				committed = after
				handoffCheck(t, peer.Close())
			}
		})
	}
}
