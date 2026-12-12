package queue_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// RF01–RF03/J02: malformed or contradictory returned metadata cannot grant
// disposal authority. Forward actual guarded SQLite history, changing only the
// named returned fields. Discharged observations of a still-owned predecessor
// are refusals, not fabricated valid transferred/released histories or proof of
// native absence. See issue174-consumer-fixture-proposal-2026-11-24.md.
type issue174FieldsObservation struct {
	handoffReplyConnector
	prefix   string
	fields   map[int]driver.Value
	hits     int
	badShape bool
}

func (c *issue174FieldsObservation) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.handoffReplyConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &issue174FieldsConn{handoffReplyConn: raw.(*handoffReplyConn), control: c}, nil
}

type issue174FieldsConn struct {
	*handoffReplyConn
	control *issue174FieldsObservation
}

func (c *issue174FieldsConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.handoffReplyConn.QueryContext(ctx, query, args)
	if err != nil || c.control.prefix == "" || !strings.HasPrefix(strings.TrimSpace(query), c.control.prefix) {
		return rows, err
	}
	return &issue174FieldsRows{Rows: rows, control: c.control}, nil
}

type issue174FieldsRows struct {
	driver.Rows
	control *issue174FieldsObservation
	changed bool
}

func (r *issue174FieldsRows) Next(values []driver.Value) error {
	err := r.Rows.Next(values)
	if err == nil && !r.changed {
		r.changed = true
		r.control.hits++
		for column, value := range r.control.fields {
			if column < 0 || column >= len(values) {
				r.control.badShape = true
				return errIssue174MatrixRead
			}
			values[column] = value
		}
	}
	return err
}
func issue174ObserveFields(t *testing.T, f *issue174FailureFixture, native driver.Driver, prefix string, fields map[int]driver.Value) (*queue.SQLiteStore, *issue174FieldsObservation) {
	t.Helper()
	var path string
	handoffCheck(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
	c := &issue174FieldsObservation{handoffReplyConnector: handoffReplyConnector{path: path, native: native}, fields: fields}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	q, err := queue.New(db)
	handoffCheck(t, err)
	c.prefix = prefix
	return q, c
}
