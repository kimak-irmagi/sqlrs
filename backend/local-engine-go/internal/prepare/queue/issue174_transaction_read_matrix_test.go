// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// T02/J02 from issue174-coverage-program-2026-11-18.md: unreadable authority
// must refuse an atomic writer without partial changes or another destructive
// observation. Reuse a full successful history instead of hand-written rows.
// All streams forward real SQLite; the fault never fabricates a successful row.
var errIssue174MatrixRead = errors.New("private transaction authority read unavailable")

type issue174MatrixRead struct {
	query  string
	probes int
}
type issue174MatrixConnector struct {
	handoffReplyConnector
	record     bool
	failAt     int
	stream     bool
	hits       int
	reads      []issue174MatrixRead
	probes     func() int
	writes     []issue174MatrixWrite
	abortAt    int
	armOnWrite bool
}

type issue174MatrixWrite struct {
	query    string
	affected int64
}

var issue174MatrixDML = regexp.MustCompile(`(?is)^\s*(INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+([a-z_]+)`)

// Inject a genuine SQLite statement ABORT at a reached effectful statement.
// The temporary trigger belongs to this actual connection; it never disables
// schema guards, changes authority rows or invents an affected-row result.
func (c *issue174MatrixConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if !c.control.record {
		return c.handoffReplyConn.ExecContext(ctx, query, args)
	}
	match := issue174MatrixDML.FindStringSubmatch(query)
	if match == nil {
		return c.handoffReplyConn.ExecContext(ctx, query, args)
	}
	c.control.writes = append(c.control.writes, issue174MatrixWrite{query: query})
	index := len(c.control.writes) - 1
	if c.control.abortAt == index+1 {
		op := "UPDATE"
		if len(match[1]) >= 6 && match[1][:6] == "INSERT" {
			op = "INSERT"
		}
		if len(match[1]) >= 6 && match[1][:6] == "DELETE" {
			op = "DELETE"
		}
		ddl := fmt.Sprintf("CREATE TEMP TRIGGER issue174_matrix_abort BEFORE %s ON %s BEGIN SELECT RAISE(ABORT,'issue174 statement refusal'); END", op, match[2])
		if _, err := c.Conn.(driver.ExecerContext).ExecContext(ctx, ddl, nil); err != nil {
			return nil, err
		}
		defer c.Conn.(driver.ExecerContext).ExecContext(ctx, "DROP TRIGGER IF EXISTS temp.issue174_matrix_abort", nil)
		result, err := c.handoffReplyConn.ExecContext(ctx, query, args)
		if err != nil {
			c.control.hits++
		}
		return result, err
	}
	result, err := c.handoffReplyConn.ExecContext(ctx, query, args)
	if err == nil {
		c.control.writes[index].affected, err = result.RowsAffected()
		if c.control.armOnWrite {
			c.control.handoffReplyConnector.armed = true
		}
	}
	return result, err
}

func (c *issue174MatrixConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174MatrixConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174MatrixConn struct {
	*handoffReplyConn
	control *issue174MatrixConnector
}

func (c *issue174MatrixConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.handoffReplyConn.QueryContext(ctx, query, args)
	if err != nil || !c.control.record {
		return rows, err
	}
	probes := 0
	if c.control.probes != nil {
		probes = c.control.probes()
	}
	c.control.reads = append(c.control.reads, issue174MatrixRead{query: query, probes: probes})
	if len(c.control.reads) == c.control.failAt {
		if c.control.stream {
			return &issue174MatrixRows{Rows: rows, control: c.control}, nil
		}
		c.control.hits++
		_ = rows.Close()
		return nil, errIssue174MatrixRead
	}
	return rows, nil
}

type issue174MatrixRows struct {
	driver.Rows
	control *issue174MatrixConnector
	refused bool
}

func (r *issue174MatrixRows) Next(values []driver.Value) error {
	err := r.Rows.Next(values)
	if !r.refused {
		r.refused = true
		r.control.hits++
		return errIssue174MatrixRead
	}
	return err
}

// Snapshots originate exclusively in successful current normal-path writers.
// VACUUM INTO produces a complete consistent SQLite file, including all guards
// and foreign jobs. Copies qualify metadata transaction contracts, not native
// resources or historical release migration. Each case gets independent files.
type issue174MatrixSeed struct {
	f           *issue174FailureFixture
	snapshot    string
	kind, phase string
}

func newIssue174MatrixSeed(t *testing.T, kind, phase string) *issue174MatrixSeed {
	t.Helper()
	var f *issue174FailureFixture
	if kind == "plan" || kind == "explain" {
		f = newIssue174MatrixPlanning(t, kind)
		if phase != "begin" {
			var err error
			f.intent, err = f.q.BeginFinalization(t.Context(), f.intent.JobID, f.intent.Outcome, mainPathJournalUTC)
			handoffCheck(t, err)
		}
	} else if kind == "published-failure" {
		f = newIssue174PublishedFailure(t)
	} else {
		f = newIssue174Failure(t, "stopped")
	}
	if kind != "plan" && kind != "explain" && phase != "save" {
		f.save(t)
		f.retireOperation(t)
	}
	v := &issue174Absence{f: f.issue174DisposalFixture}
	if (kind == "failure" || kind == "published-failure") && (phase == "capture" || phase == "logical" || phase == "confirm" || phase == "commit") {
		handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, v, mainPathJournalUTC))
	}
	if (kind == "failure" || kind == "published-failure") && (phase == "logical" || phase == "confirm" || phase == "commit") {
		handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, v, mainPathJournalUTC))
	}
	if (kind == "failure" || kind == "published-failure") && (phase == "confirm" || phase == "commit") {
		handoffCheck(t, f.q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, v, mainPathJournalUTC))
	}
	if phase == "commit" {
		var err error
		f.intent, err = f.q.ConfirmProjectionsRemoved(t.Context(), f.intent, &issue174MatrixProjections{f: f}, mainPathJournalUTC)
		handoffCheck(t, err)
	}
	file := filepath.Join(t.TempDir(), "actual-history.db")
	_, err := f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: f, snapshot: file, kind: kind, phase: phase}
}

type issue174MatrixProjections struct {
	f     *issue174FailureFixture
	calls int
}

func (v *issue174MatrixProjections) VerifyLiquibaseProjectionsAbsent(ctx context.Context, i queue.FinalizationSnapshot) error {
	v.calls++
	if i.JobID != v.f.intent.JobID || i.Digest != v.f.intent.Digest || i.CanonicalJSON != v.f.intent.CanonicalJSON {
		return queue.ErrLiquibaseFinalization
	}
	var live int
	if err := v.f.peer.QueryRowContext(ctx, `SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=? AND retired_at IS NULL`, i.JobID).Scan(&live); err != nil {
		return err
	}
	if live != 0 {
		return queue.ErrLiquibaseFinalization
	}
	return nil
}

func (s *issue174MatrixSeed) copy(t *testing.T) (*issue174FailureFixture, *issue174MatrixConnector) {
	t.Helper()
	data, err := os.ReadFile(s.snapshot)
	handoffCheck(t, err)
	file := filepath.Join(t.TempDir(), "case.db")
	handoffCheck(t, os.WriteFile(file, data, 0600))
	control := &issue174MatrixConnector{handoffReplyConnector: handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}}
	db := sql.OpenDB(control)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	f := *s.f
	d := *s.f.issue174DisposalFixture
	d.db, d.peer, d.q = db, peer, q
	f.issue174DisposalFixture = &d
	return &f, control
}

func (s *issue174MatrixSeed) call(t *testing.T, f *issue174FailureFixture, c *issue174MatrixConnector) error {
	t.Helper()
	v := &issue174Absence{f: f.issue174DisposalFixture}
	projections := &issue174MatrixProjections{f: f}
	c.probes = func() int { return v.calls + projections.calls }
	switch s.phase {
	case "begin":
		i, err := f.q.BeginFinalization(t.Context(), f.intent.JobID, f.intent.Outcome, mainPathJournalUTC)
		if err != nil && !reflect.DeepEqual(i, queue.FinalizationSnapshot{}) {
			t.Fatal("failed selection returned partial authority")
		}
		return err
	case "save":
		return f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, mainPathJournalUTC)
	case "database":
		return f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, v, issue174Later)
	case "capture":
		return f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, v, issue174Later)
	case "logical":
		return f.q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, v, issue174Later)
	case "confirm":
		i, err := f.q.ConfirmProjectionsRemoved(t.Context(), f.intent, projections, issue174Later)
		if err != nil && !reflect.DeepEqual(i, queue.FinalizationSnapshot{}) {
			t.Fatal("partial finalization authority escaped a failed writer")
		}
		return err
	case "commit":
		return f.q.CommitFinalization(t.Context(), f.intent, issue174Later, "2026-11-08T12:00:01Z")
	}
	t.Fatal("unknown transaction matrix phase")
	return nil
}

func (s *issue174MatrixSeed) assertControl(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	switch s.phase {
	case "begin":
		after := mainPathJournalRows(t, f.peer)
		for table, raw := range before {
			if table != "prepare_liquibase_job_finalizations" && after[table] != raw {
				t.Fatal("selection changed unrelated history", table)
			}
		}
		i, found, err := f.q.LoadFinalization(t.Context(), f.intent.JobID)
		handoffCheck(t, err)
		if !found || i.CanonicalJSON != f.intent.CanonicalJSON || i.Digest != f.intent.Digest {
			t.Fatal("selection lost exact proposed outcome")
		}
	case "save":
		if s.kind == "published-failure" {
			f.unchanged(t, before)
		} else {
			f.assertSaved(t, before)
		}
	case "database", "capture":
		f.unchanged(t, f.expectedPhase(t, before, s.phase == "capture", issue174Later))
	case "logical":
		if s.kind == "published-failure" {
			assertIssue174PublishedFailureRetired(t, f, before)
		} else {
			f.assertRetired(t, before, issue174Later)
		}
	case "confirm", "commit":
		after := mainPathJournalRows(t, f.peer)
		allowed := map[string]bool{"prepare_liquibase_job_finalizations": true}
		if s.phase == "commit" {
			for _, table := range []string{"prepare_jobs", "prepare_tasks", "prepare_events", "prepare_artifact_leases"} {
				allowed[table] = true
			}
		}
		for table, raw := range before {
			if !allowed[table] && after[table] != raw {
				t.Fatal("terminal writer changed unrelated immutable history", table)
			}
		}
		var canonical, digest, removed string
		handoffCheck(t, f.peer.QueryRow(`SELECT outcome_json,outcome_digest,projections_removed_at FROM prepare_liquibase_job_finalizations WHERE job_id=?`, f.intent.JobID).Scan(&canonical, &digest, &removed))
		if canonical != f.intent.CanonicalJSON || digest != f.intent.Digest || removed == "" {
			t.Fatal("terminal writer lost exact outcome or projection proof")
		}
		if s.phase == "commit" {
			j, found, err := f.q.GetJob(t.Context(), f.intent.JobID)
			handoffCheck(t, err)
			if !found || j.FinishedAt == nil {
				t.Fatal("terminal job missing")
			}
			if s.kind == "plan" || s.kind == "explain" {
				// GetJob intentionally does not hydrate explanation. Read its
				// durable column independently and compare the exact saved decision.
				var explanation sql.NullString
				handoffCheck(t, f.peer.QueryRow("SELECT cache_explain_result_json FROM prepare_jobs WHERE job_id=?", f.intent.JobID).Scan(&explanation))
				if j.Status != "succeeded" || j.ErrorJSON != nil || j.ResultJSON != nil || explanation.Valid != (s.kind == "explain") {
					t.Fatal("planning outcome committed wrong public shape")
				}
				if s.kind == "explain" {
					var saved string
					handoffCheck(t, f.peer.QueryRow("SELECT cache_decision_json FROM prepare_planning_intents WHERE job_id=?", f.intent.JobID).Scan(&saved))
					if explanation.String != saved {
						t.Fatal("explanation lost exact saved decision")
					}
				}
			} else if j.Status != "failed" || j.ResultJSON != nil || j.ErrorJSON == nil {
				t.Fatal("selected failure did not commit exact public failure")
			}
		}
	}
}

func TestIssue174TransactionAuthorityReadMatrix(t *testing.T) {
	for _, kind := range []string{"failure", "published-failure", "plan", "explain"} {
		phases := []string{"save", "database", "capture", "logical", "confirm", "commit"}
		if kind == "plan" || kind == "explain" {
			phases = []string{"begin", "confirm", "commit"}
		}
		for _, phase := range phases {
			t.Run(kind+"/"+phase, func(t *testing.T) {
				seed := newIssue174MatrixSeed(t, kind, phase)
				f, control := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				control.record = true
				handoffCheck(t, seed.call(t, f, control))
				control.record = false
				seed.assertControl(t, f, before)
				reads := append([]issue174MatrixRead(nil), control.reads...)
				if len(reads) < 4 {
					t.Fatal("positive writer did not reach its authority reads")
				}
				for index, read := range reads {
					for _, mode := range []string{"query", "stream"} {
						t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
							f, c := seed.copy(t)
							before := mainPathJournalRows(t, f.peer)
							c.record, c.failAt, c.stream = true, index+1, mode == "stream"
							err := seed.call(t, f, c)
							c.record = false
							if err == nil || c.hits != 1 || len(c.reads) < index+1 || c.reads[index] != read {
								t.Fatal("read refusal missed the positive boundary or granted authority", err, c.hits, len(c.reads))
							}
							if c.probes() != read.probes {
								t.Fatal("unreadable authority advanced or repeated the metadata verifier", c.probes(), read.probes)
							}
							// Private SQL/driver errors may be retained internally;
							// public redaction is independently checked by W02.
							f.unchanged(t, before)
						})
					}
				}
			})
		}
	}
}
