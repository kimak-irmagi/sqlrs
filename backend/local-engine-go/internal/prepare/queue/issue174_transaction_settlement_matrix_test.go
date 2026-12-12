// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T02/J02: real COMMIT BUSY rolls back; a lost response after actual Commit
// succeeds only after exact readback. Unavailable or contradictory readback
// preserves indeterminacy, never a false rollback or a repeated external probe.
func TestIssue174TransactionSettlementMatrix(t *testing.T) {
	for _, kind := range []string{"failure", "published-failure", "plan", "explain"} {
		phases := []string{"confirm", "commit"}
		if kind == "plan" || kind == "explain" {
			phases = append([]string{"begin"}, phases...)
		}
		for _, phase := range phases {
			for _, fault := range []string{"busy", "lost-reply", "unreadable", "contradictory"} {
				t.Run(kind+"/"+phase+"/"+fault, func(t *testing.T) {
					seed := newIssue174MatrixSeed(t, kind, phase)
					// First qualify the same writer on an independent positive copy.
					positive, control := seed.copy(t)
					before := mainPathJournalRows(t, positive.peer)
					control.record = true
					handoffCheck(t, seed.call(t, positive, control))
					control.record = false
					seed.assertControl(t, positive, before)
					wantProbes := control.probes()
					f, c := seed.copy(t)
					before = mainPathJournalRows(t, f.peer)
					var held *sql.Tx
					if fault == "busy" {
						var err error
						held, err = f.peer.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
						handoffCheck(t, err)
						defer held.Rollback()
						var count int
						handoffCheck(t, held.QueryRow("SELECT count(*) FROM prepare_jobs").Scan(&count))
					} else {
						c.armOnWrite = true
						if fault == "unreadable" {
							c.field = "unavailable"
						}
						if fault == "contradictory" {
							c.field = "outcome_digest"
						}
					}
					c.record = true
					err := seed.call(t, f, c)
					c.record = false
					if held != nil {
						handoffCheck(t, held.Rollback())
					}
					if c.probes() != wantProbes {
						t.Fatal("settlement repeated or lost external observation", c.probes(), wantProbes)
					}
					if fault == "busy" {
						var coded interface{ Code() int }
						if !errors.As(err, &coded) || coded.Code() != 5 {
							t.Fatal("not actual SQLite COMMIT BUSY", err)
						}
						f.unchanged(t, before)
						return
					}
					if c.commits != 1 {
						t.Fatal("did not lose one actual commit response", c.commits, err)
					}
					if fault == "lost-reply" {
						handoffCheck(t, err)
					} else if !errors.Is(err, queue.ErrFinalizationIndeterminate) || !errors.Is(err, errHandoffLostReply) || c.handoffReplyConnector.reads == 0 {
						t.Fatal("unverified settlement gained authority", err, c.handoffReplyConnector.reads)
					}
					// Independent native connection sees the real committed outcome;
					// disable only the reply observer for subsequent oracle reads.
					c.field = ""
					seed.assertControl(t, f, before)
				})
			}
		}
	}
}
