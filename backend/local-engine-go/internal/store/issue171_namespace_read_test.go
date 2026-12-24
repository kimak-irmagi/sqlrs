package store_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/store"
)

// SA01 in issue171-a-coverage-2026-12-22.md. Cancel only the second
// catalog read so a missing clone table cannot mask an unreadable journal.
type issue171NamespaceReader struct {
	*sql.DB
	reads int
}

func (r *issue171NamespaceReader) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	r.reads++
	if r.reads == 2 {
		child, cancel := context.WithCancel(ctx)
		cancel()
		return r.DB.QueryRowContext(child, q, args...)
	}
	return r.DB.QueryRowContext(ctx, q, args...)
}
func TestIssue171SA01NamespaceRead(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	reader := &issue171NamespaceReader{DB: db}
	if held, err := store.ReadPrepareStateProtection(t.Context(), reader, "state"); held || !errors.Is(err, context.Canceled) || reader.reads != 2 {
		t.Fatal("partial catalog read was treated as proof of absence", held, err, reader.reads)
	}
	if held, err := store.ReadPrepareStateProtection(t.Context(), db, "state"); held || err != nil {
		t.Fatal("empty standalone catalog", held, err)
	}
}
