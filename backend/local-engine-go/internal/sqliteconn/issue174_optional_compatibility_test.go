package sqliteconn

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
)

// BP02/BP03 controls exercise SQL's existing optional-interface defaults on
// explicitly protected external connectors. Managed configuration remains strict.
type bpLegacyConn struct{ driver.Conn }

func (c bpLegacyConn) Prepare(q string) (driver.Stmt, error) {
	s, e := c.Conn.Prepare(q)
	if e != nil {
		return nil, e
	}
	return struct{ driver.Stmt }{s}, nil
}

type bpLegacyIOConn struct{ bpLegacyConn }

func (c bpLegacyIOConn) Exec(q string, args []driver.Value) (driver.Result, error) {
	return c.Conn.(driver.Execer).Exec(q, args)
}
func (c bpLegacyIOConn) Query(q string, args []driver.Value) (driver.Rows, error) {
	return c.Conn.(driver.Queryer).Query(q, args)
}

func TestIssue174ExternalOptionalDefaults(t *testing.T) {
	for _, legacyIO := range []bool{false, true} {
		t.Run(map[bool]string{false: "minimal", true: "legacy-io"}[legacyIO], func(t *testing.T) {
			_, _, source := bpDatabase(t)
			native, err := (&bpSource{}).Open(source.path)
			if err != nil {
				t.Fatal(err)
			}
			// Only the actual pinned legacy interfaces are exposed by this fixture.
			base := bpLegacyConn{native.(*bpConn).Conn}
			var fixture driver.Conn = base
			if legacyIO {
				fixture = bpLegacyIOConn{base}
			}
			c := bpProtectChild(t, fixture, source)
			if err = c.(driver.Pinger).Ping(t.Context()); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if err = c.(driver.Pinger).Ping(ctx); !errors.Is(err, context.Canceled) {
				t.Fatal("legacy Ping cancellation lost", err)
			}
			if _, err = c.(driver.ConnPrepareContext).PrepareContext(ctx, "SELECT 1"); !errors.Is(err, context.Canceled) {
				t.Fatal("prepare cancellation lost", err)
			}
			for _, opts := range []driver.TxOptions{{ReadOnly: true}, {Isolation: driver.IsolationLevel(sql.LevelSerializable)}} {
				if _, err = c.(driver.ConnBeginTx).BeginTx(t.Context(), opts); err == nil {
					t.Fatal("unsupported transaction option accepted")
				}
			}
			if _, err = c.(driver.ConnBeginTx).BeginTx(ctx, driver.TxOptions{}); !errors.Is(err, context.Canceled) {
				t.Fatal("begin cancellation lost", err)
			}
			tx, err := c.(driver.ConnBeginTx).BeginTx(t.Context(), driver.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if err = tx.Rollback(); err != nil {
				t.Fatal(err)
			}
			stmt, err := c.(driver.ConnPrepareContext).PrepareContext(t.Context(), "UPDATE effects SET value=?")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = stmt.Exec([]driver.Value{int64(2)}); err != nil {
				t.Fatal(err)
			}
			if _, err = stmt.(driver.StmtExecContext).ExecContext(t.Context(), []driver.NamedValue{{Ordinal: 1, Value: int64(4)}}); err != nil {
				t.Fatal(err)
			}
			if _, err = stmt.(driver.StmtExecContext).ExecContext(ctx, nil); !errors.Is(err, context.Canceled) {
				t.Fatal("legacy execution cancellation lost", err)
			}
			if _, err = stmt.(driver.StmtExecContext).ExecContext(t.Context(), []driver.NamedValue{{Name: "named", Value: 1}}); err == nil {
				t.Fatal("legacy named parameters silently accepted")
			}
			_ = stmt.Close()
			stmt, err = c.Prepare("SELECT value FROM effects")
			if err != nil {
				t.Fatal(err)
			}
			rows, err := stmt.(driver.StmtQueryContext).QueryContext(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			_ = rows.Close()
			if _, err = stmt.(driver.StmtQueryContext).QueryContext(ctx, nil); !errors.Is(err, context.Canceled) {
				t.Fatal("query cancellation lost", err)
			}
			_ = stmt.Close()
			_, execErr := c.(driver.ExecerContext).ExecContext(t.Context(), "UPDATE effects SET value=5", nil)
			rows, queryErr := c.(driver.QueryerContext).QueryContext(t.Context(), "SELECT value FROM effects", nil)
			if legacyIO {
				if execErr != nil || queryErr != nil {
					t.Fatal(execErr, queryErr)
				}
				_ = rows.Close()
				if _, err = c.(driver.ExecerContext).ExecContext(ctx, "SELECT 1", nil); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
				if _, err = c.(driver.QueryerContext).QueryContext(ctx, "SELECT 1", nil); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			} else if execErr != driver.ErrSkip || queryErr != driver.ErrSkip {
				t.Fatal("minimal optional fallback changed", execErr, queryErr)
			}
		})
	}
}

type bpInvalidConnector struct {
	source driver.Driver
	value  any
	conn   driver.Conn
}

type bpResetConn struct{ driver.Conn }

func (bpResetConn) ResetSession(context.Context) error { return nil }

type bpValidatingConn struct{ driver.Conn }

func (bpValidatingConn) IsValid() bool { return false }

type bpCheckingConn struct{ driver.Conn }

func (bpCheckingConn) CheckNamedValue(*driver.NamedValue) error { return nil }

type bpConvertingStmt struct{ driver.Stmt }

func (bpConvertingStmt) ColumnConverter(int) driver.ValueConverter {
	return driver.DefaultParameterConverter
}

func TestIssue174UnsupportedStatementRefusal(t *testing.T) {
	_, _, s := bpDatabase(t)
	native, err := s.Open(s.path)
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := native.Prepare("SELECT 1")
	if err != nil {
		t.Fatal(err)
	}
	c := bpProtectChild(t, &bpChildConn{bpConn: native.(*bpConn), stmt: bpConvertingStmt{stmt}}, s)
	out, err := c.(driver.ConnPrepareContext).PrepareContext(t.Context(), "SELECT 1")
	if out != nil || err == nil || !stmt.(*bpStmt).nativeClosed {
		t.Fatal("unsupported statement published or leaked", err)
	}
}

func TestIssue174UnsupportedSourceRefusal(t *testing.T) {
	for _, kind := range []string{"reset", "validator", "checker"} {
		t.Run(kind, func(t *testing.T) {
			_, _, s := bpDatabase(t)
			native, err := s.Open(s.path)
			if err != nil {
				t.Fatal(err)
			}
			var wrapped driver.Conn
			switch kind {
			case "reset":
				wrapped = bpResetConn{native}
			case "validator":
				wrapped = bpValidatingConn{native}
			case "checker":
				wrapped = bpCheckingConn{native}
			}
			factory, err := ProtectConnector(bpFixedConnector{wrapped, s})
			if err != nil {
				t.Fatal(err)
			}
			out, err := factory.Connect(t.Context())
			if out != nil || err == nil || s.closes != 1 {
				t.Fatal("unsupported source published", kind, s.closes, err)
			}
		})
	}
}

func (c bpInvalidConnector) Driver() driver.Driver {
	if c.value != nil {
		panic(c.value)
	}
	return c.source
}
func (c bpInvalidConnector) Connect(context.Context) (driver.Conn, error) { return c.conn, nil }

func TestIssue174FactoryValidation(t *testing.T) {
	if _, err := ProtectConnector(bpInvalidConnector{}); err == nil {
		t.Fatal("nil Driver accepted")
	}
	marker := &struct{}{}
	_, err := ProtectConnector(bpInvalidConnector{value: marker})
	bpInterruption(t, err)
	var value any
	func() { defer func() { value = recover() }(); RepanicAcquisition(err) }()
	if value != marker {
		t.Fatal("Driver panic lost")
	}
	_, _, s := bpDatabase(t)
	factory, err := ProtectConnector(bpInvalidConnector{source: s})
	if err != nil {
		t.Fatal(err)
	}
	if factory.Driver() != s {
		t.Fatal("cached Driver changed")
	}
	if conn, err := factory.Connect(t.Context()); conn != nil || err == nil {
		t.Fatal("nil connection accepted")
	}
	if _, err := ObserveFault(nil); err == nil {
		t.Fatal("nil borrower accepted")
	}
	RepanicAcquisition(errors.New("ordinary error"))
}

// BP01 repeats ordinary refusal/cancellation controls against the new managed
// factory rather than relying only on the retained bare-factory tests.
func TestIssue174ManagedFactoryCompatibility(t *testing.T) {
	for _, point := range []string{"healthy", "open", "cancel-open", "missing-exec", "missing-query", "exec-before", "exec-after", "cancel-exec", "query", "cancel-query", "rows-error", "rows-empty", "rows-extra", "rows-value", "rows-type", "rows-late-error", "rows-close"} {
		t.Run(point, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			target := "foreign_keys"
			if point == "exec-before" || point == "exec-after" || point == "cancel-exec" {
				target = "foreign_keys=ON"
			}
			s := &connectObservationDriver{point: point, target: target, cancel: cancel}
			t.Cleanup(s.cleanup)
			factory := newManagedConnector(":memory:", s, func(closeEvent) error { return nil })
			if factory.Driver() != s {
				t.Fatal("managed factory Driver changed")
			}
			conn, err := factory.Connect(ctx)
			if point == "healthy" {
				if err != nil || conn == nil {
					t.Fatal("healthy managed factory refused", err)
				}
				if err = conn.Close(); err != nil {
					t.Fatal(err)
				}
			} else {
				if err == nil || conn != nil {
					t.Fatal("managed refusal was published", point, err)
				}
				if len(s.connections) != 0 && (s.connections[0].closes != 1 || s.connections[0].openRows != 0) {
					t.Fatal("managed refusal lost exact cleanup", point)
				}
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	s := &connectObservationDriver{}
	if conn, err := newManagedConnector(":memory:", s, reportClose).Connect(ctx); conn != nil || !errors.Is(err, context.Canceled) || s.opened != 0 {
		t.Fatal("cancelled factory opened native")
	}
}
