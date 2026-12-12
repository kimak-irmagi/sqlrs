// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	sqlitedriver "modernc.org/sqlite"
)

// T02: a row-trigger ABORT cannot refuse UPDATEs that match no rows. Such a
// statement still can fail at SQLite's write guard, and that failure must roll
// back the owning writer. Supplement the existing matrix without changing it.
type issue174ZeroRowConnector struct {
	*issue174LifecycleConnector
	writeProbes []int
}

func (c *issue174ZeroRowConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.issue174LifecycleConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174ZeroRowConn{issue174LifecycleConn: raw.(*issue174LifecycleConn), scope: c}, nil
}

type issue174ZeroRowConn struct {
	*issue174LifecycleConn
	scope *issue174ZeroRowConnector
}

func (c *issue174ZeroRowConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if c.scope.record && issue174MatrixDML.FindStringSubmatch(query) != nil {
		probes := 0
		if c.scope.probes != nil {
			probes = c.scope.probes()
		}
		c.scope.writeProbes = append(c.scope.writeProbes, probes)
	}
	return c.issue174LifecycleConn.ExecContext(ctx, query, args)
}

func issue174ZeroRowCopy(t *testing.T, seed *issue174MatrixSeed) (*issue174FailureFixture, *issue174ZeroRowConnector) {
	t.Helper()
	data, err := os.ReadFile(seed.snapshot)
	handoffCheck(t, err)
	file := filepath.Join(t.TempDir(), "zero-row-case.db")
	handoffCheck(t, os.WriteFile(file, data, 0600))
	c := &issue174ZeroRowConnector{issue174LifecycleConnector: &issue174LifecycleConnector{issue174MatrixConnector: issue174MatrixConnector{handoffReplyConnector: handoffReplyConnector{path: file, native: &sqlitedriver.Driver{}}}}}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	peer, err := sql.Open("sqlite", file)
	handoffCheck(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	f := *seed.f
	d := *seed.f.issue174DisposalFixture
	d.db, d.peer, d.q = db, peer, q
	f.issue174DisposalFixture = &d
	return &f, c
}

func TestIssue174FinalizationZeroRowStatementRefusal(t *testing.T) {
	for _, kind := range []string{"failure", "published-failure", "plan", "explain"} {
		phases := []string{"save", "database", "capture", "logical", "confirm", "commit"}
		if kind == "plan" || kind == "explain" {
			phases = []string{"begin", "confirm", "commit"}
		}
		for _, phase := range phases {
			t.Run(kind+"/"+phase, func(t *testing.T) {
				seed := newIssue174MatrixSeed(t, kind, phase)
				f, c := issue174ZeroRowCopy(t, seed)
				before := mainPathJournalRows(t, f.peer)
				c.record = true
				handoffCheck(t, seed.call(t, f, &c.issue174MatrixConnector))
				c.record = false
				seed.assertControl(t, f, before)
				if len(c.writeProbes) != len(c.writes) {
					t.Fatal("statement/probe recording lost the real boundary")
				}
				for index, write := range c.writes {
					if write.affected != 0 {
						continue
					} // Nonempty effects remain covered by the unchanged ABORT matrix.
					t.Run(fmt.Sprintf("statement_%03d", index+1), func(t *testing.T) {
						f, refused := issue174ZeroRowCopy(t, seed)
						before := issue174ConsumerInventory(t, f.peer)
						refused.record, refused.readonlyAt = true, index+1
						err := seed.call(t, f, &refused.issue174MatrixConnector)
						refused.record = false
						var coded interface{ Code() int }
						if err == nil || refused.hits != 1 || !errors.As(refused.nativeError, &coded) || coded.Code() != 8 || len(refused.writes) != index+1 || refused.writes[index].query != write.query {
							t.Fatal("zero-row statement refusal missed the reached boundary or became success", err, refused.nativeError)
						}
						if refused.probes() != c.writeProbes[index] {
							t.Fatal("zero-row refusal advanced or repeated a metadata observation", refused.probes(), c.writeProbes[index])
						}
						issue174ConsumerUnchanged(t, f.peer, before)
					})
				}
			})
		}
	}
}
