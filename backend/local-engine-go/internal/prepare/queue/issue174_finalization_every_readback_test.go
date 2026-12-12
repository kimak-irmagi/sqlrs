// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T02: a committed lost reply is accepted only after EVERY required settlement
// read finishes. Refusing any one read must preserve the real committed state,
// the original COMMIT error and indeterminacy, without repeating native probes.
// Complete same-history controls precede faults; no successful row is invented.
type issue174ReadbackCase struct {
	f        *issue174FailureFixture
	c        *issue174MatrixConnector
	call     func() error
	validate func(map[string]string)
}

func issue174QualifyFinalizationReadbacks(t *testing.T, copyCase func() issue174ReadbackCase) {
	t.Helper()
	control := copyCase()
	before := mainPathJournalRows(t, control.f.peer)
	control.c.record = true
	handoffCheck(t, control.call())
	control.c.record = false
	control.validate(before)
	ordinaryReads := len(control.c.reads)
	committed := issue174ConsumerInventory(t, control.f.peer)
	probes := control.c.probes()
	effectful := false
	for _, write := range control.c.writes {
		effectful = effectful || write.affected > 0
	}
	if !effectful {
		t.Fatal("settlement case lacks an effectful native control")
	}
	lost := copyCase()
	lost.c.record, lost.c.armOnWrite = true, true
	handoffCheck(t, lost.call())
	lost.c.record = false
	if lost.c.commits != 1 || !lost.c.lost || len(lost.c.reads) <= ordinaryReads || lost.c.probes() != probes || !reflect.DeepEqual(committed, issue174ConsumerInventory(t, lost.f.peer)) {
		t.Fatal("lost reply was accepted without complete native committed readback")
	}
	reads := append([]issue174MatrixRead(nil), lost.c.reads...)
	for index := ordinaryReads; index < len(reads); index++ {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("readback_%03d/stream_%t", index-ordinaryReads+1, stream), func(t *testing.T) {
				cut := copyCase()
				cut.c.record, cut.c.armOnWrite, cut.c.failAt, cut.c.stream = true, true, index+1, stream
				err := cut.call()
				cut.c.record = false
				if !errors.Is(err, errHandoffLostReply) || !errors.Is(err, queue.ErrFinalizationIndeterminate) || cut.c.commits != 1 || !cut.c.lost || cut.c.hits != 1 || len(cut.c.reads) < index+1 || cut.c.reads[index] != reads[index] || cut.c.probes() != probes || cut.f.db.Stats().InUse != 0 {
					t.Fatal("unreadable settlement granted authority, repeated a probe or lost its cause", err)
				}
				if !reflect.DeepEqual(committed, issue174ConsumerInventory(t, cut.f.peer)) {
					t.Fatal("settlement uncertainty changed the independently committed inventory")
				}
			})
		}
	}
}

func issue174FinalizationReadbackCopy(t *testing.T, seed *issue174MatrixSeed) issue174ReadbackCase {
	t.Helper()
	f, c := seed.copy(t)
	return issue174ReadbackCase{f: f, c: c, call: func() error { return seed.call(t, f, c) },
		validate: func(before map[string]string) { seed.assertControl(t, f, before) }}
}

func TestIssue174FinalizationEverySettlementRead(t *testing.T) {
	for _, kind := range []string{"failure", "published-failure", "plan", "explain", "cancelled"} {
		phases := []string{"save", "database", "capture", "logical", "confirm", "commit"}
		if kind == "published-failure" {
			// Its immutable final_published disposal is already saved: that repeat
			// is read-only and is covered by the original authority tests.
			phases = []string{"database", "capture", "logical", "confirm", "commit"}
		}
		if kind == "plan" || kind == "explain" || kind == "cancelled" {
			phases = []string{"begin", "confirm", "commit"}
		}
		for _, phase := range phases {
			t.Run(kind+"/"+phase, func(t *testing.T) {
				var seed *issue174MatrixSeed
				if kind == "cancelled" {
					seed = newIssue174MatrixCancelled(t, phase)
				} else {
					seed = newIssue174MatrixSeed(t, kind, phase)
				}
				issue174QualifyFinalizationReadbacks(t, func() issue174ReadbackCase {
					return issue174FinalizationReadbackCopy(t, seed)
				})
			})
		}
	}
	for _, kind := range []string{"failure", "cancelled"} {
		t.Run("late-"+kind+"/begin", func(t *testing.T) {
			seed := issue174LateFinalizationSeed(t, kind)
			issue174QualifyFinalizationReadbacks(t, func() issue174ReadbackCase {
				return issue174FinalizationReadbackCopy(t, seed)
			})
		})
	}
	for _, phase := range []string{"publish", "confirm", "commit"} {
		t.Run("prepare-success/"+phase, func(t *testing.T) {
			seed := newIssue174SuccessFinalizationSeed(t, phase)
			issue174QualifyFinalizationReadbacks(t, func() issue174ReadbackCase {
				f, c := seed.copy(t)
				return issue174ReadbackCase{f: f, c: &c.issue174MatrixConnector,
					call: func() error {
						got, err := seed.call(t, f, c)
						if err != nil && !reflect.ValueOf(got).IsZero() {
							t.Fatal("uncertain successful finalization returned partial authority")
						}
						if err == nil {
							seed.assertReturned(t, f, got)
						}
						return err
					}, validate: func(before map[string]string) { seed.assertControl(t, f, before) }}
			})
		})
	}
}
