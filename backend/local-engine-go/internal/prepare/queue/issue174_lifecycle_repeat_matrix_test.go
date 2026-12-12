// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J02/P02: re-enter the committed metadata branch with the original immutable
// request. This verifies original evidence/time retention, not SQL replay or
// permission to retry a native command. Controls precede every refusal matrix.
var issue174SessionRepeatActions = []string{"transfer", "create", "attach", "request-start", "running", "ready", "request-exec", "complete-child", "publish", "stop-request", "stop-ack", "stopped"}

func issue174RepeatedSessionSeed(t *testing.T, action string) (*issue174LifecycleSeed, issue174LifecycleResult) {
	t.Helper()
	seed := newIssue174LifecycleSeed(t, action)
	f, _ := seed.copy(t)
	before := issue174ConsumerInventory(t, f.peer)
	probes := 0
	first, err := seed.call(t, f, &probes)
	handoffCheck(t, err)
	seed.assertControl(t, f, first, before)
	file := filepath.Join(t.TempDir(), "committed-session.db")
	_, err = f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	copy := *seed
	storage := *seed.issue174MatrixSeed
	storage.snapshot = file
	copy.issue174MatrixSeed = &storage
	return &copy, first
}

func TestIssue174SessionLifecycleCommittedRepeat(t *testing.T) {
	for _, action := range issue174SessionRepeatActions {
		t.Run(action, func(t *testing.T) {
			seed, first := issue174RepeatedSessionSeed(t, action)
			f, c := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			probes := 0
			c.probes = func() int { return probes }
			c.record = true
			got, err := seed.call(t, f, &probes)
			c.record = false
			if action == "request-exec" {
				if !errors.Is(err, queue.ErrCommonAttempt) || !reflect.DeepEqual(got, issue174LifecycleResult{}) || len(c.writes) != 0 {
					t.Fatal("repeated start request granted new permission or changed intent", err)
				}
				issue174ConsumerUnchanged(t, f.peer, before)
				return
			}
			handoffCheck(t, err)
			if !reflect.DeepEqual(got, first) {
				t.Fatal("repeat changed original session proof or first observation time")
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			for index, read := range c.reads {
				for _, mode := range []string{"query", "stream"} {
					t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
						f, refused := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						probes := 0
						refused.probes = func() int { return probes }
						refused.record, refused.failAt, refused.stream = true, index+1, mode == "stream"
						partial, err := seed.call(t, f, &probes)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || !reflect.DeepEqual(partial, issue174LifecycleResult{}) {
							t.Fatal("unreadable repeated session proof gained authority", err, refused.hits)
						}
						if probes != read.probes {
							t.Fatal("repeated proof refusal repeated its readiness observation")
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					})
				}
			}
			for index, write := range c.writes {
				t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
					f, refused := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					probes := 0
					refused.record, refused.readonlyAt = true, index+1
					partial, err := seed.call(t, f, &probes)
					refused.record = false
					var coded interface{ Code() int }
					if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query || !reflect.DeepEqual(partial, issue174LifecycleResult{}) {
						t.Fatal("repeated session READONLY did not refuse atomically", err, refused.nativeError)
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}

func issue174RepeatedPlanningSeed(t *testing.T, style, action string) (*issue174PlanningLifecycleSeed, issue174PlanningLifecycleResult) {
	t.Helper()
	seed := newIssue174PlanningLifecycleSeed(t, style, action)
	p, f, _ := seed.copy(t)
	before := issue174ConsumerInventory(t, f.peer)
	first, err := seed.call(t, p)
	handoffCheck(t, err)
	seed.assertControl(t, p, f, first, before)
	file := filepath.Join(t.TempDir(), "committed-planning.db")
	_, err = f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	copy := *seed
	storage := *seed.issue174MatrixSeed
	storage.snapshot = file
	copy.issue174MatrixSeed = &storage
	return &copy, first
}

// Retention records a fresh observation before ownership completion. Preserve
// all old evidence byte-for-byte and allow exactly one new fact, not a new owner.
func issue174AssertFreshRetentionObservation(t *testing.T, p *planningDBFixture, f *issue174FailureFixture, first, got issue174PlanningLifecycleResult, before map[string]string) {
	t.Helper()
	if got.Evidence <= first.Evidence || got.Canonical != "" || got.Digest != "" || p.observationCalls != 1 {
		t.Fatal("retention did not record exactly one fresh checked observation")
	}
	after := issue174ConsumerInventory(t, f.peer)
	for table, raw := range before {
		if table != "prepare_attempt_evidence" && table != "sqlite_sequence" && after[table] != raw {
			t.Fatal("fresh observation changed existing ownership/history", table)
		}
	}
	oldRows := f.namedRows(t, "prepare_attempt_evidence", before["prepare_attempt_evidence"])
	newRows := f.namedRows(t, "prepare_attempt_evidence", after["prepare_attempt_evidence"])
	if len(newRows) != len(oldRows)+1 {
		t.Fatal("retention did not append exactly one observation")
	}
	var original map[string]any
	for _, row := range oldRows {
		if row["evidence_id"] == float64(first.Evidence) {
			original = row
		}
		preserved := false
		for _, current := range newRows {
			if reflect.DeepEqual(row, current) {
				preserved = true
			}
		}
		if !preserved {
			t.Fatal("fresh observation rewrote old evidence")
		}
	}
	if original == nil || original["kind"] != "planning_db_retained" {
		t.Fatal("missing original attempt-scoped retention fact")
	}
	want := make(map[string]any, len(original))
	for key, value := range original {
		want[key] = value
	}
	want["evidence_id"] = float64(got.Evidence)
	found := false
	for _, row := range newRows {
		if row["evidence_id"] == float64(got.Evidence) {
			found = reflect.DeepEqual(row, want)
		}
	}
	if !found {
		t.Fatal("fresh retention observation changed exact scope/facts/checksum/generation/time")
	}
	expectedSequences := map[string]any{}
	for _, row := range f.namedRows(t, "sqlite_sequence", before["sqlite_sequence"]) {
		expectedSequences[row["name"].(string)] = row["seq"]
	}
	expectedSequences["prepare_attempt_evidence"] = float64(got.Evidence)
	actualSequences := map[string]any{}
	for _, row := range f.namedRows(t, "sqlite_sequence", after["sqlite_sequence"]) {
		actualSequences[row["name"].(string)] = row["seq"]
	}
	if !reflect.DeepEqual(actualSequences, expectedSequences) {
		t.Fatal("retention consumed another sequence or lost its new evidence ID")
	}
}

func TestIssue174PlanningLifecycleCommittedRepeat(t *testing.T) {
	for _, style := range []string{"plan", "explain", "retained"} {
		for _, action := range issue174PlanningLifecycleSteps(style) {
			if action == "exit" || action == "quiescent" {
				continue
			} // Observations are not native retry authorization.
			t.Run(style+"/"+action, func(t *testing.T) {
				seed, first := issue174RepeatedPlanningSeed(t, style, action)
				p, f, c := seed.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				c.probes = func() int { return p.observationCalls }
				c.record = true
				got, err := seed.call(t, p)
				c.record = false
				handoffCheck(t, err)
				if action == "retention" {
					issue174AssertFreshRetentionObservation(t, p, f, first, got, before)
				} else if !reflect.DeepEqual(got, first) {
					t.Fatal("repeat changed original planning proof or canonical result")
				}
				if action != "retention" {
					issue174ConsumerUnchanged(t, f.peer, before)
				}
				for index, read := range c.reads {
					for _, mode := range []string{"query", "stream"} {
						t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
							p, f, refused := seed.copy(t)
							before := issue174ConsumerInventory(t, f.peer)
							refused.probes = func() int { return p.observationCalls }
							refused.record, refused.failAt, refused.stream = true, index+1, mode == "stream"
							partial, err := seed.call(t, p)
							refused.record = false
							if err == nil || refused.hits != 1 || len(refused.reads) < index+1 || refused.reads[index] != read || !reflect.DeepEqual(partial, issue174PlanningLifecycleResult{}) {
								t.Fatal("unreadable repeated planning proof gained authority", err, refused.hits)
							}
							if p.observationCalls != read.probes {
								t.Fatal("repeated planning refusal repeated its native observation")
							}
							issue174ConsumerUnchanged(t, f.peer, before)
						})
					}
				}
				for index, write := range c.writes {
					t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
						p, f, refused := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						refused.record, refused.readonlyAt = true, index+1
						partial, err := seed.call(t, p)
						refused.record = false
						var coded interface{ Code() int }
						if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query || !reflect.DeepEqual(partial, issue174PlanningLifecycleResult{}) {
							t.Fatal("repeated planning READONLY did not refuse atomically", err, refused.nativeError)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					})
				}
			})
		}
	}
}
