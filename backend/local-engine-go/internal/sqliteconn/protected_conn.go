package sqliteconn

import (
	"context"
	"database/sql/driver"
	"errors"
	"sync"
)

// protectedConn shares quarantine with all children. The outer close guard
// preserves the inner observedConn's honest interrupted-close observation.
// Requirements: issue174-sqlite-driver-panic-boundary-2026-11-19.
type protectedConn struct {
	native    driver.Conn
	state     *faultState
	closeOnce sync.Once
	closeErr  error
}

func protectPhysical(native driver.Conn, state *faultState) (*protectedConn, error) {
	// These interfaces are absent from the pinned driver. Silently dropping
	// injected reset/validation/conversion behavior would change SQL semantics.
	if _, ok := native.(driver.SessionResetter); ok {
		return nil, errors.New("SQLite source session reset is unsupported")
	}
	if _, ok := native.(driver.Validator); ok {
		return nil, errors.New("SQLite source validation is unsupported")
	}
	if _, ok := native.(driver.NamedValueChecker); ok {
		return nil, errors.New("SQLite source value checker is unsupported")
	}
	return &protectedConn{native: native, state: state}, nil
}

// Managed configuration requires the pinned context surface. Explicit external
// connectors preserve SQL's normal defaults for missing optional methods.
func requireManagedCapabilities(native driver.Conn) error {
	_, begin := native.(driver.ConnBeginTx)
	_, prepare := native.(driver.ConnPrepareContext)
	_, exec := native.(driver.ExecerContext)
	_, query := native.(driver.QueryerContext)
	_, ping := native.(driver.Pinger)
	if !begin || !prepare || !exec || !query || !ping {
		return errors.New("SQLite connection lacks managed context-aware interfaces")
	}
	return nil
}
func (c *protectedConn) IsValid() bool { return !c.state.snapshot().Interrupted }
func (c *protectedConn) Close() error {
	c.closeOnce.Do(func() {
		c.closeErr = guardedError(c.state, "close", true, c.native.Close)
		c.state.mu.Lock()
		if c.state.lease == nil {
			c.state.value = nil
		}
		c.state.mu.Unlock()
	})
	return c.closeErr
}
func (c *protectedConn) Ping(ctx context.Context) error {
	return guardedError(c.state, "ping", false, func() error {
		if native, ok := c.native.(driver.Pinger); ok {
			return native.Ping(ctx)
		}
		return ctx.Err()
	})
}
func (c *protectedConn) Prepare(query string) (driver.Stmt, error) {
	return c.prepare(func() (driver.Stmt, error) { return c.native.Prepare(query) })
}
func (c *protectedConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	return c.prepare(func() (driver.Stmt, error) {
		if native, ok := c.native.(driver.ConnPrepareContext); ok {
			return native.PrepareContext(ctx, q)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		stmt, err := c.native.Prepare(q)
		if err == nil && ctx.Err() != nil {
			_ = guardedError(c.state, "stmt-close", true, stmt.Close)
			return nil, ctx.Err()
		}
		return stmt, err
	})
}
func (c *protectedConn) prepare(call func() (driver.Stmt, error)) (driver.Stmt, error) {
	return guarded(c.state, "prepare", false, func() (driver.Stmt, error) {
		native, err := call()
		if err != nil {
			if native != nil {
				_ = guardedError(c.state, "stmt-close", true, native.Close)
			}
			return nil, err
		}
		if native == nil {
			return nil, errors.New("SQLite returned nil statement")
		}
		stmt := &protectedStmt{native: native, state: c.state}
		_, checker := native.(driver.NamedValueChecker)
		_, converter := native.(driver.ColumnConverter)
		if checker || converter {
			_ = stmt.Close()
			return nil, errors.New("SQLite statement value conversion interface is unsupported")
		}
		// Capture NumInput within a nested error-returning frame so ownership
		// survives a panic and the unhanded statement is still closed exactly once.
		count, err := guarded(c.state, "num-input", false, func() (int, error) { return native.NumInput(), nil })
		if err != nil {
			_ = stmt.Close()
			return nil, err
		}
		stmt.numInput = count
		return stmt, nil
	})
}
func (c *protectedConn) Begin() (driver.Tx, error) { return c.begin(c.native.Begin) }
func (c *protectedConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	return c.begin(func() (driver.Tx, error) {
		if native, ok := c.native.(driver.ConnBeginTx); ok {
			return native.BeginTx(ctx, opts)
		}
		if opts.Isolation != driver.IsolationLevel(0) {
			return nil, errors.New("sql: driver does not support non-default isolation level")
		}
		if opts.ReadOnly {
			return nil, errors.New("sql: driver does not support read-only transactions")
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		tx, err := c.native.Begin()
		if err == nil && ctx.Err() != nil {
			_ = guardedError(c.state, "rollback", true, tx.Rollback)
			return nil, ctx.Err()
		}
		return tx, err
	})
}
func (c *protectedConn) begin(call func() (driver.Tx, error)) (driver.Tx, error) {
	return guarded(c.state, "begin", false, func() (driver.Tx, error) {
		tx, err := call()
		if err != nil {
			return nil, err
		}
		if tx == nil {
			return nil, errors.New("SQLite returned nil transaction")
		}
		return &protectedTx{native: tx, state: c.state}, nil
	})
}
func (c *protectedConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	return protectedExec(c.state, "exec", func() (driver.Result, error) {
		if native, ok := c.native.(driver.ExecerContext); ok {
			return native.ExecContext(ctx, q, args)
		}
		if native, ok := c.native.(driver.Execer); ok {
			values, err := legacyValues(ctx, args)
			if err != nil {
				return nil, err
			}
			return native.Exec(q, values)
		}
		return nil, driver.ErrSkip
	})
}
func (c *protectedConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	return protectedQuery(c.state, func() (driver.Rows, error) {
		if native, ok := c.native.(driver.QueryerContext); ok {
			return native.QueryContext(ctx, q, args)
		}
		if native, ok := c.native.(driver.Queryer); ok {
			values, err := legacyValues(ctx, args)
			if err != nil {
				return nil, err
			}
			return native.Query(q, values)
		}
		return nil, driver.ErrSkip
	})
}

type protectedTx struct {
	native driver.Tx
	state  *faultState
	once   sync.Once
	err    error
}

func (tx *protectedTx) Commit() error {
	if tx.state.snapshot().Interrupted {
		return &interruptedError{phase: "commit"}
	}
	tx.once.Do(func() { tx.err = guardedError(tx.state, "commit", false, tx.native.Commit) })
	return tx.err
}
func (tx *protectedTx) Rollback() error {
	tx.once.Do(func() { tx.err = guardedError(tx.state, "rollback", true, tx.native.Rollback) })
	return tx.err
}
