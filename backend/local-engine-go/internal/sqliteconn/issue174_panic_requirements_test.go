package sqliteconn

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// BP18: a recovered retry sentinel is data, never permission for SQL to replay
// an effect. All effects are inspected from an independent real SQLite peer.
func TestIssue174PanicRetrySignals(t *testing.T) {
	values := []error{driver.ErrBadConn, driver.ErrSkip, fmt.Errorf("wrapped: %w", driver.ErrBadConn), fmt.Errorf("wrapped: %w", driver.ErrSkip)}
	for i, value := range values {
		for _, prepared := range []bool{false, true} {
			t.Run(fmt.Sprintf("value%d/prepared%t", i, prepared), func(t *testing.T) {
				db, peer, s := bpDatabase(t)
				query := "UPDATE effects SET value=value+1"
				var err error
				if prepared {
					stmt, e := db.PrepareContext(t.Context(), query)
					if e != nil {
						t.Fatal(e)
					}
					defer stmt.Close()
					s.arm("stmt-exec", true, value)
					_, err = stmt.ExecContext(t.Context())
				} else {
					s.arm("exec", true, value)
					_, err = db.ExecContext(t.Context(), query)
				}
				bpInterruption(t, err)
				var got int
				if err = peer.QueryRow("SELECT value FROM effects").Scan(&got); err != nil || got != 1 {
					t.Fatal("effect replayed or lost", got, err)
				}
				if s.executions != 1 || s.opens != 1 || s.closes != 1 || db.Stats().InUse != 0 {
					t.Fatal("unsafe replay/ownership", s.executions, s.opens, s.closes, db.Stats())
				}
				if _, err = db.ExecContext(t.Context(), "UPDATE effects SET value=value+10"); err != nil {
					t.Fatal(err)
				}
				if err = peer.QueryRow("SELECT value FROM effects").Scan(&got); err != nil || got != 11 || s.opens != 2 {
					t.Fatal("replacement replayed old request", got, s.opens, err)
				}
			})
		}
	}
}

func TestIssue174ReturnedRetrySignals(t *testing.T) {
	for _, signal := range []error{driver.ErrSkip, driver.ErrBadConn} {
		t.Run(signal.Error(), func(t *testing.T) {
			db, peer, s := bpDatabase(t)
			s.returned = signal
			if _, err := db.ExecContext(t.Context(), "UPDATE effects SET value=value+1"); err != nil {
				t.Fatal(err)
			}
			var got int
			if err := peer.QueryRow("SELECT value FROM effects").Scan(&got); err != nil || got != 1 || s.executions != 1 {
				t.Fatal("ordinary driver contract changed", got, s.executions, err)
			}
			if signal == driver.ErrBadConn && s.opens != 2 {
				t.Fatal("ordinary bad connection not replaced", s.opens)
			}
		})
	}
}

// BP02/BP04/BP05/BP06/BP08: all driver objects share the same quarantine.
func TestIssue174DriverObjectPanicMatrix(t *testing.T) {
	points := []string{"prepare", "num-input", "begin", "exec", "query", "ping", "stmt-exec", "stmt-query", "stmt-close", "columns", "next", "rows-close", "type-name", "length", "nullable", "precision", "scan-type", "last-id", "affected"}
	for _, point := range points {
		t.Run(point, func(t *testing.T) {
			db, _, s := bpDatabase(t)
			conn, err := db.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			lease, err := ObserveFault(conn)
			if err != nil {
				t.Fatal(err)
			}
			marker := &struct{ phase string }{point}
			var stmt interface{ Close() error }
			var run func() error
			switch point {
			case "prepare", "num-input":
				run = func() error { _, e := conn.PrepareContext(t.Context(), "SELECT 1"); return e }
			case "begin":
				run = func() error { _, e := conn.BeginTx(t.Context(), nil); return e }
			case "exec", "last-id", "affected":
				run = func() error { _, e := conn.ExecContext(t.Context(), "UPDATE effects SET value=value+1"); return e }
			case "ping":
				run = func() error { return conn.PingContext(t.Context()) }
			case "stmt-exec", "stmt-query", "stmt-close":
				st, e := conn.PrepareContext(t.Context(), "SELECT 1")
				if e != nil {
					t.Fatal(e)
				}
				stmt = st
				if point == "stmt-exec" {
					run = func() error { _, e := st.ExecContext(t.Context()); return e }
				} else if point == "stmt-query" {
					run = func() error { _, e := st.QueryContext(t.Context()); return e }
				} else {
					run = st.Close
				}
			case "next", "rows-close":
				rows, e := conn.QueryContext(t.Context(), "SELECT 1")
				if e != nil {
					t.Fatal(e)
				}
				if point == "next" {
					run = func() error {
						if rows.Next() {
							return nil
						}
						return rows.Err()
					}
				} else {
					run = rows.Close
				}
				defer rows.Close()
			default:
				run = func() error {
					rows, e := conn.QueryContext(t.Context(), "SELECT 1")
					if rows != nil {
						_ = rows.Close()
					}
					return e
				}
			}
			s.arm(point, false, marker)
			bpInterruption(t, run())
			if stmt != nil {
				_ = stmt.Close()
			}
			if !lease.Snapshot().Interrupted {
				t.Fatal("fault record lost")
			}
			before := s.executions
			_, err = conn.ExecContext(t.Context(), "UPDATE effects SET value=value+100")
			bpInterruption(t, err)
			if s.executions != before {
				t.Fatal("quarantine allowed business work")
			}
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			var recovered any
			func() { defer func() { recovered = recover() }(); lease.Repanic() }()
			if recovered != marker {
				t.Fatal("owner lost original panic identity")
			}
			lease.Repanic()
			if s.closes != 1 || db.Stats().InUse != 0 {
				t.Fatal("borrower leaked", s.closes, db.Stats())
			}
		})
	}
}

func TestIssue174RowsDynamicMetadata(t *testing.T) {
	db, _, s := bpDatabase(t)
	rows, err := db.QueryContext(t.Context(), "SELECT 7 AS x UNION ALL SELECT 'text' UNION ALL SELECT NULL")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	want := []reflect.Kind{reflect.Int64, reflect.String, reflect.Invalid}
	for i := 0; rows.Next(); i++ {
		before := s.metadata["scan-type"]
		types, e := rows.ColumnTypes()
		if e != nil {
			t.Fatal(e)
		}
		if s.metadata["scan-type"] != before {
			t.Fatal("SQL metadata read called native code")
		}
		kind := reflect.Invalid
		if types[0].ScanType() != nil {
			kind = types[0].ScanType().Kind()
		}
		if i >= len(want) || kind != want[i] {
			t.Fatal("stale dynamic metadata", i, kind)
		}
		var value any
		if e = rows.Scan(&value); e != nil {
			t.Fatal(e)
		}
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestIssue174EagerResultMetadata(t *testing.T) {
	db, _, s := bpDatabase(t)
	r, err := db.ExecContext(t.Context(), "UPDATE effects SET value=3")
	if err != nil {
		t.Fatal(err)
	}
	beforeID, beforeAffected := s.metadata["last-id"], s.metadata["affected"]
	if beforeID != 1 || beforeAffected != 1 {
		t.Fatal("metadata not captured under execution")
	}
	for i := 0; i < 3; i++ {
		if _, e := r.LastInsertId(); e != nil {
			t.Fatal(e)
		}
		if n, e := r.RowsAffected(); e != nil || n != 1 {
			t.Fatal(n, e)
		}
	}
	if s.metadata["last-id"] != beforeID || s.metadata["affected"] != beforeAffected {
		t.Fatal("late native result access")
	}
}

// BP05/BP06 include failures after native row output and during each metadata
// refresh, not only at initial query handoff.
func TestIssue174RowRefreshPanic(t *testing.T) {
	for _, point := range []string{"next", "columns", "type-name", "length", "nullable", "precision", "scan-type"} {
		t.Run(point, func(t *testing.T) {
			db, _, s := bpDatabase(t)
			rows, err := db.QueryContext(t.Context(), "SELECT 'private row'")
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			s.arm(point, point == "next", &struct{}{})
			if rows.Next() {
				t.Fatal("partial native row escaped after interruption")
			}
			bpInterruption(t, rows.Err())
			if s.closes != 1 || db.Stats().InUse != 0 {
				t.Fatal("row interruption retained borrower", s.closes, db.Stats())
			}
		})
	}
}

type bpSecret struct{ calls *int }

func (v *bpSecret) Error() string  { *v.calls++; panic("secret Error called") }
func (v *bpSecret) String() string { *v.calls++; panic("secret String called") }

func TestIssue174PanicPrivacyAndLease(t *testing.T) {
	db, _, s := bpDatabase(t)
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	lease, err := ObserveFault(conn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ObserveFault(conn); err == nil {
		t.Fatal("duplicate active lease accepted")
	}
	calls := 0
	marker := &bpSecret{calls: &calls}
	s.arm("exec", false, marker)
	_, err = conn.ExecContext(t.Context(), "SELECT 'private sql'")
	bpInterruption(t, err)
	text := fmt.Sprintf("%v %+v %#v %s %#v", err, err, lease.Snapshot(), err, lease)
	if strings.Contains(text, "private") || calls != 0 {
		t.Fatal("panic payload exposed")
	}
	// An unrelated domain sentinel intentionally discards the returned error.
	err = errors.New("domain failure")
	_ = err
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	var got any
	func() { defer func() { got = recover() }(); lease.Repanic() }()
	if got != marker || calls != 0 {
		t.Fatal("redaction lost or formatted original panic")
	}
	lease.Release()
}
