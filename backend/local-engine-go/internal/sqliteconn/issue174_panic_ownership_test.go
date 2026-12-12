package sqliteconn

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

// BP01/BP03: factory refusal never invents a handle, while healthy handoff
// preserves optional interfaces and adds only local quarantine validation.
func TestIssue174PanicAcquisition(t *testing.T) {
	for _, point := range []string{"connect", "open"} {
		t.Run(point, func(t *testing.T) {
			s := &bpSource{path: filepath.Join(t.TempDir(), "db.sqlite")}
			marker := &struct{ name string }{point}
			s.arm(point, false, marker)
			connector, err := ProtectConnector(s)
			if err != nil {
				t.Fatal(err)
			}
			c, err := connector.Connect(t.Context())
			bpInterruption(t, err)
			if c != nil || s.closes != 0 || s.opens != 0 {
				t.Fatal("invented cleanup target")
			}
			var got any
			func() { defer func() { got = recover() }(); RepanicAcquisition(err) }()
			if got != marker {
				t.Fatal("acquisition lost original panic")
			}
			RepanicAcquisition(err)
		})
	}
	if _, err := ProtectConnector(nil); err == nil {
		t.Fatal("nil connector accepted")
	}
}

func TestIssue174ProtectedInterfaceCompatibility(t *testing.T) {
	db, _, s := bpDatabase(t)
	c, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	err = c.Raw(func(v any) error {
		conn := v.(driver.Conn)
		if _, ok := v.(driver.SessionResetter); ok {
			t.Fatal("invented session reset")
		}
		if !v.(driver.Validator).IsValid() {
			t.Fatal("healthy connection invalid")
		}
		st, e := conn.Prepare("SELECT ?")
		if e != nil {
			return e
		}
		if st.NumInput() != -1 {
			t.Fatal("NumInput changed")
		}
		rows, e := st.Query([]driver.Value{int64(42)})
		if e != nil {
			return e
		}
		values := make([]driver.Value, 1)
		if e = rows.Next(values); e != nil || values[0] != int64(42) {
			t.Fatal(values, e)
		}
		if _, ok := rows.(driver.RowsNextResultSet); ok {
			if rows.(driver.RowsNextResultSet).HasNextResultSet() {
				t.Fatal("invented result set")
			}
		}
		_ = rows.Close()
		_ = st.Close()
		tx, e := conn.Begin()
		if e != nil {
			return e
		}
		return tx.Rollback()
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.rollbacks != 1 {
		t.Fatal("legacy transaction changed")
	}
	lease, err := ObserveFault(c)
	if err != nil {
		t.Fatal(err)
	}
	lease.Release()
	lease, err = ObserveFault(c)
	if err != nil || lease.Snapshot().Interrupted {
		t.Fatal("healthy lease leaked", err)
	}
	lease.Release()
}

// BP14 distinguishes unknown native Commit replies from real committed effects.
func TestIssue174TransactionPanic(t *testing.T) {
	for _, operation := range []string{"commit", "rollback"} {
		for _, after := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/after%t", operation, after), func(t *testing.T) {
				db, peer, s := bpDatabase(t)
				tx, err := db.BeginTx(t.Context(), nil)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = tx.ExecContext(t.Context(), "UPDATE effects SET value=9"); err != nil {
					t.Fatal(err)
				}
				s.arm(operation, after, &struct{}{})
				if operation == "commit" {
					err = tx.Commit()
				} else {
					err = tx.Rollback()
				}
				bpInterruption(t, err)
				if s.closes != 1 || db.Stats().InUse != 0 {
					t.Fatal("transaction borrower retained")
				}
				var got int
				if err = peer.QueryRow("SELECT value FROM effects").Scan(&got); err != nil {
					t.Fatal(err)
				}
				want := 0
				if operation == "commit" && after {
					want = 9
				}
				if got != want {
					t.Fatal("effect not independently established", got, want)
				}
				if s.commits > 1 || s.rollbacks > 1 {
					t.Fatal("transaction replayed")
				}
			})
		}
	}
}

func TestIssue174PhysicalClosePanic(t *testing.T) {
	for _, after := range []bool{false, true} {
		t.Run(fmt.Sprint(after), func(t *testing.T) {
			db, _, s := bpDatabase(t)
			conn, err := db.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			// Observe a real observedConn inside the protected SQL-facing layer.
			var observed *observedConn
			_ = conn.Raw(func(v any) error {
				// This test uses a separate explicit observed connector below instead.
				_ = v
				return nil
			})
			_ = conn.Close()
			_ = db.Close()
			native, err := s.Open(s.path)
			if err != nil {
				t.Fatal(err)
			}
			observed = newObservedConn(native, func(closeEvent) error { return nil })
			connector, err := ProtectConnector(bpFixedConnector{conn: observed, source: s})
			if err != nil {
				t.Fatal(err)
			}
			physical, err := connector.Connect(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			before := s.closes
			s.arm("close", after, &struct{}{})
			var wg sync.WaitGroup
			for i := 0; i < 4; i++ {
				wg.Add(1)
				go func() { defer wg.Done(); _ = physical.Close() }()
			}
			wg.Wait()
			if s.closes != before+1 {
				t.Fatal("native Close repeated")
			}
			got := observed.observation.Snapshot()
			if !got.Attempted || got.Completed {
				t.Fatal("fabricated cleanup completion", got)
			}
			if physical.(driver.Validator).IsValid() {
				t.Fatal("interrupted physical owner became healthy")
			}
		})
	}
}

type bpFixedConnector struct {
	conn   driver.Conn
	source driver.Driver
}

func (c bpFixedConnector) Connect(context.Context) (driver.Conn, error) { return c.conn, nil }
func (c bpFixedConnector) Driver() driver.Driver                        { return c.source }

func TestIssue174LeaseWaitsForCallback(t *testing.T) {
	db, _, s := bpDatabase(t)
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	lease, err := ObserveFault(conn)
	if err != nil {
		t.Fatal(err)
	}
	s.entered = make(chan struct{})
	s.resume = make(chan struct{})
	marker := &struct{}{}
	s.arm("exec", false, marker)
	done := make(chan error, 1)
	go func() { _, e := conn.ExecContext(context.Background(), "SELECT 1"); done <- e }()
	<-s.entered
	if lease.Snapshot().Interrupted {
		t.Fatal("unreturned native operation claimed captured")
	}
	close(s.resume)
	bpInterruption(t, <-done)
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	var got any
	func() { defer func() { got = recover() }(); lease.Repanic() }()
	if got != marker || db.Stats().InUse != 0 {
		t.Fatal("callback or lease did not finish")
	}
}

// BP09: returned handles remain owned even when accompanied by an error.
type bpPartialConnector struct {
	bpFixedConnector
	err error
}

func (c bpPartialConnector) Connect(ctx context.Context) (driver.Conn, error) {
	v, e := c.bpFixedConnector.Connect(ctx)
	if e != nil {
		return v, e
	}
	return v, c.err
}
func TestIssue174PartialConnectionOwnership(t *testing.T) {
	_, _, s := bpDatabase(t)
	native, err := s.Open(s.path)
	if err != nil {
		t.Fatal(err)
	}
	ordinary := errors.New("source refusal")
	p, err := ProtectConnector(bpPartialConnector{bpFixedConnector{native, s}, ordinary})
	if err != nil {
		t.Fatal(err)
	}
	c, err := p.Connect(t.Context())
	if c != nil || !errors.Is(err, ordinary) || s.closes != 1 {
		t.Fatal("partial connection leaked", c, err, s.closes)
	}
}
