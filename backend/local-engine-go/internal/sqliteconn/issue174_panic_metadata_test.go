package sqliteconn

import (
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"testing"
)

// Optional result sets and partial-handle contracts do not occur in pinned
// SQLite. BP07/BP09 use narrowly synthetic children of a real connection.
type bpSets struct {
	set     int
	yielded bool
	point   string
	closed  int
}

func (r *bpSets) Columns() []string {
	if r.set == 0 {
		return []string{"first"}
	}
	return []string{"second"}
}
func (r *bpSets) Close() error { r.closed++; return nil }
func (r *bpSets) Next(v []driver.Value) error {
	if r.yielded {
		return io.EOF
	}
	r.yielded = true
	v[0] = int64(r.set + 1)
	return nil
}
func (r *bpSets) HasNextResultSet() bool {
	if r.point == "has-next" {
		panic("set metadata")
	}
	return r.set == 0
}
func (r *bpSets) NextResultSet() error {
	if r.point == "next-set" {
		panic("set advance")
	}
	if r.set != 0 {
		return io.EOF
	}
	r.set++
	r.yielded = false
	return nil
}

type bpChildConn struct {
	*bpConn
	rows    driver.Rows
	stmt    driver.Stmt
	result  driver.Result
	partial error
}

func (c *bpChildConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return c.rows, c.partial
}
func (c *bpChildConn) PrepareContext(context.Context, string) (driver.Stmt, error) {
	return c.stmt, c.partial
}
func (c *bpChildConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return c.result, nil
}

func bpProtectChild(t *testing.T, c driver.Conn, source driver.Driver) driver.Conn {
	t.Helper()
	p, err := ProtectConnector(bpFixedConnector{c, source})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := p.Connect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	return raw
}

func TestIssue174OptionalResultSets(t *testing.T) {
	for _, point := range []string{"", "has-next", "next-set"} {
		t.Run(point, func(t *testing.T) {
			_, _, s := bpDatabase(t)
			native, err := s.Open(s.path)
			if err != nil {
				t.Fatal(err)
			}
			r := &bpSets{point: point}
			c := bpProtectChild(t, &bpChildConn{bpConn: native.(*bpConn), rows: r}, s)
			rows, err := c.(driver.QueryerContext).QueryContext(t.Context(), "synthetic", nil)
			if err != nil {
				t.Fatal(err)
			}
			values := make([]driver.Value, 1)
			if err = rows.Next(values); err != nil || values[0] != int64(1) {
				t.Fatal(values, err)
			}
			err = rows.Next(values)
			if point == "has-next" {
				bpInterruption(t, err)
				return
			}
			if err != io.EOF {
				t.Fatal("EOF lost", err)
			}
			sets := rows.(driver.RowsNextResultSet)
			if !sets.HasNextResultSet() {
				t.Fatal("second set lost")
			}
			err = sets.NextResultSet()
			if point == "next-set" {
				bpInterruption(t, err)
				return
			}
			if err != nil || rows.Columns()[0] != "second" {
				t.Fatal("set metadata stale", err)
			}
			if err = rows.Next(values); err != nil || values[0] != int64(2) {
				t.Fatal(values, err)
			}
			_ = rows.Close()
			if r.closed != 1 {
				t.Fatal("wrong child close count", r.closed)
			}
		})
	}
}

type bpResultErrors struct{ idErr, affectedErr error }

func (r bpResultErrors) LastInsertId() (int64, error) { return 3, r.idErr }
func (r bpResultErrors) RowsAffected() (int64, error) { return 5, r.affectedErr }
func TestIssue174ResultOrdinaryErrors(t *testing.T) {
	_, _, s := bpDatabase(t)
	native, err := s.Open(s.path)
	if err != nil {
		t.Fatal(err)
	}
	idErr, affectedErr := errors.New("id unavailable"), errors.New("affected unavailable")
	c := bpProtectChild(t, &bpChildConn{bpConn: native.(*bpConn), result: bpResultErrors{idErr, affectedErr}}, s)
	r, err := c.(driver.ExecerContext).ExecContext(t.Context(), "synthetic", nil)
	if err != nil {
		t.Fatal("ordinary metadata error changed execution", err)
	}
	if n, e := r.LastInsertId(); n != 3 || e != idErr {
		t.Fatal(n, e)
	}
	if n, e := r.RowsAffected(); n != 5 || e != affectedErr {
		t.Fatal(n, e)
	}
}

func TestIssue174PartialChildren(t *testing.T) {
	for _, kind := range []string{"rows", "statement"} {
		t.Run(kind, func(t *testing.T) {
			_, _, s := bpDatabase(t)
			native, err := s.Open(s.path)
			if err != nil {
				t.Fatal(err)
			}
			base := native.(*bpConn)
			ordinary := errors.New("partial child refusal")
			child := &bpChildConn{bpConn: base, partial: ordinary}
			var sets *bpSets
			if kind == "rows" {
				sets = &bpSets{}
				child.rows = sets
			} else {
				child.stmt, err = base.Prepare("SELECT 1")
				if err != nil {
					t.Fatal(err)
				}
			}
			c := bpProtectChild(t, child, s)
			if kind == "rows" {
				out, e := c.(driver.QueryerContext).QueryContext(t.Context(), "synthetic", nil)
				if out != nil || !errors.Is(e, ordinary) || sets.closed != 1 {
					t.Fatal("partial rows escaped", out, e, sets.closed)
				}
			} else {
				out, e := c.(driver.ConnPrepareContext).PrepareContext(t.Context(), "synthetic")
				if out != nil || !errors.Is(e, ordinary) {
					t.Fatal("partial stmt escaped", out, e)
				}
			}
		})
	}
}

func TestIssue174ManagedConfigurationPanic(t *testing.T) {
	for _, point := range []string{"exec", "query", "next", "rows-close"} {
		t.Run(point, func(t *testing.T) {
			s := &bpSource{path: ""}
			t.Cleanup(s.cleanup)
			marker := &struct{ p string }{point}
			s.arm(point, false, marker)
			factory := newManagedConnector(":memory:", s, func(closeEvent) error { return nil })
			c, err := factory.Connect(t.Context())
			bpInterruption(t, err)
			if c != nil || s.opens != 1 || s.closes != 1 {
				t.Fatal("configuration panic leaked physical owner", c, s.opens, s.closes)
			}
			var got any
			func() { defer func() { got = recover() }(); RepanicAcquisition(err) }()
			if got != marker {
				t.Fatal("configuration lost primary panic")
			}
		})
	}
}
