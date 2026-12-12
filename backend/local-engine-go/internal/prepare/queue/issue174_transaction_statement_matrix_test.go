// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"fmt"
	"testing"
)

// T02/J02: every reached effectful statement of complete writer histories must
// roll back on SQLite ABORT. Positive controls establish both reachability and
// the expected committed inventory before any refusal is attempted.
func TestIssue174TransactionStatementMatrix(t *testing.T) {
	for _, kind := range []string{"failure", "published-failure", "plan", "explain"} {
		phases := []string{"save", "database", "capture", "logical", "confirm", "commit"}
		if kind == "plan" || kind == "explain" {
			phases = []string{"begin", "confirm", "commit"}
		}
		for _, phase := range phases {
			t.Run(kind+"/"+phase, func(t *testing.T) {
				seed := newIssue174MatrixSeed(t, kind, phase)
				f, c := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				c.record = true
				handoffCheck(t, seed.call(t, f, c))
				c.record = false
				seed.assertControl(t, f, before)
				for index, write := range c.writes {
					if write.affected == 0 {
						continue
					} // No SQLite row trigger can fire.
					t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
						f, refused := seed.copy(t)
						before := mainPathJournalRows(t, f.peer)
						refused.record, refused.abortAt = true, index+1
						err := seed.call(t, f, refused)
						refused.record = false
						if err == nil || refused.hits != 1 || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
							t.Fatal("statement ABORT missed its positive boundary or advanced", err, refused.hits, len(refused.writes))
						}
						f.unchanged(t, before)
					})
				}
			})
		}
	}
}
