package queue_test

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// RF01–RF03 use the existing T02 transparent SQLite fault machinery. The seed
// is explicitly constructed consumer state, unlike normal-history T02 seeds.
// No verifier or native operation participates in this metadata-only writer.
func issue174ConsumerSeed(t *testing.T, reason string) *issue174MatrixSeed {
	t.Helper()
	f := newIssue174Consumer(t, reason)
	file := filepath.Join(t.TempDir(), "constructed-consumer.db")
	_, err := f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: f.issue174FailureFixture, snapshot: file}
}

func TestIssue174ConsumerTransactionAuthority(t *testing.T) {
	for _, reason := range []string{"cache_selected", "proven_nonstart", "unknown_discard"} {
		t.Run(reason, func(t *testing.T) {
			seed := issue174ConsumerSeed(t, reason)
			positive, control := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			control.record = true
			handoffCheck(t, positive.q.SaveLiquibaseSessionFailureDisposal(t.Context(), positive.intent, positive.session, issue174Later))
			control.record = false
			(&issue174ConsumerFixture{issue174FailureFixture: positive}).assertSaved(t, before)
			reads := append([]issue174MatrixRead(nil), control.reads...)
			if len(reads) < 4 {
				t.Fatal("consumer did not reach authority reads")
			}
			for index, read := range reads {
				for _, mode := range []string{"query", "stream"} {
					t.Run(fmt.Sprintf("read_%03d/%s", index+1, mode), func(t *testing.T) {
						f, c := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						c.record, c.failAt, c.stream = true, index+1, mode == "stream"
						err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
						c.record = false
						if err == nil || c.hits != 1 || len(c.reads) < index+1 || c.reads[index] != read {
							t.Fatal("unreadable consumer authority succeeded or missed reached read", err, c.hits)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					})
				}
			}
			for index, write := range control.writes {
				if write.affected == 0 {
					continue
				}
				t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
					f, c := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					c.record, c.abortAt = true, index+1
					err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
					c.record = false
					if err == nil || c.hits != 1 || len(c.writes) != index+1 || c.writes[index].query != write.query {
						t.Fatal("statement refusal missed its positive boundary or advanced", err, c.hits)
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
			for _, field := range []string{"job", "session", "clone", "generation", "execution", "runner", "planned_runner", "protected_config", "helper", "cursor", "intent"} {
				t.Run("identity/"+field, func(t *testing.T) {
					f, _ := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					s, intent := f.session, f.intent
					switch field {
					case "job":
						s.JobID = "foreign"
					case "session":
						s.SessionID = "foreign"
					case "clone":
						s.CloneID = "foreign"
					case "generation":
						s.WorkerGeneration++
					case "execution":
						s.ExecutionFingerprint = pgDigest("b")
					case "runner":
						s.RunnerID = strings.Repeat("b", 64)
					case "planned_runner":
						s.PlannedRunnerName += "-foreign"
					case "protected_config":
						s.ProtectedConfigRef += "-foreign"
					case "helper":
						s.CaptureHelperDigest = pgDigest("b")
					case "cursor":
						s.CursorPosition++
					case "intent":
						intent.Digest = pgDigest("b")
					}
					if err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), intent, s, issue174Later); err == nil {
						t.Fatal("foreign identity gained consumer disposal authority")
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}

func TestIssue174ConsumerSettlement(t *testing.T) {
	for _, reason := range []string{"cache_selected", "proven_nonstart", "unknown_discard"} {
		t.Run(reason, func(t *testing.T) {
			seed := issue174ConsumerSeed(t, reason)
			for _, fault := range []string{"valid", "busy", "lost-reply", "unreadable", "contradictory"} {
				t.Run(fault, func(t *testing.T) {
					f, c := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					var held *sql.Tx
					if fault == "busy" {
						var err error
						held, err = f.peer.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
						handoffCheck(t, err)
						defer held.Rollback()
						var n int
						handoffCheck(t, held.QueryRow("SELECT count(*) FROM prepare_jobs").Scan(&n))
					} else if fault != "valid" {
						c.armOnWrite = true
						if fault == "unreadable" {
							c.field = "unavailable"
						}
						if fault == "contradictory" {
							c.field = "authority_ref"
						}
					}
					c.record = true
					err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
					c.record = false
					if held != nil {
						handoffCheck(t, held.Rollback())
						var coded interface{ Code() int }
						if !errors.As(err, &coded) || coded.Code() != 5 {
							t.Fatal("not actual COMMIT BUSY", err)
						}
						issue174ConsumerUnchanged(t, f.peer, before)
						return
					}
					if fault != "valid" && c.commits != 1 {
						t.Fatal("did not lose one real commit response", c.commits, err)
					}
					if fault == "valid" || fault == "lost-reply" {
						handoffCheck(t, err)
					} else if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || c.handoffReplyConnector.reads == 0 {
						t.Fatal("unverified consumer settlement gained authority", err)
					}
					c.field = ""
					(&issue174ConsumerFixture{issue174FailureFixture: f}).assertSaved(t, before)
					after := issue174ConsumerInventory(t, f.peer)
					handoffCheck(t, f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later))
					issue174ConsumerUnchanged(t, f.peer, after)
				})
			}
		})
	}
}

// Refuse every actually reached readback query/stream after a real successful
// COMMIT whose response was lost. The independent peer must retain the complete
// committed result, while the caller receives indeterminacy and no new authority.
func TestIssue174ConsumerLostReplyReadback(t *testing.T) {
	for _, reason := range []string{"cache_selected", "proven_nonstart", "unknown_discard"} {
		t.Run(reason, func(t *testing.T) {
			seed := issue174ConsumerSeed(t, reason)
			normal, normalControl := seed.copy(t)
			normalBefore := issue174ConsumerInventory(t, normal.peer)
			normalControl.record = true
			handoffCheck(t, normal.q.SaveLiquibaseSessionFailureDisposal(t.Context(), normal.intent, normal.session, issue174Later))
			normalControl.record = false
			(&issue174ConsumerFixture{issue174FailureFixture: normal}).assertSaved(t, normalBefore)
			positive, control := seed.copy(t)
			before := issue174ConsumerInventory(t, positive.peer)
			control.record, control.armOnWrite = true, true
			handoffCheck(t, positive.q.SaveLiquibaseSessionFailureDisposal(t.Context(), positive.intent, positive.session, issue174Later))
			control.record = false
			(&issue174ConsumerFixture{issue174FailureFixture: positive}).assertSaved(t, before)
			if control.commits != 1 || len(control.reads) <= len(normalControl.reads) {
				t.Fatal("positive control did not reconcile a lost real commit reply")
			}
			for index := len(normalControl.reads); index < len(control.reads); index++ {
				read := control.reads[index]
				for _, mode := range []string{"query", "stream"} {
					t.Run(fmt.Sprintf("readback_%03d/%s", index+1, mode), func(t *testing.T) {
						f, c := seed.copy(t)
						before := issue174ConsumerInventory(t, f.peer)
						c.record, c.armOnWrite, c.failAt, c.stream = true, true, index+1, mode == "stream"
						err := f.q.SaveLiquibaseSessionFailureDisposal(t.Context(), f.intent, f.session, issue174Later)
						c.record = false
						if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || c.commits != 1 || c.hits != 1 || len(c.reads) < index+1 || c.reads[index] != read {
							t.Fatal("unverified readback lost uncertainty or missed exact read", err, c.commits, c.hits)
						}
						(&issue174ConsumerFixture{issue174FailureFixture: f}).assertSaved(t, before)
					})
				}
			}
		})
	}
}
