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

// T02/J02: private retirement after working-instance transfer must preserve
// the live published database and instance. Build every owner with current
// normal writers, then forward real SQLite through the shared fault driver.
// The existing verifier observes component metadata, not native Docker absence.
func issue174TransferredRetirementSeed(t *testing.T) *issue174MatrixSeed {
	t.Helper()
	w := newWorkingHandoffFixture(t)
	w.ready(t)
	intent, err := w.q.PublishWorkingInstanceAndBeginFinalization(t.Context(), w.session, w.entry, w.binding, w.op)
	handoffCheck(t, err)
	f := &issue174FailureFixture{issue174DisposalFixture: issue174PublishedPeer(t, w.db, w.q, w.session), intent: intent}
	file := filepath.Join(t.TempDir(), "transferred-owner.db")
	_, err = f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: f, snapshot: file}
}

func issue174TransferredRetirementCall(t *testing.T, f *issue174FailureFixture, c *issue174MatrixConnector) error {
	t.Helper()
	v := &handoffAbsence{db: f.db, session: f.session, database: f.database}
	c.probes = func() int { return v.calls }
	return f.q.RetireTransferredLiquibaseSession(t.Context(), f.session, v, mainPathJournalUTC)
}

func issue174AssertTransferredRetirement(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	after := issue174ConsumerInventory(t, f.peer)
	allowed := map[string]bool{
		"prepare_liquibase_session_disposals": true, "prepare_liquibase_capture_retirements": true,
		"prepare_liquibase_capture_slots": true, "prepare_liquibase_invocations": true,
		"prepare_clones": true, "prepare_liquibase_sessions": true,
	}
	for table, old := range before {
		if !allowed[table] && after[table] != old {
			t.Fatal("private retirement changed published ownership or unrelated history", table)
		}
	}
	session, found, err := f.q.ReadLiquibaseSession(t.Context(), f.session.SessionID)
	handoffCheck(t, err)
	if !found || session.RunnerPhase != "retired" || session.DBPhase != "running" || session.CursorKind != "" || session.CursorID != "" || session.RetiredAt == nil || *session.RetiredAt != mainPathJournalUTC {
		t.Fatal("private retirement lost the live DB or retained private authority")
	}
	var phase string
	handoffCheck(t, f.peer.QueryRow(`SELECT phase FROM prepare_clones WHERE clone_id=?`, f.session.CloneID).Scan(&phase))
	var slots, liveChildren, active int
	handoffCheck(t, f.peer.QueryRow(`SELECT count(*) FROM prepare_liquibase_capture_slots WHERE session_id=?`, f.session.SessionID).Scan(&slots))
	handoffCheck(t, f.peer.QueryRow(`SELECT count(*) FROM prepare_liquibase_invocations WHERE session_id=? AND retired_at IS NULL`, f.session.SessionID).Scan(&liveChildren))
	handoffCheck(t, f.peer.QueryRow(`SELECT count(*) FROM instances i JOIN instance_access a ON a.instance_ref=i.instance_id WHERE i.instance_id=? AND i.state_id=? AND a.stage='verified'`, f.intent.Outcome.Prepare.InstanceID, f.intent.Outcome.Prepare.StateID).Scan(&active))
	if phase != "released" || slots != 0 || liveChildren != 0 || active != 1 || f.db.Stats().InUse != 0 {
		t.Fatal("private retirement lost published access or retained a private borrower", phase, slots, liveChildren, active)
	}
}

func TestIssue174TransferredRetirementReadAndWriteRefusals(t *testing.T) {
	s := issue174TransferredRetirementSeed(t)
	f, c := s.copy(t)
	before := issue174ConsumerInventory(t, f.peer)
	c.record = true
	handoffCheck(t, issue174TransferredRetirementCall(t, f, c))
	c.record = false
	issue174AssertTransferredRetirement(t, f, before)
	reads := append([]issue174MatrixRead(nil), c.reads...)
	writes := append([]issue174MatrixWrite(nil), c.writes...)
	if len(reads) < 4 || len(writes) != 6 || c.probes() != 1 {
		t.Fatal("retirement control did not reach complete observation/write boundaries", len(reads), len(writes))
	}
	for index, read := range reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
				f, c := s.copy(t)
				before := issue174ConsumerInventory(t, f.peer)
				c.record, c.failAt, c.stream = true, index+1, stream
				err := issue174TransferredRetirementCall(t, f, c)
				c.record = false
				if err == nil || c.hits != 1 || len(c.reads) < index+1 || c.reads[index] != read || c.probes() != read.probes || f.db.Stats().InUse != 0 {
					t.Fatal("retirement read refusal missed its boundary, repeated observation or leaked", err)
				}
				issue174ConsumerUnchanged(t, f.peer, before)
			})
		}
	}
	for index, write := range writes {
		if write.affected == 0 {
			continue // A native SQLite row trigger cannot fire without a matching row.
		}
		t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
			f, c := s.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			c.record, c.abortAt = true, index+1
			err := issue174TransferredRetirementCall(t, f, c)
			c.record = false
			if err == nil || c.hits != 1 || len(c.writes) != index+1 || c.writes[index].query != write.query || c.probes() != 1 || f.db.Stats().InUse != 0 {
				t.Fatal("retirement statement refusal advanced or missed its native boundary", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}

func TestIssue174TransferredRetirementSettlementReads(t *testing.T) {
	s := issue174TransferredRetirementSeed(t)
	f, c := s.copy(t)
	before := issue174ConsumerInventory(t, f.peer)
	c.record = true
	handoffCheck(t, issue174TransferredRetirementCall(t, f, c))
	c.record = false
	ordinaryReads := len(c.reads)
	committed := issue174ConsumerInventory(t, f.peer)
	issue174AssertTransferredRetirement(t, f, before)
	f, c = s.copy(t)
	c.record, c.armOnWrite = true, true
	handoffCheck(t, issue174TransferredRetirementCall(t, f, c))
	c.record = false
	if c.commits != 1 || !c.lost || len(c.reads) <= ordinaryReads || c.probes() != 1 || !reflect.DeepEqual(committed, issue174ConsumerInventory(t, f.peer)) {
		t.Fatal("retirement lost-response control lacked complete committed readback")
	}
	reads := append([]issue174MatrixRead(nil), c.reads...)
	for index := ordinaryReads; index < len(reads); index++ {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("readback_%03d/stream_%t", index-ordinaryReads+1, stream), func(t *testing.T) {
				f, c := s.copy(t)
				c.record, c.armOnWrite, c.failAt, c.stream = true, true, index+1, stream
				err := issue174TransferredRetirementCall(t, f, c)
				c.record = false
				if !errors.Is(err, errHandoffLostReply) || !errors.Is(err, queue.ErrFinalizationIndeterminate) || c.commits != 1 || !c.lost || c.hits != 1 || len(c.reads) < index+1 || c.reads[index] != reads[index] || c.probes() != 1 || f.db.Stats().InUse != 0 {
					t.Fatal("unreadable settlement granted success, repeated observation or lost the primary cause", err)
				}
				if !reflect.DeepEqual(committed, issue174ConsumerInventory(t, f.peer)) {
					t.Fatal("settlement uncertainty changed the committed owner inventory")
				}
			})
		}
	}
}
