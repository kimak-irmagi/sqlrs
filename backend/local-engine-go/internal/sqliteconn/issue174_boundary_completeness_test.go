package sqliteconn

import (
	"database/sql/driver"
	"fmt"
	"reflect"
	"runtime"
	"testing"
)

// BP02/BP04 independently exercise the legacy APIs; a context-only guard must
// not satisfy a legacy-interface contract accidentally through happy controls.
func TestIssue174LegacyPanicBoundaries(t *testing.T) {
	for _, point := range []string{"prepare", "begin", "stmt-exec", "stmt-query"} {
		t.Run(point, func(t *testing.T) {
			_, _, source := bpDatabase(t)
			native, err := source.Open(source.path)
			if err != nil {
				t.Fatal(err)
			}
			conn := bpProtectChild(t, native, source)
			var run func() error
			if point == "prepare" {
				run = func() error { _, e := conn.Prepare("SELECT 1"); return e }
			} else if point == "begin" {
				run = func() error { _, e := conn.Begin(); return e }
			} else {
				stmt, e := conn.Prepare("SELECT 1")
				if e != nil {
					t.Fatal(e)
				}
				defer stmt.Close()
				if point == "stmt-exec" {
					run = func() error { _, e := stmt.Exec(nil); return e }
				} else {
					run = func() error { _, e := stmt.Query(nil); return e }
				}
			}
			source.arm(point, false, &struct{}{})
			bpInterruption(t, run())
			if conn.(driver.Validator).IsValid() {
				t.Fatal("legacy panic escaped quarantine")
			}
		})
	}
}

func TestIssue174QuarantineAllExistingObjects(t *testing.T) {
	_, _, source := bpDatabase(t)
	native, err := source.Open(source.path)
	if err != nil {
		t.Fatal(err)
	}
	conn := bpProtectChild(t, native, source)
	tx, err := conn.Begin()
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := conn.Prepare("SELECT value FROM effects")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := stmt.Query(nil)
	if err != nil {
		t.Fatal(err)
	}
	source.arm("exec", false, &struct{}{})
	_, err = conn.(driver.ExecerContext).ExecContext(t.Context(), "UPDATE effects SET value=99", nil)
	bpInterruption(t, err)
	_, err = conn.Prepare("SELECT 1")
	bpInterruption(t, err)
	_, err = conn.Begin()
	bpInterruption(t, err)
	_, err = conn.(driver.QueryerContext).QueryContext(t.Context(), "SELECT 1", nil)
	bpInterruption(t, err)
	bpInterruption(t, conn.(driver.Pinger).Ping(t.Context()))
	_, err = stmt.Exec(nil)
	bpInterruption(t, err)
	_, err = stmt.Query(nil)
	bpInterruption(t, err)
	values := []driver.Value{"old"}
	bpInterruption(t, rows.Next(values))
	if values[0] != nil {
		t.Fatal("tainted row exposed old data")
	}
	bpInterruption(t, tx.Commit())
	if err = tx.Rollback(); err != nil || source.rollbacks != 1 || source.commits != 0 {
		t.Fatal("refused commit consumed rollback authority", err, source.rollbacks, source.commits)
	}
	_ = rows.Close()
	_ = stmt.Close()
}

// BP06 compares every public column attribute with the pinned real driver at
// the same cursor position, including expression type changes and null values.
func TestIssue174AllColumnMetadataCompatibility(t *testing.T) {
	db, peer, source := bpDatabase(t)
	query := "SELECT 7 AS x UNION ALL SELECT 'text' UNION ALL SELECT NULL"
	protected, err := db.QueryContext(t.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	defer protected.Close()
	plain, err := peer.QueryContext(t.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	compare := func() {
		t.Helper()
		before := fmt.Sprint(source.metadata)
		got, e := protected.ColumnTypes()
		if e != nil {
			t.Fatal(e)
		}
		want, e := plain.ColumnTypes()
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatal("protected metadata differs from pinned SQLite", got, want)
		}
		if fmt.Sprint(source.metadata) != before {
			t.Fatal("public metadata read performed native work")
		}
	}
	compare()
	for protected.Next() {
		if !plain.Next() {
			t.Fatal("row counts differ")
		}
		compare()
		var got, want any
		if e := protected.Scan(&got); e != nil {
			t.Fatal(e)
		}
		if e := plain.Scan(&want); e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatal("row values differ")
		}
	}
	if plain.Next() || plain.Err() != nil || protected.Err() != nil {
		t.Fatal("cursor completion differs")
	}
}

func TestIssue174NilChildRefusal(t *testing.T) {
	for _, kind := range []string{"result", "rows", "statement"} {
		t.Run(kind, func(t *testing.T) {
			_, _, source := bpDatabase(t)
			native, err := source.Open(source.path)
			if err != nil {
				t.Fatal(err)
			}
			conn := bpProtectChild(t, &bpChildConn{bpConn: native.(*bpConn)}, source)
			switch kind {
			case "result":
				out, e := conn.(driver.ExecerContext).ExecContext(t.Context(), "synthetic", nil)
				if e == nil || out != nil {
					t.Fatal("nil result exposed as successful execution")
				}
			case "rows":
				out, e := conn.(driver.QueryerContext).QueryContext(t.Context(), "synthetic", nil)
				if e == nil || out != nil {
					t.Fatal("nil rows exposed as successful query")
				}
			case "statement":
				out, e := conn.(driver.ConnPrepareContext).PrepareContext(t.Context(), "synthetic")
				if e == nil || out != nil {
					t.Fatal("nil statement exposed as successful prepare")
				}
			}
		})
	}
}

// BP17 uses a single scheduler P and channel gates rather than sleeping to
// infer ordering. The owner starts finish while the native callback is blocked;
// its original value must still be available when that callback completes.
// This primitive-only drain check does not stand in for BP12/BP20's full
// retirement-before-rethrow ownership checks.
func TestIssue174OwnerFinishDrainsCallback(t *testing.T) {
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)
	db, _, source := bpDatabase(t)
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	lease, err := ObserveFault(conn)
	if err != nil {
		t.Fatal(err)
	}
	source.entered, source.resume = make(chan struct{}), make(chan struct{})
	marker := &struct{}{}
	source.arm("exec", false, marker)
	operation := make(chan error, 1)
	go func() { _, e := conn.ExecContext(t.Context(), "SELECT 1"); operation <- e }()
	<-source.entered
	ownerStarted := make(chan struct{})
	go func() { <-ownerStarted; runtime.Gosched(); close(source.resume) }()
	var got any
	func() { defer func() { got = recover() }(); close(ownerStarted); lease.Repanic() }()
	if got != marker {
		t.Fatal("owner finish consumed before callback completion")
	}
	bpInterruption(t, <-operation)
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
}

// BP03: an injected rows object can omit all five optional type interfaces.
// Its public cached metadata must retain database/sql's pinned defaults.
func TestIssue174AbsentColumnMetadataDefaults(t *testing.T) {
	_, _, source := bpDatabase(t)
	native, err := source.Open(source.path)
	if err != nil {
		t.Fatal(err)
	}
	conn := bpProtectChild(t, &bpChildConn{bpConn: native.(*bpConn), rows: &bpSets{}}, source)
	rows, err := conn.(driver.QueryerContext).QueryContext(t.Context(), "synthetic", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.(driver.RowsColumnTypeDatabaseTypeName).ColumnTypeDatabaseTypeName(0) != "" {
		t.Fatal("invented database type")
	}
	if n, ok := rows.(driver.RowsColumnTypeLength).ColumnTypeLength(0); n != 0 || ok {
		t.Fatal("invented length", n, ok)
	}
	if nullable, ok := rows.(driver.RowsColumnTypeNullable).ColumnTypeNullable(0); nullable || ok {
		t.Fatal("invented nullable contract")
	}
	if p, s, ok := rows.(driver.RowsColumnTypePrecisionScale).ColumnTypePrecisionScale(0); p != 0 || s != 0 || ok {
		t.Fatal("invented precision/scale")
	}
	if rows.(driver.RowsColumnTypeScanType).ColumnTypeScanType(0) != reflect.TypeFor[any]() {
		t.Fatal("default ScanType changed")
	}
}
