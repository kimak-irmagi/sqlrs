// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T02/J02: malformed observations of current, normally produced histories
// cannot become cleanup authority. This observer changes one returned row;
// it neither changes persisted data nor supplies a native absence proof.
// Requirements: issue174-coverage-program-2026-11-18.md, T02/J02/P02.
type issue174ContinuationObservation struct {
	handoffReplyConnector
	prefix                               string
	fields                               map[int]driver.Value
	skipRows, skipQueries, matched, hits int
	badShape                             bool
}

// T01/T02: successful publication must retain exact access/operation, pin,
// instance metadata and use accounting across both repeat and lost reply.
// All native SQLite effects are independently compared with the real control.
func TestIssue174WorkingPublicationObservationBoundaries(t *testing.T) {
	seed := newIssue174SuccessFinalizationSeed(t, "publish")
	publish := func(q *queue.SQLiteStore) (queue.FinalizationSnapshot, error) {
		return q.PublishWorkingInstanceAndBeginFinalization(t.Context(), seed.working.session, seed.working.entry, seed.working.binding, seed.working.op)
	}
	positive, _ := seed.copy(t)
	first, err := publish(positive.q)
	handoffCheck(t, err)
	want := issue174ConsumerInventory(t, positive.peer)
	repeated, err := publish(positive.q)
	handoffCheck(t, err)
	if !reflect.DeepEqual(first, repeated) {
		t.Fatal("publication repeat lost original authority")
	}
	issue174ConsumerUnchanged(t, positive.peer, want)
	otherTime := issue174Later
	if first.CreatedAt == otherTime {
		otherTime = mainPathJournalUTC
	}
	const intent = "SELECT f.job_id,f.format_revision,f.outcome_kind,f.event_profile,"
	const use = "SELECT i.image_id,i.created_at,i.expires_at,coalesce(s.use_count,0),s.last_used_at"
	for _, item := range []struct {
		name, prefix string
		fields       map[int]driver.Value
	}{
		{"lost-intent-time", intent, map[int]driver.Value{9: otherTime}},
		{"lost-premature-projection", intent, map[int]driver.Value{10: issue174Later}},
		{"lost-instance-image", use, map[int]driver.Value{0: "foreign"}},
		{"lost-instance-created", use, map[int]driver.Value{1: otherTime}},
		{"lost-instance-expiration", use, map[int]driver.Value{2: "2031-01-01T00:00:00Z"}},
		{"lost-state-use-count", use, map[int]driver.Value{3: int64(-1)}},
		{"lost-state-use-time", use, map[int]driver.Value{4: otherTime}},
	} {
		t.Run(item.name, func(t *testing.T) {
			f, native := seed.copy(t)
			q, c := issue174ObserveSettlement(t, f, native.native)
			c.prefix, c.fields, c.armed = item.prefix, item.fields, true
			got, err := publish(q)
			if !errors.Is(err, errHandoffLostReply) || !errors.Is(err, queue.ErrFinalizationIndeterminate) || !reflect.ValueOf(got).IsZero() || c.commits != 1 || !c.lost || c.hits != 1 || c.badShape || c.db.Stats().InUse != 0 {
				t.Fatal("partial publication evidence certified a lost COMMIT", err, c.hits)
			}
			if !reflect.DeepEqual(want, issue174ConsumerInventory(t, f.peer)) {
				t.Fatal("uncertain publication damaged real committed data or access")
			}
			c.prefix = ""
			got, err = publish(q)
			handoffCheck(t, err)
			if !reflect.DeepEqual(first, got) {
				t.Fatal("publication retry did not recover exact original intent")
			}
			issue174ConsumerUnchanged(t, f.peer, want)
		})
	}
	const access = "SELECT i.runtime_id,i.runtime_dir,a.binding_json,a.secret_ref,a.stage,f.domain_ref,"
	foreignTarget := filepath.Join(filepath.Dir(filepath.Dir(seed.working.op.Target)), "foreign-job", seed.working.op.Ref)
	for _, item := range []struct {
		name, prefix string
		skip         int
		fields       map[int]driver.Value
	}{
		{"repeat-purpose", "SELECT j.prepare_kind,j.purpose,j.status,j.plan_only", 0, map[int]driver.Value{1: "cache_explain"}},
		{"repeat-image", "SELECT image_id,expires_at FROM instances WHERE instance_id=?", 0, map[int]driver.Value{0: "foreign"}},
		{"repeat-operation-source", access, 1, map[int]driver.Value{8: "foreign-source"}},
		{"repeat-operation-path", access, 0, map[int]driver.Value{1: foreignTarget, 7: foreignTarget}},
		{"repeat-secret-reference", access, 0, map[int]driver.Value{3: "foreign-secret"}},
	} {
		t.Run(item.name, func(t *testing.T) {
			f, native := seed.copy(t)
			got, err := publish(f.q)
			handoffCheck(t, err)
			if !reflect.DeepEqual(first, got) {
				t.Fatal("repeat control lost first intent")
			}
			before := issue174ConsumerInventory(t, f.peer)
			q, c := issue174ContinueObserve(t, f, native.native)
			c.prefix, c.fields, c.skipQueries = item.prefix, item.fields, item.skip
			got, err = publish(q)
			if err == nil || !reflect.ValueOf(got).IsZero() || c.hits != 1 || c.badShape {
				t.Fatal("changed existing publication returned authority", err, c.hits)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			c.prefix = ""
			got, err = publish(q)
			handoffCheck(t, err)
			if !reflect.DeepEqual(first, got) {
				t.Fatal("same-pool repeat changed first publication")
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}

// T01/T02: a nonterminal job cannot already hold partial terminal fields.
// Refuse before projection updates, then complete the actual unchanged job.
func TestIssue174TerminalProjectionAgreement(t *testing.T) {
	seed := newIssue174MatrixSeed(t, "failure", "commit")
	positive, _ := seed.copy(t)
	handoffCheck(t, positive.q.CommitFinalization(t.Context(), positive.intent, issue174Later, "2026-11-08T12:00:01Z"))
	want := issue174ConsumerInventory(t, positive.peer)
	for _, item := range []struct {
		name   string
		column int
		value  driver.Value
	}{
		{"finished", 1, mainPathJournalUTC},
		{"result", 2, `{"instance_id":"foreign"}`},
		{"explanation", 3, `{"decision":"miss"}`},
	} {
		t.Run(item.name, func(t *testing.T) {
			f, native := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			q, c := issue174ContinueObserve(t, f, native.native)
			c.prefix = "SELECT status,finished_at,result_json,cache_explain_result_json FROM prepare_jobs WHERE job_id=?"
			c.fields = map[int]driver.Value{item.column: item.value}
			if err := q.CommitFinalization(t.Context(), f.intent, issue174Later, "2026-11-08T12:00:01Z"); !errors.Is(err, queue.ErrLiquibaseFinalization) || c.hits != 1 || c.badShape {
				t.Fatal("partial terminal state was overwritten", err, c.hits)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			c.prefix = ""
			handoffCheck(t, q.CommitFinalization(t.Context(), f.intent, issue174Later, "2026-11-08T12:00:01Z"))
			if !reflect.DeepEqual(want, issue174ConsumerInventory(t, f.peer)) {
				t.Fatal("terminal retry changed exact expected data/events")
			}
		})
	}
}

// T02: arm a real native COMMIT and mutate only the subsequent readback.
// Neither an uncommitted read nor a second connection certifies its effects.
type issue174SettledObservation struct {
	*issue174ContinuationObservation
	db *sql.DB
}

func (c *issue174SettledObservation) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174SettledConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174SettledConn struct {
	*handoffReplyConn
	control *issue174SettledObservation
}

func (c *issue174SettledConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if !c.control.lost {
		return c.handoffReplyConn.QueryContext(ctx, query, args)
	}
	observer := issue174ContinuationConn{handoffReplyConn: c.handoffReplyConn, control: c.control.issue174ContinuationObservation}
	return observer.QueryContext(ctx, query, args)
}

func issue174ObserveSettlement(t *testing.T, f *issue174FailureFixture, native driver.Driver) (*queue.SQLiteStore, *issue174SettledObservation) {
	t.Helper()
	var path string
	handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
	c := &issue174SettledObservation{issue174ContinuationObservation: &issue174ContinuationObservation{handoffReplyConnector: handoffReplyConnector{path: path, native: native}}}
	c.db = sql.OpenDB(c)
	c.db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = c.db.Close() })
	q, err := queue.New(c.db)
	handoffCheck(t, err)
	return q, c
}

func TestIssue174ContradictoryFinalizationSettlement(t *testing.T) {
	const intent = "SELECT f.job_id,f.format_revision,f.outcome_kind,f.event_profile,"
	const disposal = "SELECT d.reason,d.authority_ref,d.requested_at,d.runner_id"
	for _, history := range []string{"plan-begin", "failure-begin", "plan-confirm", "plan-commit", "published-save", "database-absence"} {
		var seed *issue174MatrixSeed
		switch history {
		case "plan-begin":
			seed = newIssue174MatrixSeed(t, "plan", "begin")
		case "failure-begin":
			seed = issue174LateFinalizationSeed(t, "failure")
		case "plan-confirm":
			seed = newIssue174MatrixSeed(t, "plan", "confirm")
		case "plan-commit":
			seed = newIssue174MatrixSeed(t, "plan", "commit")
		case "published-save":
			seed = issue174PublishedDisposalSeed(t)
		case "database-absence":
			seed = newIssue174MatrixSeed(t, "failure", "database")
		}
		call := func(q *queue.SQLiteStore, f *issue174FailureFixture) (error, int) {
			switch history {
			case "plan-begin", "failure-begin":
				got, err := q.BeginFinalization(t.Context(), f.intent.JobID, f.intent.Outcome, mainPathJournalUTC)
				if err != nil && !reflect.ValueOf(got).IsZero() {
					t.Fatal("uncertain selection returned partial authority")
				}
				return err, 0
			case "plan-confirm":
				v := &issue174MatrixProjections{f: f}
				got, err := q.ConfirmProjectionsRemoved(t.Context(), f.intent, v, issue174Later)
				if err != nil && !reflect.ValueOf(got).IsZero() {
					t.Fatal("uncertain absence returned partial authority")
				}
				return err, v.calls
			case "plan-commit":
				return q.CommitFinalization(t.Context(), f.intent, issue174Later, "2026-11-08T12:00:01Z"), 0
			case "published-save":
				return q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC), 0
			default:
				v := &issue174Absence{f: f.issue174DisposalFixture}
				err := q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, v, issue174Later)
				return err, v.calls
			}
		}
		control, _ := seed.copy(t)
		before := issue174ConsumerInventory(t, control.peer)
		err, probes := call(control.q, control)
		handoffCheck(t, err)
		committed := issue174ConsumerInventory(t, control.peer)
		if reflect.DeepEqual(before, committed) {
			t.Fatal("settlement control did not commit an effect")
		}
		type change struct {
			name, prefix string
			fields       map[int]driver.Value
		}
		changes := []change{}
		switch history {
		case "plan-begin":
			changes = []change{{"different-intent-time", intent, map[int]driver.Value{9: issue174Later}}, {"premature-projection-time", intent, map[int]driver.Value{10: issue174Later}}}
		case "failure-begin":
			changes = []change{{"active-task-after-selection", "SELECT count(*) FROM prepare_tasks WHERE job_id=? AND status IN ('running','recovery_required')", map[int]driver.Value{0: int64(1)}}}
		case "plan-confirm":
			changes = []change{{"different-intent-time", intent, map[int]driver.Value{9: issue174Later}}, {"different-first-absence-time", intent, map[int]driver.Value{10: mainPathJournalUTC}}}
		case "plan-commit":
			changes = []change{{"terminal-event-tuple", "SELECT type,ts,status,result_json,error_json FROM prepare_events", map[int]driver.Value{0: "foreign"}}}
		default:
			changes = []change{{"different-original-disposal-time", disposal, map[int]driver.Value{2: issue174Later}}}
		}
		for _, item := range changes {
			t.Run(history+"/"+item.name, func(t *testing.T) {
				f, native := seed.copy(t)
				q, c := issue174ObserveSettlement(t, f, native.native)
				c.prefix, c.fields, c.armed = item.prefix, item.fields, true
				err, gotProbes := call(q, f)
				if !errors.Is(err, errHandoffLostReply) || !errors.Is(err, queue.ErrFinalizationIndeterminate) || c.commits != 1 || !c.lost || c.hits != 1 || c.badShape || gotProbes != probes || c.db.Stats().InUse != 0 {
					t.Fatal("contradictory settlement certified a commit or lost cause/ownership", err, c.hits, gotProbes, probes)
				}
				if !reflect.DeepEqual(committed, issue174ConsumerInventory(t, f.peer)) {
					t.Fatal("indeterminate reply changed actual committed rows")
				}
				c.prefix = ""
				err, _ = call(q, f)
				handoffCheck(t, err)
				if !reflect.DeepEqual(committed, issue174ConsumerInventory(t, f.peer)) {
					t.Fatal("same-pool repeat rewrote committed history")
				}
			})
		}
	}
}

// T02/J02: all three observation boundaries matter: before the native probe,
// before the write, and the complete wanted snapshot after its write. Refusing
// a changed inventory cannot leave the tentative absence timestamp committed.
func TestIssue174PrivateCleanupObservationBoundaries(t *testing.T) {
	seed := newIssue174MatrixSeed(t, "failure", "database")
	control, _ := seed.copy(t)
	v := &issue174Absence{f: control.issue174DisposalFixture}
	handoffCheck(t, control.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), control.session, v, issue174Later))
	want := issue174ConsumerInventory(t, control.peer)
	for _, item := range []struct {
		name, prefix string
		skip, probes int
		fields       map[int]driver.Value
	}{
		{"before-native", "SELECT d.reason,d.authority_ref,d.requested_at,d.runner_id", 1, 0, map[int]driver.Value{2: issue174Later}},
		{"before-write", "SELECT d.reason,d.authority_ref,d.requested_at,d.runner_id", 2, 1, map[int]driver.Value{2: issue174Later}},
		{"wanted-owner-changed", "SELECT clone_id,clone_generation,source_kind", 2, 1, map[int]driver.Value{8: strings.Repeat("f", 64)}},
	} {
		t.Run(item.name, func(t *testing.T) {
			f, native := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			q, c := issue174ContinueObserve(t, f, native.native)
			c.prefix, c.fields, c.skipQueries = item.prefix, item.fields, item.skip
			v := &issue174Absence{f: f.issue174DisposalFixture}
			err := q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, v, issue174Later)
			if err == nil || c.hits != 1 || c.badShape || v.calls != item.probes {
				t.Fatal("changed disposal crossed the wrong observation boundary", err, c.hits, v.calls)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			c.prefix = ""
			handoffCheck(t, q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, v, issue174Later))
			if !reflect.DeepEqual(want, issue174ConsumerInventory(t, f.peer)) {
				t.Fatal("same-pool cleanup changed exact original authority")
			}
		})
	}
	// A malformed DB locator returned by the completed-publication authority
	// read cannot become a saved disposal, even when the SQL row count matched.
	pub := issue174PublishedDisposalSeed(t)
	f, native := pub.copy(t)
	before := issue174ConsumerInventory(t, f.peer)
	q, c := issue174ContinueObserve(t, f, native.native)
	c.prefix = "SELECT s.cursor_state_id,c.db_runtime_id"
	c.fields = map[int]driver.Value{1: "foreign"}
	if err := q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC); err == nil || c.hits != 1 {
		t.Fatal("malformed published DB locator granted disposal", err, c.hits)
	}
	issue174ConsumerUnchanged(t, f.peer, before)
	c.prefix = ""
	handoffCheck(t, q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC))
}

var errIssue174RollbackReply = errors.New("actual rollback reply lost")

// T02/J02: this wrapper first performs the real rollback, then refuses only
// its reply. A caller must not report successful admission confirmation after
// that cleanup error or lose the original statement failure.
type issue174RollbackObservation struct {
	handoffReplyConnector
	rollbackFault       bool
	rollbacks, connects int
	businessError       error
}

func (c *issue174RollbackObservation) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	c.connects++
	return &issue174RollbackConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174RollbackConn struct {
	*handoffReplyConn
	control *issue174RollbackObservation
}

func (c *issue174RollbackConn) BeginTx(ctx context.Context, options driver.TxOptions) (driver.Tx, error) {
	tx, err := c.handoffReplyConn.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	return &issue174RollbackTx{Tx: tx, control: c.control}, nil
}
func (c *issue174RollbackConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}
func (c *issue174RollbackConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	result, err := c.handoffReplyConn.ExecContext(ctx, query, args)
	if err != nil && c.control.rollbackFault && c.control.businessError == nil {
		c.control.businessError = err
	}
	return result, err
}

type issue174RollbackTx struct {
	driver.Tx
	control *issue174RollbackObservation
}

func (tx *issue174RollbackTx) Rollback() error {
	err := tx.Tx.Rollback()
	if tx.control.rollbackFault {
		tx.control.rollbackFault = false
		tx.control.rollbacks++
		return errors.Join(err, errIssue174RollbackReply)
	}
	return err
}

func TestIssue174BindingRollbackLoss(t *testing.T) {
	seed := newIssue174BindingSeed(t, "embedded")
	for _, name := range []string{"failed-admission", "successful-confirmation"} {
		t.Run(name, func(t *testing.T) {
			f, native := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			var path string
			handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
			c := &issue174RollbackObservation{handoffReplyConnector: handoffReplyConnector{path: path, native: native.native}}
			db := sql.OpenDB(c)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { _ = db.Close() })
			q, err := queue.New(db)
			handoffCheck(t, err)
			yes, err := q.ConfirmLiquibaseAdmission(t.Context(), seed.job, seed.record.RequestedTag, seed.record.BundleManifestDigest)
			handoffCheck(t, err)
			if !yes {
				t.Fatal("missing exact admitted control")
			}
			connections := c.connects
			c.rollbackFault = true
			if name == "failed-admission" {
				err = q.AdmitLiquibaseJob(t.Context(), seed.job, seed.record.RequestedTag, seed.record.BundleManifestDigest)
				if c.businessError == nil || !errors.Is(err, c.businessError) || !errors.Is(err, errIssue174RollbackReply) {
					t.Fatal("admission lost original statement or rollback error", err)
				}
			} else {
				yes, err = q.ConfirmLiquibaseAdmission(t.Context(), seed.job, seed.record.RequestedTag, seed.record.BundleManifestDigest)
				if yes || !errors.Is(err, errIssue174RollbackReply) || c.businessError != nil {
					t.Fatal("failed read-transaction cleanup reported admission confirmation", err, yes)
				}
			}
			if c.rollbacks != 1 || c.connects != connections || db.Stats().InUse != 0 {
				t.Fatal("rollback did not finish on its exact borrower")
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			yes, err = q.ConfirmLiquibaseAdmission(t.Context(), seed.job, seed.record.RequestedTag, seed.record.BundleManifestDigest)
			handoffCheck(t, err)
			if !yes || c.connects != connections || db.Stats().InUse != 0 {
				t.Fatal("clean rollback did not permit same-connection continuation")
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}

// J02: malformed admission input must not allocate a partially admitted job.
// The control is the actual current normal admission snapshot, not a reduced
// DTO accepted only for testing.
func TestIssue174AdmissionSnapshotRefusal(t *testing.T) {
	seed := newIssue174BindingSeed(t, "admit")
	positive, _ := seed.copy(t)
	handoffCheck(t, seed.call(t, positive))
	for _, item := range []struct {
		name string
		raw  *string
	}{
		{"missing-request", nil},
		{"invalid-json", issue174ContinuationString("{")},
		{"missing-snapshot", issue174ContinuationString(`{}`)},
		{"missing-arguments", issue174ContinuationString(`{"_sqlrs_container_admission":{"normalized_args":[],"mounts":["root"],"container_work_dir":"/workspace"}}`)},
		{"missing-mounts", issue174ContinuationString(`{"_sqlrs_container_admission":{"normalized_args":["update"],"mounts":[],"container_work_dir":"/workspace"}}`)},
		{"missing-directory", issue174ContinuationString(`{"_sqlrs_container_admission":{"normalized_args":["update"],"mounts":["root"],"container_work_dir":""}}`)},
	} {
		t.Run(item.name, func(t *testing.T) {
			f, _ := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			job := seed.job
			job.RequestJSON = item.raw
			if err := f.q.AdmitLiquibaseJob(t.Context(), job, seed.record.RequestedTag, seed.record.BundleManifestDigest); !errors.Is(err, queue.ErrLiquibaseBinding) {
				t.Fatal("malformed source snapshot was admitted", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}

func issue174ContinuationString(value string) *string { return &value }

func TestIssue174PublishedStateBindingObservation(t *testing.T) {
	seed := newIssue174SuccessFinalizationSeed(t, "publish")
	f, native := seed.copy(t)
	state := seed.working.entry.StateID
	want, found, err := f.q.GetLiquibaseStateExecution(t.Context(), state)
	handoffCheck(t, err)
	if !found || want != seed.working.session.ExecutionFingerprint {
		t.Fatal("published state lost exact execution provenance")
	}
	before := issue174ConsumerInventory(t, f.peer)
	q, c := issue174ContinueObserve(t, f, native.native)
	c.prefix = "SELECT execution_fingerprint FROM liquibase_state_bindings WHERE state_id=?"
	c.fields = map[int]driver.Value{0: "foreign"}
	got, found, err := q.GetLiquibaseStateExecution(t.Context(), state)
	if !errors.Is(err, queue.ErrLiquibaseBinding) || got != "" || found || c.hits != 1 {
		t.Fatal("malformed published-state binding became authority", err, c.hits)
	}
	issue174ConsumerUnchanged(t, f.peer, before)
	c.prefix = ""
	got, found, err = q.GetLiquibaseStateExecution(t.Context(), state)
	handoffCheck(t, err)
	if !found || got != want {
		t.Fatal("state-binding retry lost original identity")
	}
	issue174ConsumerUnchanged(t, f.peer, before)
}

// J02: losing the local pool is distinct from a successful missing-row read.
// An independent peer proves the admitted database and all rows remain intact.
func TestIssue174JournalClosedPoolRefusal(t *testing.T) {
	seed := newIssue174MatrixSeed(t, "failure", "save")
	type call func(*queue.SQLiteStore, *issue174FailureFixture) (any, bool, error)
	cases := []struct {
		name string
		read call
	}{
		{"generation", func(q *queue.SQLiteStore, f *issue174FailureFixture) (any, bool, error) {
			v, e := q.NextCloneGeneration(t.Context(), f.intent.JobID)
			return v, false, e
		}},
		{"state-binding", func(q *queue.SQLiteStore, f *issue174FailureFixture) (any, bool, error) {
			return q.GetLiquibaseStateExecution(t.Context(), strings.Repeat("9", 64))
		}},
		{"job-binding", func(q *queue.SQLiteStore, f *issue174FailureFixture) (any, bool, error) {
			return q.GetLiquibaseJobBinding(t.Context(), f.intent.JobID)
		}},
		{"execution-binding", func(q *queue.SQLiteStore, f *issue174FailureFixture) (any, bool, error) {
			return q.GetLiquibaseExecutionForJob(t.Context(), f.intent.JobID)
		}},
		{"planning-decision", func(q *queue.SQLiteStore, f *issue174FailureFixture) (any, bool, error) {
			return q.LoadPlanningDecision(t.Context(), f.intent.JobID)
		}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			f, _ := seed.copy(t)
			_, _, err := item.read(f.q, f)
			handoffCheck(t, err)
			before := issue174ConsumerInventory(t, f.peer)
			handoffCheck(t, f.db.Close())
			value, found, err := item.read(f.q, f)
			if err == nil || found || value == nil || !reflect.ValueOf(value).IsZero() {
				t.Fatal("closed pool became a definitive lookup or returned partial data", err, found, value)
			}
			handoffCheck(t, f.peer.PingContext(t.Context()))
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}

// T01: terminal event profile follows recorded work, not just the plan_only
// flag. Reject the other valid codec profile atomically, then accept the right
// one on the same queue. No task/operation is removed to manufacture zero work.
func TestIssue174FinalizationWorkProfileAgreement(t *testing.T) {
	for _, work := range []bool{false, true} {
		name := "no-work"
		if work {
			name = "completed-plan"
		}
		t.Run(name, func(t *testing.T) {
			var f *issue174FailureFixture
			if work {
				f = newIssue174MatrixPlanning(t, "plan")
			} else {
				s := newIssue174BindingSeed(t, "embedded")
				f, _ = s.copy(t)
				f.intent.JobID = s.job.JobID
			}
			right, wrong := finalizationcodec.Error, finalizationcodec.StatusError
			if work {
				right, wrong = wrong, right
			}
			outcome := finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: wrong, Problem: &finalizationcodec.PublicError{Code: "prepare_failed", Message: "Preparation failed"}}
			before := issue174ConsumerInventory(t, f.peer)
			got, err := f.q.BeginFinalization(t.Context(), f.intent.JobID, outcome, mainPathJournalUTC)
			if !errors.Is(err, queue.ErrLiquibaseFinalization) || !reflect.ValueOf(got).IsZero() {
				t.Fatal("wrong work/event profile selected terminal authority", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			outcome.EventProfile = right
			got, err = f.q.BeginFinalization(t.Context(), f.intent.JobID, outcome, mainPathJournalUTC)
			handoffCheck(t, err)
			if got.JobID != f.intent.JobID || got.Outcome.Kind != finalizationcodec.Failure || got.Outcome.EventProfile != right || got.ProjectionsRemovedAt != "" || got.InstancePin != "" {
				t.Fatal("correct profile lost exact initial authority")
			}
		})
	}
}

// P02/J02: a saved immutable explanation is not replaced or partially repaired
// when a row is contradictory. Preserve its original bytes/digest/time.
func TestIssue174PlanningDecisionAgreement(t *testing.T) {
	seed := newIssue174MatrixSeed(t, "explain", "begin")
	positive, _ := seed.copy(t)
	decision, found, err := positive.q.LoadPlanningDecision(t.Context(), positive.intent.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("missing real saved explanation")
	}
	before := issue174ConsumerInventory(t, positive.peer)
	encoded, digest, err := positive.q.SavePlanningDecision(t.Context(), positive.intent.JobID, decision, issue174Later)
	handoffCheck(t, err)
	wantJSON, wantDigest, err := planningcodec.CanonicalDecision(decision)
	handoffCheck(t, err)
	if encoded != wantJSON || digest != wantDigest {
		t.Fatal("repeat changed immutable decision")
	}
	issue174ConsumerUnchanged(t, positive.peer, before)
	cases := []struct {
		name   string
		fields map[int]driver.Value
	}{
		{"wrong-purpose", map[int]driver.Value{0: "prepare"}},
		{"saved-without-json", map[int]driver.Value{1: nil}},
		{"saved-without-digest", map[int]driver.Value{2: nil}},
		{"partial-unsaved", map[int]driver.Value{3: nil}},
		{"malformed-json", map[int]driver.Value{1: "{"}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			f, native := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			q, c := issue174ContinueObserve(t, f, native.native)
			c.prefix = "SELECT j.purpose,i.cache_decision_json,i.cache_decision_digest,i.decision_saved_at"
			c.fields = item.fields
			raw, digest, err := q.SavePlanningDecision(t.Context(), f.intent.JobID, decision, issue174Later)
			if err == nil || raw != "" || digest != "" || c.hits != 1 || c.badShape {
				t.Fatal("contradictory saved decision was accepted or repaired", err, c.hits)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			c.prefix = ""
			raw, digest, err = q.SavePlanningDecision(t.Context(), f.intent.JobID, decision, issue174Later)
			handoffCheck(t, err)
			if raw != wantJSON || digest != wantDigest {
				t.Fatal("same-pool retry replaced original decision")
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
	for _, name := range []string{"changed-lookup", "invalid-decision"} {
		t.Run(name, func(t *testing.T) {
			f, _ := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			changed := decision
			if name == "changed-lookup" {
				changed.ReasonCode = "different_lookup"
			} else {
				changed.Decision = "invalid"
			}
			raw, digest, err := f.q.SavePlanningDecision(t.Context(), f.intent.JobID, changed, issue174Later)
			if err == nil || raw != "" || digest != "" {
				t.Fatal("changed/invalid lookup replaced saved explanation", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}

// P02/J02: continuation is an immutable complete task graph. It permits task
// progress, but cannot accept another graph or a partial/malformed observation.
func TestIssue174PlanningSuffixAgreement(t *testing.T) {
	p := newPlanningDBFixture(t, 0)
	p.complete(t)
	p.retireCapture(t)
	_ = p.firstLaunch(t)
	tasks, err := p.q.ListTasks(t.Context(), p.attempt.JobID)
	handoffCheck(t, err)
	for index := 1; index < len(tasks); index++ {
		tasks[index].Status = "queued"
	}
	var path string
	handoffCheck(t, p.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
	peer, err := sql.Open("sqlite", path)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	bridge := &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: p.db, q: p.q, peer: peer}}
	before := issue174ConsumerInventory(t, bridge.peer)
	handoffCheck(t, p.q.AppendPlanningSuffix(t.Context(), p.attempt.JobID, tasks))
	issue174ConsumerUnchanged(t, bridge.peer, before)
	for _, name := range []string{"missing-tail", "foreign-input", "wrong-position", "wrong-first-task", "single-task"} {
		t.Run(name, func(t *testing.T) {
			changed := append([]queue.TaskRecord(nil), tasks...)
			switch name {
			case "missing-tail":
				changed = changed[:len(changed)-1]
			case "foreign-input":
				value := strings.Repeat("a", 64)
				changed[1].TaskHash = &value
			case "wrong-position":
				changed[1].Position = 0
			case "wrong-first-task":
				changed[0].TaskID = "foreign"
			case "single-task":
				changed = changed[:1]
			}
			if !errors.Is(p.q.AppendPlanningSuffix(t.Context(), p.attempt.JobID, changed), queue.ErrPlanningSchema) {
				t.Fatal("different continuation was accepted", name)
			}
			issue174ConsumerUnchanged(t, bridge.peer, before)
		})
	}
	for _, item := range []struct {
		name   string
		fields map[int]driver.Value
	}{
		{"unreadable-position", map[int]driver.Value{2: struct{}{}}},
		{"missing-plan-identity", map[int]driver.Value{1: "foreign"}},
		{"unfinished-plan", map[int]driver.Value{4: "running"}},
	} {
		t.Run(item.name, func(t *testing.T) {
			q, c := issue174ContinueObserve(t, bridge, p.db.Driver())
			c.prefix = "SELECT job_id,task_id,position,type,status,planner_kind,"
			c.fields = item.fields
			if err := q.AppendPlanningSuffix(t.Context(), p.attempt.JobID, tasks); err == nil || c.hits != 1 || c.badShape {
				t.Fatal("malformed continuation observation granted append", err, c.hits)
			}
			issue174ConsumerUnchanged(t, bridge.peer, before)
			c.prefix = ""
			handoffCheck(t, q.AppendPlanningSuffix(t.Context(), p.attempt.JobID, tasks))
			issue174ConsumerUnchanged(t, bridge.peer, before)
		})
	}
	// The projected per-step identity requires the complete pinned input.
	record := p.record
	control, err := queue.ProjectLiquibaseStepBinding(record, `["update-count","1"]`, strings.Repeat("5", 64), "1", "author", "change.sql", strings.Repeat("6", 64))
	handoffCheck(t, err)
	if control.AdapterBindingDigest != record.ExecutionFingerprint || control.InputManifestDigest != record.BundleManifestDigest {
		t.Fatal("valid projected step lost binding")
	}
	record.ExecutionFingerprint = ""
	got, err := queue.ProjectLiquibaseStepBinding(record, `["update-count","1"]`, strings.Repeat("5", 64), "1", "author", "change.sql", strings.Repeat("6", 64))
	if err == nil || !reflect.ValueOf(got).IsZero() {
		t.Fatal("unbound step acquired an execution identity")
	}
}

func (c *issue174ContinuationObservation) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174ContinuationConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174ContinuationConn struct {
	*handoffReplyConn
	control *issue174ContinuationObservation
}

func (c *issue174ContinuationConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.handoffReplyConn.QueryContext(ctx, query, args)
	if err != nil || c.control.prefix == "" || !strings.HasPrefix(strings.TrimSpace(query), c.control.prefix) {
		return rows, err
	}
	c.control.matched++
	if c.control.matched != c.control.skipQueries+1 {
		return rows, nil
	}
	return &issue174ContinuationRows{Rows: rows, control: c.control}, nil
}

type issue174ContinuationRows struct {
	driver.Rows
	control *issue174ContinuationObservation
	seen    int
	changed bool
}

func (r *issue174ContinuationRows) Next(values []driver.Value) error {
	err := r.Rows.Next(values)
	if err != nil {
		return err
	}
	r.seen++
	if r.changed || r.seen <= r.control.skipRows {
		return nil
	}
	r.changed = true
	r.control.hits++
	for column, value := range r.control.fields {
		if column < 0 || column >= len(values) {
			r.control.badShape = true
			return errIssue174MatrixRead
		}
		values[column] = value
	}
	return nil
}

func issue174ContinueObserve(t *testing.T, f *issue174FailureFixture, native driver.Driver) (*queue.SQLiteStore, *issue174ContinuationObservation) {
	t.Helper()
	var path string
	handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
	c := &issue174ContinuationObservation{handoffReplyConnector: handoffReplyConnector{path: path, native: native}}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	return q, c
}

func TestIssue174SelectedOwnerRelationalObservations(t *testing.T) {
	const clones = "SELECT clone_id,clone_generation,source_kind"
	const attempts = "SELECT a.job_id,a.task_id,a.attempt_no,a.clone_id"
	const sessions = "SELECT session_id,job_id,clone_id,session_no"
	const invocations = "SELECT job_id,task_id,attempt_no,session_id,invocation_ref"
	const disposal = "SELECT d.reason,d.authority_ref,d.requested_at,d.runner_id"
	cases := []struct {
		name, history, prefix string
		row                   int
		fields                map[int]driver.Value
	}{
		{"clone-without-runtime", "save", clones, 0, map[int]driver.Value{8: ""}},
		{"planner-not-closed", "save", attempts, 1, map[int]driver.Value{8: "planned"}},
		{"planner-wrong-executor-kind", "save", attempts, 1, map[int]driver.Value{14: "session_exec"}},
		{"child-retired-before-close", "save", invocations, 0, map[int]driver.Value{15: mainPathJournalUTC}},
		{"child-foreign-active-phase", "save", attempts, 0, map[int]driver.Value{8: "created"}},
		{"retired-runner-not-retired", "retired", sessions, 0, map[int]driver.Value{14: "stopped"}},
		{"retired-runner-still-has-cursor", "retired", sessions, 0, map[int]driver.Value{16: "image", 17: "foreign"}},
		{"retired-child-not-retired", "retired", invocations, 0, map[int]driver.Value{15: nil}},
		{"retired-child-not-closed", "retired", attempts, 0, map[int]driver.Value{8: "exec_completed"}},
		{"original-failure-authority-differs", "saved", disposal, 0, map[int]driver.Value{1: pgDigest("a")}},
		{"original-runner-differs", "saved", disposal, 0, map[int]driver.Value{3: strings.Repeat("d", 64)}},
	}
	for _, history := range []string{"save", "saved", "retired"} {
		phase := "save"
		if history == "saved" {
			phase = "database"
		}
		if history == "retired" {
			phase = "confirm"
		}
		seed := newIssue174MatrixSeed(t, "failure", phase)
		call := func(q *queue.SQLiteStore, f *issue174FailureFixture) error {
			if history == "retired" {
				return q.DiscardSelectedLiquibaseFailureSession(t.Context(), f.intent, f.session, &issue174Absence{f: f.issue174DisposalFixture}, mainPathJournalUTC)
			}
			return q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, mainPathJournalUTC)
		}
		control, _ := seed.copy(t)
		handoffCheck(t, call(control.q, control))
		want := issue174ConsumerInventory(t, control.peer)
		for _, item := range cases {
			if item.history != history {
				continue
			}
			t.Run(item.name, func(t *testing.T) {
				f, native := seed.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				q, observed := issue174ContinueObserve(t, f, native.native)
				observed.prefix, observed.fields, observed.skipRows = item.prefix, item.fields, item.row
				err := call(q, f)
				if err == nil || observed.hits != 1 || observed.badShape {
					t.Fatal("contradictory owner granted cleanup or missed its observation", err, observed.hits)
				}
				issue174ConsumerUnchanged(t, f.peer, before)
				observed.prefix = ""
				handoffCheck(t, call(q, f))
				if !reflect.DeepEqual(want, issue174ConsumerInventory(t, f.peer)) {
					t.Fatal("same-pool continuation changed the exact control result")
				}
			})
		}
	}
}

// J02: immutable execution metadata must be validated even when SQLite itself
// successfully returns the row. No schema is modified to construct bad data.
func TestIssue174ExecutionBindingObservedIntegrity(t *testing.T) {
	seed := newIssue174MatrixSeed(t, "failure", "save")
	control, _ := seed.copy(t)
	want, found, err := control.q.GetLiquibaseExecutionForJob(t.Context(), control.intent.JobID)
	handoffCheck(t, err)
	if !found {
		t.Fatal("missing real execution binding")
	}
	for _, item := range []struct {
		name   string
		column int
		value  driver.Value
	}{
		{"execution-digest", 0, "foreign"}, {"declaration-digest", 1, "foreign"},
		{"target-digest", 3, "foreign"}, {"manifest-digest", 8, "foreign"},
		{"driver-digest", 10, "foreign"}, {"bundle-digest", 12, "foreign"},
		{"config-digest", 13, "foreign"}, {"index-digest", 7, "foreign"},
		{"requested-tag", 2, ""}, {"platform-os", 4, ""}, {"platform-arch", 5, ""},
		{"policy", 14, ""}, {"created-at", 15, ""},
	} {
		t.Run(item.name, func(t *testing.T) {
			f, native := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			q, c := issue174ContinueObserve(t, f, native.native)
			c.prefix = "SELECT e.execution_fingerprint,e.declaration_digest,e.requested_tag,"
			c.fields = map[int]driver.Value{item.column: item.value}
			got, found, err := q.GetLiquibaseExecutionForJob(t.Context(), f.intent.JobID)
			if !errors.Is(err, queue.ErrLiquibaseBinding) || found || !reflect.ValueOf(got).IsZero() || c.hits != 1 || c.badShape {
				t.Fatal("malformed binding returned partial authority", err, c.hits)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			c.prefix = ""
			got, found, err = q.GetLiquibaseExecutionForJob(t.Context(), f.intent.JobID)
			handoffCheck(t, err)
			if !found || !reflect.DeepEqual(got, want) {
				t.Fatal("same-pool read lost immutable binding")
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}

// T01: error-only finalization requires NO recorded work, including tasks
// and owned operations. A completed plan is work even when PlanOnly is true.
// Use actual admission before any task/allocation, keeping every schema guard.
func TestIssue174ZeroWorkFailureAndProjectionRepeat(t *testing.T) {
	seed := newIssue174BindingSeed(t, "embedded")
	f, _ := seed.copy(t)
	f.intent.JobID = seed.job.JobID
	outcome := finalizationcodec.Outcome{Kind: finalizationcodec.Failure, EventProfile: finalizationcodec.Error, Problem: &finalizationcodec.PublicError{Code: "planning_failed", Message: "Planning failed"}}
	intent, err := f.q.BeginFinalization(t.Context(), f.intent.JobID, outcome, mainPathJournalUTC)
	handoffCheck(t, err)
	f.intent = intent
	probe := &issue174MatrixProjections{f: f}
	confirmed, err := f.q.ConfirmProjectionsRemoved(t.Context(), intent, probe, mainPathJournalUTC)
	handoffCheck(t, err)
	before := issue174ConsumerInventory(t, f.peer)
	repeated, err := f.q.ConfirmProjectionsRemoved(t.Context(), intent, probe, issue174Later)
	handoffCheck(t, err)
	if !reflect.DeepEqual(confirmed, repeated) || probe.calls != 2 || repeated.ProjectionsRemovedAt != mainPathJournalUTC {
		t.Fatal("projection repeat skipped observation or replaced first time")
	}
	issue174ConsumerUnchanged(t, f.peer, before)
	oldEvents, err := f.q.ListEventsSince(t.Context(), intent.JobID, 0)
	handoffCheck(t, err)
	handoffCheck(t, f.q.CommitFinalization(t.Context(), confirmed, issue174Later, "2026-11-08T12:00:01Z"))
	job, found, err := f.q.GetJob(t.Context(), intent.JobID)
	handoffCheck(t, err)
	const problemJSON = `{"code":"planning_failed","message":"Planning failed"}`
	if !found || job.Status != "failed" || job.ResultJSON != nil || job.ErrorJSON == nil || *job.ErrorJSON != problemJSON || job.FinishedAt == nil || *job.FinishedAt != issue174Later {
		t.Fatal("zero-work failure did not become the exact terminal error")
	}
	events, err := f.q.ListEventsSince(t.Context(), intent.JobID, 0)
	handoffCheck(t, err)
	if len(events) != len(oldEvents)+1 {
		t.Fatal("terminal finalization rewrote history or emitted extra events")
	}
	for index := range oldEvents {
		if !reflect.DeepEqual(events[index], oldEvents[index]) {
			t.Fatal("terminal finalization rewrote an existing event")
		}
	}
	last := events[len(oldEvents)]
	if last.Type != "error" || last.Status == nil || *last.Status != "failed" || last.ErrorJSON == nil || *last.ErrorJSON != problemJSON || last.Ts != issue174Later {
		t.Fatal("zero-work failure lost the error-only event profile", events)
	}
}
