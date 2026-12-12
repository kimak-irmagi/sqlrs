// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T01/T02: the deliberate job-wide failure choice precedes cleanup. Exercise
// this writer itself, including repeat and actual committed lost-reply readback;
// a later disposal matrix starts after selection and cannot cover these cuts.
func TestIssue174FailureSelectionReachedRefusals(t *testing.T) {
	lifecycle := newIssue174LifecycleSeed(t, "complete-child")
	storage := *lifecycle.issue174MatrixSeed
	base := &storage
	job := base.f.session.JobID
	_, prerequisiteErr := base.f.q.CompleteLiquibaseSessionInvocation(t.Context(), base.f.session, base.f.invocation, queue.LiquibaseInvocationCompletion{ExitCode: 7, ManifestDigest: pgDigest("e"), ManifestBytes: 500}, mainPathJournalUTC)
	handoffCheck(t, prerequisiteErr)
	base.snapshot = filepath.Join(t.TempDir(), "known-failure-prerequisite.db")
	_, prerequisiteErr = base.f.db.ExecContext(t.Context(), "VACUUM INTO ?", base.snapshot)
	handoffCheck(t, prerequisiteErr)
	call := func(f *issue174FailureFixture) (queue.FinalizationSnapshot, error) {
		return f.q.SelectLiquibaseJobFailure(t.Context(), job, handoffFailure(), issue174Later)
	}
	assertSaved := func(t *testing.T, f *issue174FailureFixture, before map[string]string) {
		t.Helper()
		after := issue174ConsumerInventory(t, f.peer)
		for table, old := range before {
			if table != "prepare_liquibase_job_finalizations" && after[table] != old {
				t.Fatal("failure choice changed unrelated ownership", table)
			}
		}
		got, found, err := f.q.LoadFinalization(t.Context(), job)
		handoffCheck(t, err)
		if !found || got.Outcome.Kind != "failure" || got.CreatedAt != issue174Later || got.Outcome.Problem == nil || got.Outcome.Problem.Code != handoffFailure().Problem.Code {
			t.Fatal("failure choice lost its original immutable outcome")
		}
	}
	// Qualify the normal current producer before its effectful refusal matrix.
	control, ordinary := issue174ZeroRowCopy(t, base)
	before := issue174ConsumerInventory(t, control.peer)
	ordinary.record = true
	selected, err := call(control)
	ordinary.record = false
	handoffCheck(t, err)
	assertSaved(t, control, before)
	repeated := *base
	repeated.snapshot = filepath.Join(t.TempDir(), "selected-failure.db")
	_, err = control.db.ExecContext(t.Context(), "VACUUM INTO ?", repeated.snapshot)
	handoffCheck(t, err)
	for _, mode := range []string{"fresh", "repeat", "lost-reply"} {
		t.Run(mode, func(t *testing.T) {
			seed := base
			if mode == "repeat" {
				seed = &repeated
			}
			f, c := issue174ZeroRowCopy(t, seed)
			before := issue174ConsumerInventory(t, f.peer)
			c.record = true
			c.armOnWrite = mode == "lost-reply"
			got, err := call(f)
			c.record = false
			handoffCheck(t, err)
			if !reflect.DeepEqual(got, selected) {
				t.Fatal("repeat/settlement changed selected outcome")
			}
			if mode == "repeat" {
				issue174ConsumerUnchanged(t, f.peer, before)
			} else {
				assertSaved(t, f, before)
			}
			if mode == "lost-reply" && c.commits != 1 {
				t.Fatal("lost-reply control missed actual COMMIT")
			}
			for index, read := range c.reads {
				if mode == "lost-reply" && index < len(ordinary.reads) {
					continue
				}
				for _, stream := range []bool{false, true} {
					t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
						f, refused := issue174ZeroRowCopy(t, seed)
						before := issue174ConsumerInventory(t, f.peer)
						refused.record, refused.failAt, refused.stream = true, index+1, stream
						refused.armOnWrite = mode == "lost-reply"
						got, err := call(f)
						refused.record = false
						if err == nil || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) || refused.hits != 1 || len(refused.reads) != index+1 || refused.reads[index] != read {
							t.Fatal("unreadable failure choice returned authority", err, refused.hits)
						}
						if mode == "lost-reply" {
							assertSaved(t, f, before)
							if refused.commits != 1 {
								t.Fatal("settlement repeated COMMIT")
							}
						} else {
							issue174ConsumerUnchanged(t, f.peer, before)
						}
					})
				}
			}
			if mode != "fresh" {
				return
			}
			for index, write := range c.writes {
				t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
					f, refused := issue174ZeroRowCopy(t, seed)
					before := issue174ConsumerInventory(t, f.peer)
					refused.record, refused.readonlyAt = true, index+1
					got, err := call(f)
					refused.record = false
					if err == nil || !reflect.DeepEqual(got, queue.FinalizationSnapshot{}) || refused.hits != 1 || refused.nativeError == nil || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
						t.Fatal("failure selection write refusal gained partial authority", err)
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}
