// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// J01/J02: existing normal published retirement must recheck the exact stopped
// owner after its external absence observation. The fixture uses real normal
// writers and persisted disposal milestones, not synthetic historical rows.
func newIssue174PublishedRetirement(t *testing.T) *issue174MatrixSeed {
	t.Helper()
	f := newIssue174Published(t, 3)
	handoffCheck(t, f.q.SaveLiquibaseSessionPublishedDisposal(t.Context(), f.session, mainPathJournalUTC))
	v := &issue174PublishedAbsence{issue174Absence: &issue174Absence{f: f}, t: t}
	handoffCheck(t, f.q.RecordLiquibaseSessionDisposalDBAbsent(t.Context(), f.session, v, mainPathJournalUTC))
	handoffCheck(t, f.q.RetireLiquibaseSessionPrivateCapture(t.Context(), f.session, v, mainPathJournalUTC))
	file := filepath.Join(t.TempDir(), "published-before-retirement.db")
	_, err := f.db.ExecContext(t.Context(), "VACUUM INTO ?", file)
	handoffCheck(t, err)
	return &issue174MatrixSeed{f: &issue174FailureFixture{issue174DisposalFixture: f}, snapshot: file}
}

// Independently project only the specified retirement fields over the entire
// old inventory, including foreign rows in each of the three affected tables.
func assertIssue174PublishedRetirement(t *testing.T, f *issue174FailureFixture, before map[string]string) {
	t.Helper()
	expected := make(map[string]string, len(before))
	for table, raw := range before {
		expected[table] = raw
	}
	for _, table := range []string{"prepare_clones", "prepare_liquibase_sessions", "prepare_liquibase_invocations"} {
		rows, err := f.peer.Query("SELECT * FROM " + table + " LIMIT 0")
		handoffCheck(t, err)
		columns, err := rows.Columns()
		handoffCheck(t, err)
		handoffCheck(t, rows.Close())
		index := map[string]int{}
		for i, c := range columns {
			index[c] = i
		}
		var rewritten []string
		for _, line := range strings.Split(before[table], "\n") {
			if line == "" {
				continue
			}
			var values []any
			handoffCheck(t, json.Unmarshal([]byte(line), &values))
			if table == "prepare_clones" && values[index["clone_id"]] == f.clone.ID {
				values[index["phase"]] = "released"
			}
			if table != "prepare_clones" && values[index["session_id"]] == f.session.SessionID {
				if values[index["retired_at"]] == nil {
					values[index["retired_at"]] = issue174Later
				}
				if table == "prepare_liquibase_sessions" {
					values[index["runner_phase"]] = "retired"
					values[index["cursor_image_id"]] = nil
					values[index["cursor_state_id"]] = nil
				}
			}
			encoded, err := json.Marshal(values)
			handoffCheck(t, err)
			rewritten = append(rewritten, string(encoded))
		}
		expected[table] = strings.Join(rewritten, "\n")
	}
	f.unchanged(t, expected)
}

func TestIssue174PublishedRetirement(t *testing.T) {
	seed := newIssue174PublishedRetirement(t)
	f, c := seed.copy(t)
	before := mainPathJournalRows(t, f.peer)
	v := &issue174Absence{f: f.issue174DisposalFixture}
	c.probes = func() int { return v.calls }
	c.record = true
	handoffCheck(t, f.q.RetirePublishedLiquibaseSession(t.Context(), f.session, v, issue174Later))
	c.record = false
	if v.calls != 1 {
		t.Fatal("retirement repeated external observation", v.calls)
	}
	assertIssue174PublishedRetirement(t, f, before)
	for index, read := range c.reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%03d/stream_%t", index+1, stream), func(t *testing.T) {
				f, c := seed.copy(t)
				before := mainPathJournalRows(t, f.peer)
				v := &issue174Absence{f: f.issue174DisposalFixture}
				c.probes = func() int { return v.calls }
				c.record, c.failAt, c.stream = true, index+1, stream
				err := f.q.RetirePublishedLiquibaseSession(t.Context(), f.session, v, issue174Later)
				c.record = false
				if err == nil || c.hits != 1 || len(c.reads) != index+1 || c.reads[index] != read || v.calls != read.probes {
					t.Fatal("unreadable retirement granted release", err, c.hits, v.calls)
				}
				f.unchanged(t, before)
			})
		}
	}
	for index, write := range c.writes {
		if write.affected == 0 {
			continue
		}
		t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
			f, c := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			v := &issue174Absence{f: f.issue174DisposalFixture}
			c.record, c.abortAt = true, index+1
			err := f.q.RetirePublishedLiquibaseSession(t.Context(), f.session, v, issue174Later)
			c.record = false
			if err == nil || c.hits != 1 || len(c.writes) != index+1 || v.calls != 1 {
				t.Fatal("retirement ABORT leaked release", err, c.hits)
			}
			f.unchanged(t, before)
		})
	}
	t.Run("absence-refused", func(t *testing.T) {
		f, _ := seed.copy(t)
		before := mainPathJournalRows(t, f.peer)
		denied := errors.New("owned absence refused")
		v := &issue174Absence{f: f.issue174DisposalFixture, err: denied}
		if err := f.q.RetirePublishedLiquibaseSession(t.Context(), f.session, v, issue174Later); !errors.Is(err, denied) || v.calls != 1 {
			t.Fatal("retirement ignored absence refusal", err, v.calls)
		}
		f.unchanged(t, before)
	})
	for _, name := range []string{"job", "session", "clone", "generation", "runner"} {
		t.Run(name, func(t *testing.T) {
			f, _ := seed.copy(t)
			before := mainPathJournalRows(t, f.peer)
			v := &issue174Absence{f: f.issue174DisposalFixture}
			s := f.session
			switch name {
			case "job":
				s.JobID = "foreign"
			case "session":
				s.SessionID = "foreign"
			case "clone":
				s.CloneID = "foreign"
			case "generation":
				s.WorkerGeneration++
			case "runner":
				s.RunnerID = "foreign"
			}
			if err := f.q.RetirePublishedLiquibaseSession(t.Context(), s, v, issue174Later); err == nil || v.calls != 0 {
				t.Fatal("foreign retirement crossed physical boundary", err, v.calls)
			}
			f.unchanged(t, before)
		})
	}
}
