package sqlite

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/runtimev2store"
)

// Q01: a stream failure after a real first association must not expose a
// truncated page or continuation cursor. Completeness applies to the entire
// materialization listing, not merely each decoded association in isolation.
func TestS01MaterializationPartialStream(t *testing.T) {
	file := filepath.Join(t.TempDir(), "store.db")
	base, err := Open(file)
	s01StoreCheck(t, err)
	t.Cleanup(func() { _ = base.Close() })
	lineage := runtimeV2Recipe(t, "1", 0)
	s01StoreCheck(t, base.PutRecipeLineage(t.Context(), lineage))
	for _, id := range []string{"one", "two"} {
		s01StoreCheck(t, base.PutMaterialization(t.Context(), materializationForState(t, string(lineage.Root().ID()), id, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))))
	}
	before := s01StoreInventory(t, base.db)
	c := &s01StoreConnector{path: file, afterRows: 1}
	db := sql.OpenDB(c)
	t.Cleanup(func() { _ = db.Close() })
	s, err := New(db)
	s01StoreCheck(t, err)
	c.active, c.failAt, c.mode = true, 3, "stream"
	page, err := s.ListMaterializations(t.Context(), lineage.Root().ID(), runtimev2store.MaterializationPageRequest{Limit: 2})
	c.active = false
	if !errors.Is(err, errS01StoreRead) || len(page.Values()) != 0 || page.Next() != nil || c.hits != 1 {
		t.Fatal("partial stream became a complete page", err, c.hits)
	}
	if !reflect.DeepEqual(before, s01StoreInventory(t, base.db)) {
		t.Fatal("partial stream changed store")
	}
}
