package sqliteconn

import (
	"context"
	"database/sql/driver"
	"errors"
	"sync"
)

// protectedStmt retains native ownership until close; NumInput is captured
// before handoff. See issue174-sqlite-driver-panic-boundary-2026-11-19.
type protectedStmt struct {
	native   driver.Stmt
	state    *faultState
	numInput int
	once     sync.Once
	err      error
}

func (s *protectedStmt) NumInput() int { return s.numInput }
func (s *protectedStmt) Close() error {
	s.once.Do(func() { s.err = guardedError(s.state, "stmt-close", true, s.native.Close) })
	return s.err
}
func (s *protectedStmt) Exec(args []driver.Value) (driver.Result, error) {
	return protectedExec(s.state, "stmt-exec", func() (driver.Result, error) { return s.native.Exec(args) })
}
func (s *protectedStmt) Query(args []driver.Value) (driver.Rows, error) {
	return protectedQuery(s.state, func() (driver.Rows, error) { return s.native.Query(args) })
}
func (s *protectedStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	return protectedExec(s.state, "stmt-exec", func() (driver.Result, error) {
		if n, ok := s.native.(driver.StmtExecContext); ok {
			return n.ExecContext(ctx, args)
		}
		values, err := legacyValues(ctx, args)
		if err != nil {
			return nil, err
		}
		return s.native.Exec(values)
	})
}
func (s *protectedStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	return protectedQuery(s.state, func() (driver.Rows, error) {
		if n, ok := s.native.(driver.StmtQueryContext); ok {
			return n.QueryContext(ctx, args)
		}
		values, err := legacyValues(ctx, args)
		if err != nil {
			return nil, err
		}
		return s.native.Query(values)
	})
}
func legacyValues(ctx context.Context, args []driver.NamedValue) ([]driver.Value, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	values := make([]driver.Value, len(args))
	for i, a := range args {
		if a.Name != "" {
			return nil, errors.New("sql: driver does not support the use of Named Parameters")
		}
		values[i] = a.Value
	}
	return values, nil
}
