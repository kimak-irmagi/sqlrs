package sqliteconn

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"modernc.org/sqlite"
)

// bpSource injects faults at named driver boundaries while preserving real
// SQLite effects. Requirements: issue174-sqlite-driver-panic-tests-2026-11-20,
// BP01–BP18. Fixture teardown is never evidence of successful product cleanup.
type bpSource struct {
	mu                                            sync.Mutex
	path, point                                   string
	value                                         any
	armed, after                                  bool
	returned                                      error
	rowsCloseError                                error
	opens, closes, executions, rollbacks, commits int
	metadata                                      map[string]int
	connections                                   []*bpConn
	rows                                          []*bpRows
	statements                                    []*bpStmt
	entered, resume                               chan struct{}
}

func (s *bpSource) hit(point string, after bool) {
	s.mu.Lock()
	match := s.armed && s.point == point && s.after == after
	value, entered, resume := s.value, s.entered, s.resume
	if match {
		s.armed = false
	}
	s.mu.Unlock()
	if match {
		if entered != nil {
			close(entered)
			<-resume
		}
		panic(value)
	}
}

func (s *bpSource) countMetadata(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.metadata == nil {
		s.metadata = map[string]int{}
	}
	s.metadata[name]++
}

func (s *bpSource) arm(point string, after bool, value any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.point, s.after, s.value, s.armed = point, after, value, true
}

func (s *bpSource) Open(path string) (driver.Conn, error) {
	s.hit("open", false)
	native, err := (&sqlite.Driver{}).Open(path)
	if err != nil {
		return nil, err
	}
	c := &bpConn{Conn: native, source: s}
	s.mu.Lock()
	s.opens++
	s.connections = append(s.connections, c)
	s.mu.Unlock()
	return c, nil
}
func (s *bpSource) Connect(ctx context.Context) (driver.Conn, error) {
	s.hit("connect", false)
	return s.Open(s.path)
}
func (s *bpSource) Driver() driver.Driver { return s }

func (s *bpSource) wrapRows(native driver.Rows) driver.Rows {
	r := &bpRows{Rows: native, source: s}
	s.mu.Lock()
	s.rows = append(s.rows, r)
	s.mu.Unlock()
	return r
}

// cleanup releases test-owned handles after all product assertions, including
// a native row whose deliberately interrupted Close left SQLite's zombie alive.
func (s *bpSource) cleanup() {
	for _, r := range s.rows {
		if !r.nativeClosed {
			_ = r.Rows.Close()
			r.nativeClosed = true
		}
	}
	for _, stmt := range s.statements {
		if !stmt.nativeClosed {
			_ = stmt.Stmt.Close()
			stmt.nativeClosed = true
		}
	}
	for _, c := range s.connections {
		if !c.nativeClosed {
			_ = c.Conn.Close()
			c.nativeClosed = true
		}
	}
}

type bpConn struct {
	driver.Conn
	source       *bpSource
	nativeClosed bool
}

func (c *bpConn) Close() error {
	s := c.source
	s.mu.Lock()
	s.closes++
	s.mu.Unlock()
	s.hit("close", false)
	// A deliberately interrupted child Close leaves native resources live.
	// Preserve the real connection's TLS for fixture-only teardown instead of
	// letting modernc Close invalidate the TLS needed to finalize that child.
	// This is an explicit close refusal, never successful product cleanup proof.
	for _, rows := range s.rows {
		if !rows.nativeClosed {
			return errors.New("fixture native child still live")
		}
	}
	for _, stmt := range s.statements {
		if !stmt.nativeClosed {
			return errors.New("fixture native child still live")
		}
	}
	err := c.Conn.Close()
	s.mu.Lock()
	c.nativeClosed = true
	s.mu.Unlock()
	s.hit("close", true)
	return err
}
func (c *bpConn) Prepare(q string) (driver.Stmt, error) {
	return c.prepare(context.Background(), q, false)
}
func (c *bpConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	return c.prepare(ctx, q, true)
}
func (c *bpConn) prepare(ctx context.Context, q string, contextual bool) (driver.Stmt, error) {
	c.source.hit("prepare", false)
	var stmt driver.Stmt
	var err error
	if contextual {
		stmt, err = c.Conn.(driver.ConnPrepareContext).PrepareContext(ctx, q)
	} else {
		stmt, err = c.Conn.Prepare(q)
	}
	if err != nil {
		return nil, err
	}
	wrapped := &bpStmt{Stmt: stmt, source: c.source}
	c.source.mu.Lock()
	c.source.statements = append(c.source.statements, wrapped)
	c.source.mu.Unlock()
	return wrapped, nil
}
func (c *bpConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}
func (c *bpConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	c.source.hit("begin", false)
	tx, err := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &bpTx{Tx: tx, source: c.source}, nil
}
func (c *bpConn) Ping(ctx context.Context) error {
	c.source.hit("ping", false)
	return c.Conn.(driver.Pinger).Ping(ctx)
}
func (c *bpConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	s := c.source
	s.hit("exec", false)
	s.mu.Lock()
	ordinary := s.returned
	s.returned = nil
	s.mu.Unlock()
	if ordinary != nil {
		return nil, ordinary
	}
	s.mu.Lock()
	s.executions++
	s.mu.Unlock()
	r, err := c.Conn.(driver.ExecerContext).ExecContext(ctx, q, args)
	if err != nil {
		return nil, err
	}
	s.hit("exec", true)
	return &bpResult{Result: r, source: s}, nil
}
func (c *bpConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	c.source.hit("query", false)
	r, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, q, args)
	if err != nil {
		return nil, err
	}
	return c.source.wrapRows(r), nil
}

type bpTx struct {
	driver.Tx
	source *bpSource
}

func (tx *bpTx) Commit() error {
	s := tx.source
	s.hit("commit", false)
	s.mu.Lock()
	s.commits++
	s.mu.Unlock()
	err := tx.Tx.Commit()
	s.hit("commit", true)
	return err
}
func (tx *bpTx) Rollback() error {
	s := tx.source
	s.mu.Lock()
	s.rollbacks++
	s.mu.Unlock()
	s.hit("rollback", false)
	err := tx.Tx.Rollback()
	s.hit("rollback", true)
	return err
}

type bpStmt struct {
	driver.Stmt
	source       *bpSource
	nativeClosed bool
}

func (s *bpStmt) NumInput() int {
	s.source.countMetadata("num-input")
	s.source.hit("num-input", false)
	return s.Stmt.NumInput()
}
func (s *bpStmt) Close() error {
	s.source.hit("stmt-close", false)
	err := s.Stmt.Close()
	s.nativeClosed = true
	s.source.hit("stmt-close", true)
	return err
}
func (s *bpStmt) Exec(args []driver.Value) (driver.Result, error) {
	s.source.hit("stmt-exec", false)
	s.source.mu.Lock()
	s.source.executions++
	s.source.mu.Unlock()
	r, err := s.Stmt.Exec(args)
	if err != nil {
		return nil, err
	}
	s.source.hit("stmt-exec", true)
	return &bpResult{Result: r, source: s.source}, nil
}
func (s *bpStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	s.source.hit("stmt-exec", false)
	s.source.mu.Lock()
	s.source.executions++
	s.source.mu.Unlock()
	r, err := s.Stmt.(driver.StmtExecContext).ExecContext(ctx, args)
	if err != nil {
		return nil, err
	}
	s.source.hit("stmt-exec", true)
	return &bpResult{Result: r, source: s.source}, nil
}
func (s *bpStmt) Query(args []driver.Value) (driver.Rows, error) {
	s.source.hit("stmt-query", false)
	r, err := s.Stmt.Query(args)
	if err != nil {
		return nil, err
	}
	return s.source.wrapRows(r), nil
}
func (s *bpStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	s.source.hit("stmt-query", false)
	r, err := s.Stmt.(driver.StmtQueryContext).QueryContext(ctx, args)
	if err != nil {
		return nil, err
	}
	return s.source.wrapRows(r), nil
}

type bpRows struct {
	driver.Rows
	source       *bpSource
	nativeClosed bool
}

func (r *bpRows) Columns() []string {
	r.source.countMetadata("columns")
	r.source.hit("columns", false)
	return r.Rows.Columns()
}
func (r *bpRows) Next(v []driver.Value) error {
	r.source.hit("next", false)
	err := r.Rows.Next(v)
	r.source.hit("next", true)
	return err
}
func (r *bpRows) Close() error {
	r.source.hit("rows-close", false)
	err := r.Rows.Close()
	r.nativeClosed = true
	r.source.hit("rows-close", true)
	if r.source.rowsCloseError != nil {
		return r.source.rowsCloseError
	}
	return err
}
func (r *bpRows) ColumnTypeDatabaseTypeName(i int) string {
	r.source.countMetadata("type-name")
	r.source.hit("type-name", false)
	return r.Rows.(driver.RowsColumnTypeDatabaseTypeName).ColumnTypeDatabaseTypeName(i)
}
func (r *bpRows) ColumnTypeLength(i int) (int64, bool) {
	r.source.countMetadata("length")
	r.source.hit("length", false)
	return r.Rows.(driver.RowsColumnTypeLength).ColumnTypeLength(i)
}
func (r *bpRows) ColumnTypeNullable(i int) (bool, bool) {
	r.source.countMetadata("nullable")
	r.source.hit("nullable", false)
	return r.Rows.(driver.RowsColumnTypeNullable).ColumnTypeNullable(i)
}
func (r *bpRows) ColumnTypePrecisionScale(i int) (int64, int64, bool) {
	r.source.countMetadata("precision")
	r.source.hit("precision", false)
	return r.Rows.(driver.RowsColumnTypePrecisionScale).ColumnTypePrecisionScale(i)
}
func (r *bpRows) ColumnTypeScanType(i int) reflect.Type {
	r.source.countMetadata("scan-type")
	r.source.hit("scan-type", false)
	return r.Rows.(driver.RowsColumnTypeScanType).ColumnTypeScanType(i)
}

type bpResult struct {
	driver.Result
	source *bpSource
}

func (r *bpResult) LastInsertId() (int64, error) {
	r.source.countMetadata("last-id")
	r.source.hit("last-id", false)
	return r.Result.LastInsertId()
}
func (r *bpResult) RowsAffected() (int64, error) {
	r.source.countMetadata("affected")
	r.source.hit("affected", false)
	return r.Result.RowsAffected()
}

func bpDatabase(t *testing.T) (*sql.DB, *sql.DB, *bpSource) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "panic.sqlite")
	peer, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = peer.Exec("CREATE TABLE effects(value INTEGER NOT NULL); INSERT INTO effects VALUES(0)"); err != nil {
		t.Fatal(err)
	}
	s := &bpSource{path: path}
	connector, err := ProtectConnector(s)
	if err != nil {
		t.Fatal(err)
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() {
		s.mu.Lock()
		s.armed = false
		s.mu.Unlock()
		_ = db.Close()
		// This fixture-owned cleanup follows assertions and never supplies product proof.
		s.cleanup()
		_ = peer.Close()
	})
	return db, peer, s
}

func bpInterruption(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("driver panic was reported as success")
	}
	if !errors.Is(err, ErrDriverInterrupted) || errors.Is(err, driver.ErrBadConn) || errors.Is(err, driver.ErrSkip) {
		t.Fatalf("panic did not return safe non-retryable interruption: %v", err)
	}
}
