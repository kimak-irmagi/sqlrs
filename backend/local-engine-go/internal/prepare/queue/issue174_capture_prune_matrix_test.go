// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// issue174PruneAfterProbe changes only the subsequent returned metadata at the
// reached observation boundary. The first observation uses the actual plan.
type issue174PruneAfterProbe struct {
	*mainPathPruneProbe
	after func()
}

func (v *issue174PruneAfterProbe) VerifyLiquibaseCapturePruned(ctx context.Context, p queue.CapturePrunePlan) error {
	if err := v.mainPathPruneProbe.VerifyLiquibaseCapturePruned(ctx, p); err != nil {
		return err
	}
	v.after()
	return nil
}

// J01/J02/T02: normal publication A and reservation B own the prune transition.
// Existing verifier doubles qualify SQL provenance only, not physical absence.
// No state is fabricated, no schema guard is disabled, no producer is added.
// See docs/architecture/issue174-coverage-program-2026-11-18.md, J01/J02/T02.
func TestIssue174CapturePruneTransactionBoundaries(t *testing.T) {
	db, q, session, execution := mainPathSessionJournal(t)
	first, err := q.PlanLiquibaseSessionInvocation(t.Context(), session, "execute", execution, mainPathInvocationPlan("prune-matrix-first"))
	handoffCheck(t, err)
	session = mainPathPublishStep(t, db, q, session, first, strings.Repeat("2", 64))
	next := mainPathNextInvocation(t, q, session, execution, "execute-next", "prune-matrix-next")
	plan, err := q.ReadLiquibaseCapturePrunePlan(t.Context(), session, next)
	handoffCheck(t, err)
	if plan == nil || plan.VerifiedAt != "" {
		t.Fatal("missing unconfirmed normal predecessor")
	}
	file := filepath.Join(t.TempDir(), "normal-prune.db")
	_, err = db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	seed := &issue174LifecycleSeed{issue174MatrixSeed: &issue174MatrixSeed{snapshot: file, f: &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: db, q: q, session: session}, invocation: next}}}
	fresh := func(t *testing.T) (*issue174FailureFixture, *issue174LifecycleConnector, *mainPathPruneProbe) {
		t.Helper()
		f, c := seed.copy(t)
		v := &mainPathPruneProbe{db: f.peer, want: *plan}
		c.probes = func() int { return v.calls }
		return f, c, v
	}
	call := func(t *testing.T, f *issue174FailureFixture, v *mainPathPruneProbe) error {
		return f.q.ConfirmLiquibaseCapturePruned(t.Context(), session, next, v, mainPathJournalUTC)
	}
	assertSaved := func(t *testing.T, f *issue174FailureFixture, before map[string]string) {
		t.Helper()
		after := issue174ConsumerInventory(t, f.peer)
		for table, raw := range before {
			if table != "prepare_liquibase_capture_slots" && table != "prepare_liquibase_capture_retirements" && after[table] != raw {
				t.Fatal("prune changed unrelated history", table)
			}
		}
		var slots int
		handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM prepare_liquibase_capture_slots WHERE session_id=?", session.SessionID).Scan(&slots))
		if slots != 1 {
			t.Fatal("prune did not release exactly its predecessor slot", slots)
		}
		saved, err := f.q.ReadLiquibaseCapturePrunePlan(t.Context(), session, next)
		handoffCheck(t, err)
		if saved == nil || saved.VerifiedAt != mainPathJournalUTC || saved.AbsenceKind != "path_absent" || saved.RetirementRef != plan.RetirementRef || saved.NextInvocationRef != next.InvocationRef {
			t.Fatal("prune lost exact immutable receipt")
		}
		stable := issue174ConsumerInventory(t, f.peer)
		handoffCheck(t, f.q.ConfirmLiquibaseCapturePruned(t.Context(), session, next, nil, mainPathJournalUTC))
		issue174ConsumerUnchanged(t, f.peer, stable)
	}
	positive, c, v := fresh(t)
	before := issue174ConsumerInventory(t, positive.peer)
	c.record = true
	err = call(t, positive, v)
	c.record = false
	handoffCheck(t, err)
	if v.calls != 1 || len(c.writes) != 2 {
		t.Fatal("normal prune did not observe once and change two owned tables", v.calls, len(c.writes))
	}
	reads := append([]issue174MatrixRead(nil), c.reads...)
	writes := append([]issue174MatrixWrite(nil), c.writes...)
	assertSaved(t, positive, before)
	committed := issue174ConsumerInventory(t, positive.peer)
	for index, read := range reads {
		for _, mode := range []string{"query", "stream"} {
			t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
				f, c, v := fresh(t)
				before := issue174ConsumerInventory(t, f.peer)
				c.record, c.failAt, c.stream = true, index+1, mode == "stream"
				err := call(t, f, v)
				c.record = false
				if err == nil || c.hits != 1 || len(c.reads) < index+1 || c.reads[index] != read || v.calls != read.probes {
					t.Fatal("unreadable prune authority advanced, repeated observation or missed exact boundary", err, c.hits, v.calls)
				}
				issue174ConsumerUnchanged(t, f.peer, before)
			})
		}
	}
	for index, write := range writes {
		t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
			f, c, v := fresh(t)
			before := issue174ConsumerInventory(t, f.peer)
			c.record, c.readonlyAt = true, index+1
			err := call(t, f, v)
			c.record = false
			var coded interface{ Code() int }
			if err == nil || c.hits != 1 || !errors.As(c.nativeError, &coded) || coded.Code() != 8 || len(c.writes) != index+1 || c.writes[index].query != write.query || v.calls != 1 {
				t.Fatal("prune missed real READONLY or repeated its observation", err, c.nativeError, v.calls)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
	t.Run("verifier-refusal", func(t *testing.T) {
		f, _, v := fresh(t)
		before := issue174ConsumerInventory(t, f.peer)
		v.err = errIssue174MatrixRead
		if err := call(t, f, v); !errors.Is(err, v.err) || v.calls != 1 {
			t.Fatal("prune lost verifier refusal", err, v.calls)
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
	t.Run("lost-commit", func(t *testing.T) {
		f, c, v := fresh(t)
		c.record, c.armOnWrite = true, true
		err := call(t, f, v)
		c.record = false
		handoffCheck(t, err)
		if c.commits != 1 || !c.lost || v.calls != 1 || !reflect.DeepEqual(c.writes, writes) {
			t.Fatal("lost reply repeated business work or verifier", c.commits, v.calls)
		}
		if !reflect.DeepEqual(issue174ConsumerInventory(t, f.peer), committed) {
			t.Fatal("lost reply changed final durable prune history")
		}
		assertSaved(t, f, before)
		// Each actual post-commit read must refuse uncertainty without replay.
		for index, read := range c.reads {
			if index < len(reads) {
				continue
			}
			t.Run(fmt.Sprintf("settlement_%03d", index+1), func(t *testing.T) {
				f, c, v := fresh(t)
				c.record, c.armOnWrite, c.failAt = true, true, index+1
				err := call(t, f, v)
				c.record = false
				if err == nil || c.hits != 1 || c.commits != 1 || v.calls != 1 || len(c.reads) < index+1 || c.reads[index] != read || !reflect.DeepEqual(c.writes, writes) {
					t.Fatal("unreadable settlement hid uncertainty or replayed prune", err, c.hits, c.commits, v.calls)
				}
				if !reflect.DeepEqual(issue174ConsumerInventory(t, f.peer), committed) {
					t.Fatal("settlement refusal altered actual committed prune")
				}
				assertSaved(t, f, before)
			})
		}
	})
	// Corrupt returned metadata on existing real rows only; these are consumer
	// refusals, not synthetic retirement histories or verifier success.
	for _, tc := range []struct {
		name, prefix string
		fields       map[int]driver.Value
	}{
		{"session-mismatch", "SELECT count(*) FROM prepare_liquibase_sessions WHERE", map[int]driver.Value{0: int64(0)}},
		{"slot-mismatch", "SELECT slot.slot_no,slot.prior_retirement_ref", map[int]driver.Value{0: int64(9)}},
		{"slot-conversion", "SELECT slot.slot_no,slot.prior_retirement_ref", map[int]driver.Value{0: "not-a-slot"}},
		{"prior-manifest", "SELECT r.job_id,r.task_id,r.attempt_no,old.invocation_ref,old.completion_digest", map[int]driver.Value{4: "invalid"}},
		{"unpaired-receipt", "SELECT r.job_id,r.task_id,r.attempt_no,old.invocation_ref,old.completion_digest", map[int]driver.Value{5: mainPathJournalUTC}},
		{"same-slot", "SELECT r.job_id,r.task_id,r.attempt_no,old.invocation_ref,old.completion_digest", map[int]driver.Value{7: int64(next.CaptureSlot)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c, _ := fresh(t)
			before := issue174ConsumerInventory(t, f.peer)
			observed, o := issue174ObserveFields(t, f, c.native, tc.prefix, tc.fields)
			got, err := observed.ReadLiquibaseCapturePrunePlan(t.Context(), session, next)
			if err == nil || got != nil || o.hits != 1 || o.badShape {
				t.Fatal("inconsistent prune metadata granted authority", err, o.hits)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
	t.Run("missing-verifier", func(t *testing.T) {
		f, _, _ := fresh(t)
		before := issue174ConsumerInventory(t, f.peer)
		if err := f.q.ConfirmLiquibaseCapturePruned(t.Context(), session, next, nil, mainPathJournalUTC); err == nil {
			t.Fatal("unconfirmed prune accepted absent proof")
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
	t.Run("invalid-time", func(t *testing.T) {
		f, _, v := fresh(t)
		before := issue174ConsumerInventory(t, f.peer)
		if err := f.q.ConfirmLiquibaseCapturePruned(t.Context(), session, next, v, "invalid"); err == nil || v.calls != 0 {
			t.Fatal("invalid time reached physical observation", err, v.calls)
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
	t.Run("owner-change-after-observation", func(t *testing.T) {
		f, c, v := fresh(t)
		before := issue174ConsumerInventory(t, f.peer)
		q, o := issue174ObserveFields(t, f, c.native, "", map[int]driver.Value{4: pgDigest("b")})
		verifier := &issue174PruneAfterProbe{mainPathPruneProbe: v, after: func() { o.prefix = "SELECT r.job_id,r.task_id,r.attempt_no,old.invocation_ref,old.completion_digest" }}
		err := q.ConfirmLiquibaseCapturePruned(t.Context(), session, next, verifier, mainPathJournalUTC)
		if err == nil || v.calls != 1 || o.hits != 1 || o.badShape {
			t.Fatal("prune trusted changed plan after observation", err, v.calls, o.hits)
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
	for _, tc := range []struct {
		name   string
		fields map[int]driver.Value
	}{
		{"invalid-time", map[int]driver.Value{5: "invalid"}},
		{"unsupported-absence", map[int]driver.Value{6: "not-an-absence-proof"}},
		{"still-owned-slot", map[int]driver.Value{7: int64(next.CaptureSlot)}},
	} {
		t.Run("verified/"+tc.name, func(t *testing.T) {
			f, c, v := fresh(t)
			handoffCheck(t, call(t, f, v))
			before := issue174ConsumerInventory(t, f.peer)
			q, o := issue174ObserveFields(t, f, c.native, "SELECT r.job_id,r.task_id,r.attempt_no,old.invocation_ref,old.completion_digest", tc.fields)
			got, err := q.ReadLiquibaseCapturePrunePlan(t.Context(), session, next)
			if err == nil || got != nil || o.hits != 1 || o.badShape {
				t.Fatal("malformed saved prune receipt granted authority", err, o.hits)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
	t.Run("first-invocation", func(t *testing.T) {
		db, q, s, execution := mainPathSessionJournal(t)
		i, err := q.PlanLiquibaseSessionInvocation(t.Context(), s, "execute", execution, mainPathInvocationPlan("prune-first-only"))
		handoffCheck(t, err)
		before := issue174ConsumerInventory(t, db)
		plan, err := q.ReadLiquibaseCapturePrunePlan(t.Context(), s, i)
		handoffCheck(t, err)
		if plan != nil {
			t.Fatal("first invocation invented a predecessor")
		}
		if err := q.ConfirmLiquibaseCapturePruned(t.Context(), s, i, nil, mainPathJournalUTC); err == nil {
			t.Fatal("first invocation invented a retirement confirmation")
		}
		issue174ConsumerUnchanged(t, db, before)
	})

}
