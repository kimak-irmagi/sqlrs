package sqliteconn

import (
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"sync"
)

// protectedRows moves no-error metadata access inside error-returning driver
// frames. SQLite's expression metadata is refreshed after every successful Next.
// Requirements: issue174-sqlite-driver-panic-boundary-2026-11-19.
type protectedRows struct {
	native   driver.Rows
	state    *faultState
	mu       sync.RWMutex
	columns  []string
	metadata []columnMetadata
	hasNext  bool
	once     sync.Once
	err      error
}
type columnMetadata struct {
	name                           string
	length                         int64
	lengthOK, nullable, nullableOK bool
	precision, scale               int64
	precisionOK                    bool
	scan                           reflect.Type
}

func protectedQuery(s *faultState, call func() (driver.Rows, error)) (driver.Rows, error) {
	return guarded(s, "query", false, func() (driver.Rows, error) {
		native, err := call()
		if err != nil {
			if native != nil {
				_ = guardedError(s, "rows-close", true, native.Close)
			}
			return nil, err
		}
		if native == nil {
			return nil, errors.New("SQLite returned nil rows")
		}
		rows := &protectedRows{native: native, state: s}
		if err = rows.refresh(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		return rows, nil
	})
}
func (r *protectedRows) refresh() error {
	return guardedError(r.state, "rows-metadata", false, func() error {
		columns := append([]string(nil), r.native.Columns()...)
		metadata := make([]columnMetadata, len(columns))
		for i := range columns {
			m := &metadata[i]
			m.scan = reflect.TypeFor[any]()
			if n, ok := r.native.(driver.RowsColumnTypeDatabaseTypeName); ok {
				m.name = n.ColumnTypeDatabaseTypeName(i)
			}
			if n, ok := r.native.(driver.RowsColumnTypeLength); ok {
				m.length, m.lengthOK = n.ColumnTypeLength(i)
			}
			if n, ok := r.native.(driver.RowsColumnTypeNullable); ok {
				m.nullable, m.nullableOK = n.ColumnTypeNullable(i)
			}
			if n, ok := r.native.(driver.RowsColumnTypePrecisionScale); ok {
				m.precision, m.scale, m.precisionOK = n.ColumnTypePrecisionScale(i)
			}
			if n, ok := r.native.(driver.RowsColumnTypeScanType); ok {
				m.scan = n.ColumnTypeScanType(i)
			}
		}
		r.mu.Lock()
		r.columns, r.metadata = columns, metadata
		r.mu.Unlock()
		return nil
	})
}
func (r *protectedRows) Columns() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]string(nil), r.columns...)
}
func (r *protectedRows) Next(values []driver.Value) error {
	err := guardedError(r.state, "next", false, func() error {
		err := r.native.Next(values)
		if err == io.EOF {
			has := false
			if n, ok := r.native.(driver.RowsNextResultSet); ok {
				has = n.HasNextResultSet()
			}
			r.mu.Lock()
			r.hasNext = has
			r.mu.Unlock()
			return err
		}
		if err != nil {
			return err
		}
		return r.refresh()
	})
	if err != nil {
		for i := range values {
			values[i] = nil
		}
	}
	return err
}
func (r *protectedRows) Close() error {
	r.once.Do(func() { r.err = guardedError(r.state, "rows-close", true, r.native.Close) })
	return r.err
}
func (r *protectedRows) HasNextResultSet() bool { r.mu.RLock(); defer r.mu.RUnlock(); return r.hasNext }
func (r *protectedRows) NextResultSet() error {
	return guardedError(r.state, "next-result-set", false, func() error {
		n, ok := r.native.(driver.RowsNextResultSet)
		if !ok {
			return io.EOF
		}
		if err := n.NextResultSet(); err != nil {
			return err
		}
		r.mu.Lock()
		r.hasNext = false
		r.mu.Unlock()
		return r.refresh()
	})
}
func (r *protectedRows) column(i int) columnMetadata {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if i < 0 || i >= len(r.metadata) {
		return columnMetadata{scan: reflect.TypeFor[any]()}
	}
	return r.metadata[i]
}
func (r *protectedRows) ColumnTypeDatabaseTypeName(i int) string { return r.column(i).name }
func (r *protectedRows) ColumnTypeLength(i int) (int64, bool) {
	m := r.column(i)
	return m.length, m.lengthOK
}
func (r *protectedRows) ColumnTypeNullable(i int) (bool, bool) {
	m := r.column(i)
	return m.nullable, m.nullableOK
}
func (r *protectedRows) ColumnTypePrecisionScale(i int) (int64, int64, bool) {
	m := r.column(i)
	return m.precision, m.scale, m.precisionOK
}
func (r *protectedRows) ColumnTypeScanType(i int) reflect.Type { return r.column(i).scan }
