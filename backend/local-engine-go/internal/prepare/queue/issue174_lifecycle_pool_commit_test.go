// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J01/J02/P02/T02: current normal writers must distinguish an unavailable real
// pool from a native COMMIT whose response was lost. This supplements the
// read/statement matrices; every effect and inventory comes from actual SQLite.
type issue174CurrentCut struct {
	f                                  *issue174FailureFixture
	connector                          *issue174MatrixConnector
	call                               func() (any, error)
	check                              func(any, map[string]string)
	probes                             func() int
	clockEvidence, informativeEvidence bool
}
type issue174CurrentFactory func(*testing.T) *issue174CurrentCut

func issue174QualifyCurrentPoolCommit(t *testing.T, factory issue174CurrentFactory) {
	t.Helper()
	control := factory(t)
	before := issue174ConsumerInventory(t, control.f.peer)
	control.connector.record = true
	expected, err := control.call()
	control.connector.record = false
	handoffCheck(t, err)
	control.check(expected, before)
	committed := issue174ConsumerInventory(t, control.f.peer)
	controlProbes := control.probes()
	writes := append([]issue174MatrixWrite(nil), control.connector.writes...)
	reads := len(control.connector.reads)
	for _, mode := range []string{"closed-pool", "commit-response"} {
		t.Run(mode, func(t *testing.T) {
			c := factory(t)
			before := issue174ConsumerInventory(t, c.f.peer)
			if mode == "closed-pool" {
				handoffCheck(t, c.f.db.Close())
			}
			c.connector.record = true
			c.connector.armOnWrite = mode == "commit-response"
			started := time.Now().UTC()
			got, err := c.call()
			finished := time.Now().UTC()
			c.connector.record = false
			c.connector.armOnWrite = false
			c.connector.armed = false
			zero := got == nil || reflect.ValueOf(got).IsZero()
			if c.f.db.Stats().InUse != 0 || c.probes() > controlProbes {
				t.Fatal("writer leaked a borrower or repeated external observation", c.probes(), controlProbes)
			}
			if mode == "closed-pool" {
				if err == nil || !zero {
					t.Fatal("closed real pool returned partial authority", err)
				}
				issue174ConsumerUnchanged(t, c.f.peer, before)
				return
			}
			// A direct, nontransactional native statement has no COMMIT reply to lose.
			// Do not count this control as a successful commit-error injection.
			if c.connector.commits == 0 {
				if err != nil || !reflect.DeepEqual(got, expected) {
					t.Fatal("nontransactional control changed", err)
				}
				if !reflect.DeepEqual(issue174ConsumerInventory(t, c.f.peer), committed) {
					t.Fatal("nontransactional effect differs from exact control")
				}
				t.Log("native direct statement: no transactional COMMIT reply was injected")
				return
			}
			if c.connector.commits != 1 || !c.connector.lost || !reflect.DeepEqual(c.connector.writes, writes) {
				t.Fatal("lost reply did not follow one native commit or repeated business writes", c.connector.commits)
			}
			issue174CompareCommittedCut(t, c, before, committed, started, finished)
			if err != nil {
				// These APIs deliberately return an informational evidence locator
				// alongside Commit's error. It is not permission to consume proof.
				if !zero && !(c.informativeEvidence && reflect.DeepEqual(got, expected)) {
					t.Fatal("unconfirmed commit returned partial authority", err)
				}
			} else if !reflect.DeepEqual(got, expected) || len(c.connector.reads) <= reads {
				t.Fatal("lost reply was accepted without complete settlement readback", len(c.connector.reads), reads)
			}
		})
	}
}

// Only the three stop observations use a new native time.Now timestamp. Every
// existing row and every other field stays exact; new timestamps must lie in
// the actual call interval. Existing control checks independently verify hashes.
func issue174CompareCommittedCut(t *testing.T, c *issue174CurrentCut, before, expected map[string]string, started, finished time.Time) {
	t.Helper()
	actual := issue174ConsumerInventory(t, c.f.peer)
	for table, want := range expected {
		if actual[table] == want {
			continue
		}
		if !c.clockEvidence || table != "prepare_attempt_evidence" {
			t.Fatal("lost reply changed committed history", table)
		}
		old := c.f.namedRows(t, table, before[table])
		gotRows := c.f.namedRows(t, table, actual[table])
		wantRows := c.f.namedRows(t, table, want)
		if len(gotRows) != len(wantRows) {
			t.Fatal("commit changed evidence count")
		}
		for index, row := range gotRows {
			if row["evidence_id"] != wantRows[index]["evidence_id"] {
				t.Fatal("commit changed evidence identity")
			}
			existed := false
			for _, prior := range old {
				if prior["evidence_id"] == row["evidence_id"] {
					existed = true
					if !reflect.DeepEqual(prior, row) {
						t.Fatal("commit rewrote existing immutable evidence")
					}
					break
				}
			}
			if !existed {
				stamp, err := time.Parse(time.RFC3339Nano, fmt.Sprint(row["observed_at"]))
				if err != nil || stamp.Before(started) || stamp.After(finished) {
					t.Fatal("fresh stop observation lost its actual UTC call time", err)
				}
				row["observed_at"] = wantRows[index]["observed_at"]
			}
			if !reflect.DeepEqual(row, wantRows[index]) {
				t.Fatal("commit changed evidence beyond its fresh native time")
			}
		}
	}
}

func TestIssue174CurrentLifecyclePoolAndCommit(t *testing.T) {
	actions := append(append([]string(nil), issue174LifecycleMain...), issue174LifecycleStop...)
	for _, action := range actions {
		t.Run("session/"+action, func(t *testing.T) {
			seed := newIssue174LifecycleSeed(t, action)
			issue174QualifyCurrentPoolCommit(t, func(t *testing.T) *issue174CurrentCut {
				f, c := seed.copy(t)
				probes := 0
				c.probes = func() int { return probes }
				return &issue174CurrentCut{f: f, connector: &c.issue174MatrixConnector, probes: c.probes,
					clockEvidence:       action == "stop-request" || action == "stop-ack" || action == "stopped",
					informativeEvidence: action == "complete-child" || action == "db-stop",
					call:                func() (any, error) { return seed.call(t, f, &probes) },
					check: func(got any, before map[string]string) {
						seed.assertControl(t, f, got.(issue174LifecycleResult), before)
					}}
			})
		})
	}
	for _, style := range []string{"retained", "plan", "explain"} {
		for _, action := range issue174PlanningLifecycleSteps(style) {
			t.Run("planning/"+style+"/"+action, func(t *testing.T) {
				seed := newIssue174PlanningLifecycleSeed(t, style, action)
				issue174QualifyCurrentPoolCommit(t, func(t *testing.T) *issue174CurrentCut {
					p, f, c := seed.copy(t)
					return &issue174CurrentCut{f: f, connector: &c.issue174MatrixConnector, probes: func() int { return p.observationCalls },
						call: func() (any, error) { return seed.call(t, p) },
						check: func(got any, before map[string]string) {
							seed.assertControl(t, p, f, got.(issue174PlanningLifecycleResult), before)
						}}
				})
			})
		}
	}
	for _, action := range []string{"admit", "embedded", "mounted", "step", "step-repeat"} {
		t.Run("binding/"+action, func(t *testing.T) {
			seed := newIssue174BindingSeed(t, action)
			issue174QualifyCurrentPoolCommit(t, func(t *testing.T) *issue174CurrentCut {
				f, c := seed.issue174MatrixSeed.copy(t)
				return &issue174CurrentCut{f: f, connector: c, probes: func() int { return 0 }, call: func() (any, error) { return nil, seed.call(t, f) }, check: func(_ any, before map[string]string) { seed.assertControl(t, f, before) }}
			})
		})
	}
	for _, action := range issue174PlanningLaunchActions {
		t.Run("launch/"+action, func(t *testing.T) {
			seed := newIssue174PlanningLaunchSeed(t, "image", action)
			issue174QualifyCurrentPoolCommit(t, func(t *testing.T) *issue174CurrentCut {
				f, c := seed.issue174MatrixSeed.copy(t)
				return &issue174CurrentCut{f: f, connector: c, probes: func() int { return 0 }, call: func() (any, error) { return seed.call(t, f) }, check: func(got any, before map[string]string) { seed.assertControl(t, f, got.(queue.AttemptRecord), before) }}
			})
		})
	}
	for _, action := range issue174CancelLifecycleActions {
		t.Run("cancellation/"+action, func(t *testing.T) {
			seed := newIssue174CancelLifecycle(t, action)
			issue174QualifyCurrentPoolCommit(t, func(t *testing.T) *issue174CurrentCut {
				f, c := seed.copy(t)
				return &issue174CurrentCut{f: f, connector: &c.issue174MatrixConnector, probes: func() int {
					if c.probes != nil {
						return c.probes()
					}
					return 0
				}, call: func() (any, error) { return nil, seed.call(t, f, c) }, check: func(_ any, before map[string]string) { seed.assertControl(t, f, before) }}
			})
		})
	}
}
