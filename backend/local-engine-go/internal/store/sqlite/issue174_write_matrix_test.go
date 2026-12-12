package sqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// Q01: real statement refusal after earlier effects must roll back the whole
// state/provenance/materialization generation, including sequence changes.
type s01StoreWriteConnector struct {
	s01StoreConnector
	writes          []string
	abortAt, aborts int
}

func (c *s01StoreWriteConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.s01StoreConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &s01StoreWriteConn{s01StoreConn: raw.(*s01StoreConn), c: c}, nil
}

type s01StoreWriteConn struct {
	*s01StoreConn
	c *s01StoreWriteConnector
}

var s01StoreInsert = regexp.MustCompile(`(?is)^\s*INSERT INTO ([a-z_][a-z_0-9]*)`)

func (c *s01StoreWriteConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	match := s01StoreInsert.FindStringSubmatch(q)
	if c.c.active && match != nil {
		c.c.writes = append(c.c.writes, q)
		if len(c.c.writes) == c.c.abortAt {
			_, err := c.Conn.(driver.ExecerContext).ExecContext(ctx, "CREATE TEMP TRIGGER s01_store_abort BEFORE INSERT ON "+match[1]+" BEGIN SELECT RAISE(ABORT,'owned statement refused'); END", nil)
			if err != nil {
				return nil, err
			}
			defer c.Conn.(driver.ExecerContext).ExecContext(context.Background(), "DROP TRIGGER IF EXISTS temp.s01_store_abort", nil)
			result, err := c.s01StoreConn.ExecContext(ctx, q, args)
			if err != nil {
				c.c.aborts++
			}
			return result, err
		}
	}
	return c.s01StoreConn.ExecContext(ctx, q, args)
}

func TestS01StoreAtomicWriterMatrix(t *testing.T) {
	for _, kind := range []string{"lineage", "materialization"} {
		t.Run(kind, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "seed.db")
			base, err := Open(root)
			s01StoreCheck(t, err)
			t.Cleanup(func() { _ = base.Close() })
			original := runtimeV2Recipe(t, "1", 0)
			s01StoreCheck(t, base.PutRecipeLineage(t.Context(), original))
			next := runtimeV2Recipe(t, "2", 2)
			material := materializationForState(t, string(original.Root().ID()), "owned-material", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
			call := func(s *Store) error {
				if kind == "lineage" {
					return s.PutRecipeLineage(t.Context(), next)
				}
				return s.PutMaterialization(t.Context(), material)
			}
			snapshot := filepath.Join(t.TempDir(), "before-write.db")
			_, err = base.db.Exec("VACUUM INTO ?", snapshot)
			s01StoreCheck(t, err)
			open := func(t *testing.T) (*Store, *s01StoreWriteConnector, *sql.DB) {
				t.Helper()
				file := filepath.Join(t.TempDir(), "case.db")
				// SQLite produces each copy itself; no journal row or schema guard is
				// synthesized, disabled or regenerated from expected product results.
				source, err := sql.Open("sqlite", snapshot)
				s01StoreCheck(t, err)
				_, err = source.Exec("VACUUM INTO ?", file)
				s01StoreCheck(t, err)
				s01StoreCheck(t, source.Close())
				c := &s01StoreWriteConnector{s01StoreConnector: s01StoreConnector{path: file}}
				db := sql.OpenDB(c)
				t.Cleanup(func() { _ = db.Close() })
				s, err := New(db)
				s01StoreCheck(t, err)
				s.now = func() time.Time { return time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC) }
				peer, err := sql.Open("sqlite", file)
				s01StoreCheck(t, err)
				t.Cleanup(func() { _ = peer.Close() })
				return s, c, peer
			}
			s, c, peer := open(t)
			before := s01StoreInventory(t, peer)
			c.active = true
			s01StoreCheck(t, call(s))
			c.active = false
			committed := s01StoreInventory(t, peer)
			if reflect.DeepEqual(before, committed) {
				t.Fatal("positive writer made no durable change")
			}
			// Existing restart/lineage/materialization controls define exact canonical
			// values. This matrix also checks the committed identity independently.
			var states, observations, materials, components int
			s01StoreCheck(t, peer.QueryRow("SELECT count(*) FROM runtime_v2_states").Scan(&states))
			s01StoreCheck(t, peer.QueryRow("SELECT count(*) FROM runtime_v2_provenance_observations").Scan(&observations))
			s01StoreCheck(t, peer.QueryRow("SELECT count(*) FROM runtime_v2_materializations").Scan(&materials))
			s01StoreCheck(t, peer.QueryRow("SELECT count(*) FROM runtime_v2_materialization_components").Scan(&components))
			if kind == "lineage" && (states != 3 || observations != 4 || materials != 0 || components != 0) || kind == "materialization" && (states != 1 || observations != 1 || materials != 1 || components != 1) {
				t.Fatal("positive writer stored partial generation", states, observations, materials, components)
			}
			s01StoreCheck(t, call(s))
			sequence, advance := "runtime_v2_provenance_observations", 3
			if kind == "materialization" {
				sequence, advance = "runtime_v2_materializations", 1
			}
			if !reflect.DeepEqual(s01StoreSequenceAdvance(t, committed, sequence, advance), s01StoreInventory(t, peer)) {
				t.Fatal("idempotent writer changed immutable generation")
			}
			for index, query := range c.reads {
				for _, mode := range []string{"query", "stream", "scan"} {
					t.Run(fmt.Sprintf("read_%02d/%s", index+1, mode), func(t *testing.T) {
						s, c, peer := open(t)
						before := s01StoreInventory(t, peer)
						c.active, c.failAt, c.mode = true, index+1, mode
						err := call(s)
						c.active = false
						if err == nil || c.hits != 1 || len(c.reads) != index+1 || c.reads[index] != query {
							t.Fatal("unreadable owner admitted write", err, c.hits)
						}
						if !reflect.DeepEqual(before, s01StoreInventory(t, peer)) {
							t.Fatal("read refusal left partial generation")
						}
					})
				}
			}
			for index, query := range c.writes {
				t.Run(fmt.Sprintf("statement_%02d", index+1), func(t *testing.T) {
					s, c, peer := open(t)
					before := s01StoreInventory(t, peer)
					c.active, c.abortAt = true, index+1
					err := call(s)
					c.active = false
					if err == nil || c.aborts != 1 || len(c.writes) != index+1 || c.writes[index] != query {
						t.Fatal("statement ABORT missed reached writer", err, c.aborts)
					}
					if !reflect.DeepEqual(before, s01StoreInventory(t, peer)) {
						t.Fatal("ABORT left partial generation")
					}
				})
			}
			t.Run("real-commit-lost-reply", func(t *testing.T) {
				s, c, peer := open(t)
				c.active, c.commitLost = true, true
				err := call(s)
				c.active = false
				if err == nil || c.commits != 1 {
					t.Fatal("lost commit response became false acceptance", err, c.commits)
				}
				// The complete generation really committed. The API still returns an
				// error; this test does not claim same-borrower settlement (#172).
				if !reflect.DeepEqual(committed, s01StoreInventory(t, peer)) {
					t.Fatal("lost reply did not retain the exact complete generation")
				}
			})
		})
	}
}

// SQLite AUTOINCREMENT consumes a sequence value even for ON CONFLICT DO
// NOTHING. Logical idempotence preserves every owned row, while the exact
// documented sequence advancement remains checked rather than ignored.
func s01StoreSequenceAdvance(t *testing.T, before map[string]string, table string, advance int) map[string]string {
	t.Helper()
	want := make(map[string]string, len(before))
	for name, raw := range before {
		want[name] = raw
	}
	var records []string
	matched := 0
	for _, line := range strings.Split(before["sqlite_sequence"], "\n") {
		if line == "" {
			continue
		}
		var row []any
		s01StoreCheck(t, json.Unmarshal([]byte(line), &row))
		if row[0] == table {
			row[1] = row[1].(float64) + float64(advance)
			matched++
		}
		raw, err := json.Marshal(row)
		s01StoreCheck(t, err)
		records = append(records, string(raw))
	}
	if matched != 1 {
		t.Fatal("sequence owner missing")
	}
	sort.Strings(records)
	want["sqlite_sequence"] = strings.Join(records, "\n")
	return want
}
