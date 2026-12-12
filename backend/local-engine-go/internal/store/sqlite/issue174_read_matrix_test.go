package sqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/runtimev2store"
	enginestore "github.com/sqlrs/engine-local/internal/store"
	sqlitedriver "modernc.org/sqlite"
)

var errS01StoreRead = errors.New("store authority read unavailable")

// S01/Q01 uses an owned forwarding driver, without a product hook or changes
// to SQLite transaction infrastructure. Every positive row comes from SQLite.
type s01StoreConnector struct {
	path         string
	active       bool
	reads        []string
	failAt, hits int
	mode         string
	commitLost   bool
	commits      int
	afterRows    int
}

func (c *s01StoreConnector) Driver() driver.Driver { return &sqlitedriver.Driver{} }
func (c *s01StoreConnector) Connect(context.Context) (driver.Conn, error) {
	raw, err := c.Driver().Open(c.path)
	if err != nil {
		return nil, err
	}
	if _, err = raw.(driver.ExecerContext).ExecContext(context.Background(), "PRAGMA foreign_keys=ON; PRAGMA busy_timeout=0", nil); err != nil {
		_ = raw.Close()
		return nil, err
	}
	return &s01StoreConn{Conn: raw, c: c}, nil
}

type s01StoreConn struct {
	driver.Conn
	c *s01StoreConnector
}

func (c *s01StoreConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, q, args)
}
func (c *s01StoreConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, q, args)
	if err != nil || !c.c.active {
		return rows, err
	}
	c.c.reads = append(c.c.reads, q)
	if len(c.c.reads) != c.c.failAt {
		return rows, nil
	}
	if c.c.mode == "query" {
		c.c.hits++
		_ = rows.Close()
		return nil, errS01StoreRead
	}
	return &s01StoreRows{Rows: rows, c: c.c}, nil
}
func (c *s01StoreConn) BeginTx(ctx context.Context, o driver.TxOptions) (driver.Tx, error) {
	tx, err := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, o)
	if err != nil {
		return nil, err
	}
	return &s01StoreTx{Tx: tx, c: c.c}, nil
}

type s01StoreTx struct {
	driver.Tx
	c *s01StoreConnector
}

func (tx *s01StoreTx) Commit() error {
	err := tx.Tx.Commit()
	if err == nil && tx.c.active && tx.c.commitLost {
		tx.c.commits++
		return errS01StoreRead
	}
	return err
}

type s01StoreRows struct {
	driver.Rows
	c    *s01StoreConnector
	hit  bool
	seen int
}

func (r *s01StoreRows) Next(v []driver.Value) error {
	err := r.Rows.Next(v)
	r.seen++
	if !r.hit && r.seen > r.c.afterRows {
		r.hit = true
		r.c.hits++
		if r.c.mode == "stream" {
			return errS01StoreRead
		}
		if err == nil {
			v[0] = struct{}{}
		}
	}
	return err
}

func s01StoreCheck(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Complete independent data inventory, including sequence values and foreign
// owners. Failure diagnostics identify only the table, not private row bytes.
func s01StoreInventory(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
	s01StoreCheck(t, err)
	var tables []string
	for rows.Next() {
		var name string
		s01StoreCheck(t, rows.Scan(&name))
		tables = append(tables, name)
	}
	s01StoreCheck(t, rows.Err())
	s01StoreCheck(t, rows.Close())
	result := map[string]string{}
	for _, table := range tables {
		rows, err := db.Query(`SELECT * FROM "` + strings.ReplaceAll(table, `"`, `""`) + `"`)
		s01StoreCheck(t, err)
		cols, err := rows.Columns()
		s01StoreCheck(t, err)
		var records []string
		for rows.Next() {
			values := make([]any, len(cols))
			dest := make([]any, len(cols))
			for i := range values {
				dest[i] = &values[i]
			}
			s01StoreCheck(t, rows.Scan(dest...))
			raw, err := json.Marshal(values)
			s01StoreCheck(t, err)
			records = append(records, string(raw))
		}
		s01StoreCheck(t, rows.Err())
		s01StoreCheck(t, rows.Close())
		sort.Strings(records)
		result[table] = strings.Join(records, "\n")
	}
	return result
}

func TestS01StoreAuthorityReadMatrix(t *testing.T) {
	file := filepath.Join(t.TempDir(), "store.db")
	base, err := Open(file)
	s01StoreCheck(t, err)
	t.Cleanup(func() { _ = base.Close() })
	s01StoreCheck(t, base.CreateState(t.Context(), enginestore.StateCreate{StateID: "state", StateFingerprint: "fingerprint", ImageID: "image", PrepareKind: "psql", PrepareArgsNormalized: "select 1", CreatedAt: "2026-01-01T00:00:00Z"}))
	s01StoreCheck(t, base.CreateInstance(t.Context(), enginestore.InstanceCreate{InstanceID: "instance", StateID: "state", ImageID: "image", CreatedAt: "2026-01-01T00:00:00Z"}))
	_, err = base.db.Exec(`INSERT INTO names(name,instance_id,image_id,state_id,state_fingerprint,is_primary) VALUES('owned','instance','image','state','fingerprint',1)`)
	s01StoreCheck(t, err)
	lineage := runtimeV2Recipe(t, "1", 2)
	s01StoreCheck(t, base.PutRecipeLineage(t.Context(), lineage))
	s01StoreCheck(t, base.PutMaterialization(t.Context(), materializationForState(t, string(lineage.Endpoint().ID()), "owned-material", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))))
	before := s01StoreInventory(t, base.db)
	calls := []struct {
		name string
		call func(*Store) (any, error)
		size func(any) int
	}{
		{"names", func(s *Store) (any, error) { return s.ListNames(t.Context(), enginestore.NameFilters{}) }, func(v any) int { return len(v.([]enginestore.NameEntry)) }},
		{"instances", func(s *Store) (any, error) { return s.ListInstances(t.Context(), enginestore.InstanceFilters{}) }, func(v any) int { return len(v.([]enginestore.InstanceEntry)) }},
		{"states", func(s *Store) (any, error) { return s.ListStates(t.Context(), enginestore.StateFilters{}) }, func(v any) int { return len(v.([]enginestore.StateEntry)) }},
		{"trace", func(s *Store) (any, error) { return s.TraceLineage(t.Context(), lineage.Endpoint().ID()) }, func(v any) int { return len(v.([]runtimev2store.StateRecord)) }},
		{"provenance", func(s *Store) (any, error) {
			return s.ListProvenance(t.Context(), lineage.Endpoint().ID(), runtimev2store.ProvenancePageRequest{Limit: 2})
		}, func(v any) int { return len(v.(runtimev2store.ProvenancePage).Values()) }},
		{"materializations", func(s *Store) (any, error) {
			return s.ListMaterializations(t.Context(), lineage.Endpoint().ID(), runtimev2store.MaterializationPageRequest{Limit: 2})
		}, func(v any) int { return len(v.(runtimev2store.MaterializationPage).Values()) }},
	}
	open := func(t *testing.T) (*Store, *s01StoreConnector) {
		t.Helper()
		c := &s01StoreConnector{path: file}
		db := sql.OpenDB(c)
		db.SetMaxOpenConns(1)
		t.Cleanup(func() { _ = db.Close() })
		s, err := New(db)
		s01StoreCheck(t, err)
		return s, c
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			s, c := open(t)
			c.active = true
			got, err := tc.call(s)
			s01StoreCheck(t, err)
			if tc.size(got) == 0 {
				t.Fatal("positive reader returned no owned values")
			}
			for index, query := range c.reads {
				for _, mode := range []string{"query", "stream", "scan"} {
					t.Run(fmt.Sprintf("read_%02d/%s", index+1, mode), func(t *testing.T) {
						s, c := open(t)
						c.active, c.failAt, c.mode = true, index+1, mode
						got, err := tc.call(s)
						c.active = false
						if err == nil || tc.size(got) != 0 || c.hits != 1 || len(c.reads) != index+1 || c.reads[index] != query {
							t.Fatal("refused store read returned partial authority", err, c.hits)
						}
						if !reflect.DeepEqual(before, s01StoreInventory(t, base.db)) {
							t.Fatal("reader changed committed inventory")
						}
					})
				}
			}
			if tc.name == "provenance" || tc.name == "materializations" {
				t.Run("committed-read-reply-lost", func(t *testing.T) {
					s, c := open(t)
					c.active, c.commitLost = true, true
					got, err := tc.call(s)
					c.active = false
					if !errors.Is(err, errS01StoreRead) || tc.size(got) != 0 || c.commits != 1 {
						t.Fatal("failed read commit exposed incomplete page", err, c.commits)
					}
					if !reflect.DeepEqual(before, s01StoreInventory(t, base.db)) {
						t.Fatal("read commit changed inventory")
					}
				})
			}
		})
	}
}
