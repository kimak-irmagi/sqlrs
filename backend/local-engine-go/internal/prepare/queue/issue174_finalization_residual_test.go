// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// T01/T02/J01: late failure and cancellation follow actually completed and
// retired planning history. These fixtures use only existing normal writers.
func issue174LateFinalizationSeed(t *testing.T, kind string) *issue174MatrixSeed {
	t.Helper()
	f := newIssue174MatrixPlanning(t, "plan")
	outcome := handoffFailure()
	if kind == "cancelled" {
		_, err := f.q.RequestJobCancellation(t.Context(), f.intent.JobID, mainPathJournalUTC)
		handoffCheck(t, err)
		outcome.Kind = finalizationcodec.Cancelled
		problem := *outcome.Problem
		problem.Code, problem.Message = "cancelled", "job cancelled"
		outcome.Problem = &problem
	}
	canonical, digest, err := finalizationcodec.Encode(outcome)
	handoffCheck(t, err)
	f.intent.Outcome, f.intent.CanonicalJSON, f.intent.Digest = outcome, canonical, digest
	file := filepath.Join(t.TempDir(), "normal-late-finalization.db")
	_, err = f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: f, snapshot: file, kind: kind, phase: "begin"}
}

// Reject the actual SQLite statement with the connection's additional
// query_only guard, including UPDATEs that match zero rows. This never disables
// a schema guard or fabricates a successful result; SQL itself returns READONLY.
type issue174FinalizationReadonlyConnector struct {
	handoffReplyConnector
	statement   string
	hits        int
	nativeError error
}

func (c *issue174FinalizationReadonlyConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174FinalizationReadonlyConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174FinalizationReadonlyConn struct {
	*handoffReplyConn
	control *issue174FinalizationReadonlyConnector
}

func (c *issue174FinalizationReadonlyConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if c.control.statement == "" || !strings.Contains(query, c.control.statement) {
		return c.handoffReplyConn.ExecContext(ctx, query, args)
	}
	native := c.Conn.(driver.ExecerContext)
	if _, err := native.ExecContext(ctx, "PRAGMA query_only=ON", nil); err != nil {
		return nil, err
	}
	result, err := c.handoffReplyConn.ExecContext(ctx, query, args)
	c.control.hits++
	c.control.nativeError = err
	_, reset := native.ExecContext(context.Background(), "PRAGMA query_only=OFF", nil)
	return result, errors.Join(err, reset)
}

func issue174LateReadonlyCopy(t *testing.T, seed *issue174MatrixSeed) (*issue174FailureFixture, *issue174FinalizationReadonlyConnector) {
	t.Helper()
	data, err := os.ReadFile(seed.snapshot)
	handoffCheck(t, err)
	file := filepath.Join(t.TempDir(), "case.db")
	handoffCheck(t, os.WriteFile(file, data, 0600))
	c := &issue174FinalizationReadonlyConnector{handoffReplyConnector: handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	f := *seed.f
	d := *seed.f.issue174DisposalFixture
	d.db, d.peer, d.q = db, peer, q
	f.issue174DisposalFixture = &d
	return &f, c
}

func issue174FinalizationAssertSelected(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	after := issue174ConsumerInventory(t, f.peer)
	for table, raw := range before {
		if table != "prepare_liquibase_job_finalizations" && after[table] != raw {
			t.Fatal("selection changed unrelated history or sequence", table)
		}
	}
	old := f.namedRows(t, "prepare_liquibase_job_finalizations", before["prepare_liquibase_job_finalizations"])
	current := f.namedRows(t, "prepare_liquibase_job_finalizations", after["prepare_liquibase_job_finalizations"])
	if len(current) != len(old)+1 {
		t.Fatal("selection did not add exactly one immutable intent")
	}
	for _, prior := range old {
		found := false
		for _, row := range current {
			if reflect.DeepEqual(prior, row) {
				found = true
			}
		}
		if !found {
			t.Fatal("selection changed another winner")
		}
	}
	want := map[string]any{"job_id": f.intent.JobID, "format_revision": float64(1), "outcome_kind": string(f.intent.Outcome.Kind), "event_profile": string(f.intent.Outcome.EventProfile), "instance_id": nil, "instance_pin": nil, "outcome_json": f.intent.CanonicalJSON, "outcome_digest": f.intent.Digest, "final_state_id": nil, "created_at": f.intent.CreatedAt, "projections_removed_at": nil}
	matched := 0
	for _, row := range current {
		if row["job_id"] == f.intent.JobID {
			matched++
			if !reflect.DeepEqual(row, want) {
				t.Fatal("selection lost a complete immutable intent field")
			}
		}
	}
	if matched != 1 {
		t.Fatal("selection belongs to another job")
	}
}

func TestIssue174LateFinalizationSelection(t *testing.T) {
	for _, kind := range []string{"failure", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			seed := issue174LateFinalizationSeed(t, kind)
			for _, fault := range []string{"control", "insert", "recovering-tasks", "running-tasks", "busy", "lost-reply", "unreadable", "contradictory"} {
				t.Run(fault, func(t *testing.T) {
					f, c := issue174LateReadonlyCopy(t, seed)
					before := issue174ConsumerInventory(t, f.peer)
					var held *sql.Tx
					switch fault {
					case "insert":
						c.statement = "INSERT INTO prepare_liquibase_job_finalizations"
					case "recovering-tasks":
						c.statement = "UPDATE prepare_tasks SET status='running'"
					case "running-tasks":
						c.statement = "UPDATE prepare_tasks SET status='failed'"
					case "busy":
						var err error
						held, err = f.peer.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
						handoffCheck(t, err)
						defer held.Rollback()
						var n int
						handoffCheck(t, held.QueryRow("SELECT count(*) FROM prepare_jobs").Scan(&n))
					case "lost-reply", "unreadable", "contradictory":
						c.armed = true
						if fault == "unreadable" {
							c.field = "unavailable"
						}
						if fault == "contradictory" {
							c.field = "outcome_digest"
						}
					}
					got, err := f.q.BeginFinalization(t.Context(), f.intent.JobID, f.intent.Outcome, mainPathJournalUTC)
					if held != nil {
						handoffCheck(t, held.Rollback())
					}
					switch fault {
					case "control", "lost-reply":
						handoffCheck(t, err)
						if !reflect.DeepEqual(got, f.intent) {
							t.Fatal("late selection lost complete immutable outcome")
						}
					case "insert", "recovering-tasks", "running-tasks":
						var coded interface{ Code() int }
						if err == nil || c.hits != 1 || !errors.As(c.nativeError, &coded) || coded.Code() != 8 || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
							t.Fatal("real READONLY refusal gained partial selection", err, c.nativeError)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
						return
					case "busy":
						var coded interface{ Code() int }
						if !errors.As(err, &coded) || coded.Code() != 5 || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
							t.Fatal("not actual late selection COMMIT BUSY", err)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
						return
					default:
						if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || c.reads == 0 || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
							t.Fatal("unverified selection lost indeterminacy", err)
						}
					}
					if fault == "lost-reply" || fault == "unreadable" || fault == "contradictory" {
						if c.commits != 1 {
							t.Fatal("lost reply did not follow one real commit", c.commits)
						}
					}
					c.field = ""
					issue174FinalizationAssertSelected(t, f, before)
					after := issue174ConsumerInventory(t, f.peer)
					repeated, err := f.q.BeginFinalization(t.Context(), f.intent.JobID, f.intent.Outcome, issue174Later)
					handoffCheck(t, err)
					if !reflect.DeepEqual(repeated, f.intent) {
						t.Fatal("repeat changed first selection time or outcome")
					}
					issue174ConsumerUnchanged(t, f.peer, after)
					alternate := f.intent.Outcome
					problem := *alternate.Problem
					problem.Message += " alternative"
					alternate.Problem = &problem
					if rejected, err := f.q.BeginFinalization(t.Context(), f.intent.JobID, alternate, issue174Later); err == nil || !reflect.DeepEqual(rejected, queue.FinalizationSnapshot{}) {
						t.Fatal("different late winner replaced immutable intent", err)
					}
					issue174ConsumerUnchanged(t, f.peer, after)
				})
			}
		})
	}
}

func TestIssue174FinalizationUnavailableStore(t *testing.T) {
	for _, variant := range []string{"nil", "zero"} {
		t.Run(variant, func(t *testing.T) {
			var q *queue.SQLiteStore
			if variant == "zero" {
				q = &queue.SQLiteStore{}
			}
			ctx := t.Context()
			if got, err := q.BeginFinalization(ctx, "job", handoffFailure(), mainPathJournalUTC); !errors.Is(err, queue.ErrLiquibaseFinalization) || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
				t.Fatal("unavailable store returned selection", err)
			}
			if got, err := q.ConfirmProjectionsRemoved(ctx, queue.FinalizationSnapshot{}, nil, mainPathJournalUTC); !errors.Is(err, queue.ErrLiquibaseFinalization) || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
				t.Fatal("unavailable store returned projection proof", err)
			}
			if err := q.CommitFinalization(ctx, queue.FinalizationSnapshot{}, mainPathJournalUTC, issue174Later); !errors.Is(err, queue.ErrLiquibaseFinalization) {
				t.Fatal("unavailable store committed", err)
			}
			if got, found, err := q.LoadFinalization(ctx, "job"); !errors.Is(err, queue.ErrLiquibaseFinalization) || found || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
				t.Fatal("unavailable store returned retained authority", err)
			}
			if pin, err := q.HasPublicationPin(ctx, "instance"); !errors.Is(err, queue.ErrLiquibaseFinalization) || pin {
				t.Fatal("unavailable store returned publication pin", err)
			}
		})
	}
}

// Caller references must still match the actual retained plan/decision. Codec
// validity alone grants neither a new winner nor projection-cleanup authority.
func TestIssue174FinalizationPlanReferenceRefusal(t *testing.T) {
	for _, kind := range []string{"plan", "explain"} {
		t.Run(kind, func(t *testing.T) {
			seed := newIssue174MatrixSeed(t, kind, "begin")
			for _, variant := range []string{"control", "empty-job", "unknown-job", "invalid-time", "codec-invalid", "payload-missing", "plan-digest", "result-digest", "wrong-kind", "prepare-route", "cancelled-context", "accepted-cancel"} {
				t.Run(variant, func(t *testing.T) {
					f, _ := seed.copy(t)
					job, at, ctx := f.intent.JobID, mainPathJournalUTC, t.Context()
					outcome := f.intent.Outcome
					if outcome.Plan != nil {
						value := *outcome.Plan
						outcome.Plan = &value
					}
					if outcome.Explanation != nil {
						value := *outcome.Explanation
						outcome.Explanation = &value
					}
					switch variant {
					case "empty-job":
						job = ""
					case "unknown-job":
						job = "foreign"
					case "invalid-time":
						at = "2026-02-30T00:00:00Z"
					case "codec-invalid":
						outcome.EventProfile = finalizationcodec.Error
					case "payload-missing":
						outcome.Plan, outcome.Explanation = nil, nil
					case "plan-digest":
						if outcome.Plan != nil {
							outcome.Plan.PlanDigest = pgDigest("b")
						} else {
							outcome.Explanation.PlanDigest = pgDigest("b")
						}
					case "result-digest":
						if outcome.Plan != nil {
							outcome.Plan.ProjectionDigest = pgDigest("b")
						} else {
							outcome.Explanation.DecisionDigest = pgDigest("b")
						}
					case "wrong-kind":
						if outcome.Plan != nil {
							outcome = finalizationcodec.Outcome{Kind: finalizationcodec.CacheExplainSuccess, EventProfile: finalizationcodec.Result, Explanation: &finalizationcodec.ExplanationReference{PlanDigest: outcome.Plan.PlanDigest, DecisionDigest: outcome.Plan.ProjectionDigest}}
						} else {
							outcome = finalizationcodec.Outcome{Kind: finalizationcodec.PlanSuccess, EventProfile: finalizationcodec.Status, Plan: &finalizationcodec.PlanReference{PlanDigest: outcome.Explanation.PlanDigest, ProjectionDigest: outcome.Explanation.DecisionDigest}}
						}
					case "prepare-route":
						outcome = finalizationcodec.Outcome{Kind: finalizationcodec.PrepareSuccess, EventProfile: finalizationcodec.StatusResult, Prepare: &finalizationcodec.PrepareReference{InstanceID: "foreign", StateID: "foreign"}}
					case "cancelled-context":
						cancelled, cancel := context.WithCancel(ctx)
						cancel()
						ctx = cancelled
					case "accepted-cancel":
						_, err := f.q.RequestJobCancellation(ctx, job, at)
						handoffCheck(t, err)
					}
					before := issue174ConsumerInventory(t, f.peer)
					got, err := f.q.BeginFinalization(ctx, job, outcome, at)
					if variant == "control" {
						handoffCheck(t, err)
						if !reflect.DeepEqual(got, f.intent) {
							t.Fatal("normal plan/decision selection lost complete reference")
						}
						issue174FinalizationAssertSelected(t, f, before)
					} else {
						if err == nil || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) {
							t.Fatal("invalid plan/decision reference gained partial authority", err)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					}
				})
			}
		})
	}
}

// Terminal timestamps and the projection-absence proof remain bound to the
// selected intent. A repeat preserves the original finish/retention history.
func TestIssue174FinalizationTerminalReferenceRefusal(t *testing.T) {
	for _, kind := range []string{"plan", "explain"} {
		t.Run(kind, func(t *testing.T) {
			seed := newIssue174MatrixSeed(t, kind, "commit")
			for _, variant := range []string{"control", "invalid-finish", "invalid-retention", "equal-retention", "expired-retention", "job", "digest", "canonical", "typed-reference", "created-at", "missing-proof", "different-proof", "cancelled-context"} {
				t.Run(variant, func(t *testing.T) {
					f, _ := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					intent, at, until, ctx := f.intent, issue174Later, "2026-11-08T12:00:01Z", t.Context()
					switch variant {
					case "invalid-finish":
						at = "invalid"
					case "invalid-retention":
						until = "invalid"
					case "equal-retention":
						until = at
					case "expired-retention":
						until = mainPathJournalUTC
					case "job":
						intent.JobID = "foreign"
					case "digest":
						intent.Digest = pgDigest("b")
					case "canonical":
						intent.CanonicalJSON = "{}"
					case "typed-reference":
						if intent.Outcome.Plan != nil {
							value := *intent.Outcome.Plan
							value.PlanDigest = pgDigest("b")
							intent.Outcome.Plan = &value
						} else {
							value := *intent.Outcome.Explanation
							value.PlanDigest = pgDigest("b")
							intent.Outcome.Explanation = &value
						}
					case "created-at":
						intent.CreatedAt = issue174Later
					case "missing-proof":
						intent.ProjectionsRemovedAt = ""
					case "different-proof":
						intent.ProjectionsRemovedAt = "2026-11-09T12:00:00Z"
					case "cancelled-context":
						cancelled, cancel := context.WithCancel(ctx)
						cancel()
						ctx = cancelled
					}
					err := f.q.CommitFinalization(ctx, intent, at, until)
					if variant != "control" {
						if err == nil {
							t.Fatal("forged terminal reference or time gained publication")
						}
						issue174ConsumerUnchanged(t, f.peer, before)
						return
					}
					handoffCheck(t, err)
					legacyBefore := make(map[string]string, len(before))
					for table, raw := range before {
						if table != "sqlite_sequence" {
							legacyBefore[table] = raw
						}
					}
					seed.assertControl(t, f, legacyBefore)
					after := issue174ConsumerInventory(t, f.peer)
					handoffCheck(t, f.q.CommitFinalization(t.Context(), f.intent, "2026-11-09T12:00:00Z", "2026-11-10T12:00:00Z"))
					issue174ConsumerUnchanged(t, f.peer, after)
				})
			}
		})
	}
}
