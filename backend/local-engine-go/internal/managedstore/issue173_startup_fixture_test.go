package managedstore

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	storesqlite "github.com/sqlrs/engine-local/internal/store/sqlite"
	modernsqlite "modernc.org/sqlite"
)

var searchPreflightDriverSequence atomic.Uint64

// searchPreflightCurrentStore reserves real identity metadata and admits real
// captured source bytes in the current coordinated store. The independent psql
// history never acquires a fabricated LB lease. E13 / SP16 and component §5.
func searchPreflightCurrentStore(t *testing.T, admitGuard bool) *sql.DB {
	t.Helper()
	ctx := context.Background()
	// Publishing source roots rejects symlink ancestors. Resolve the host temp
	// alias before constructing the real source fixture (E13 / SP16).
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "seed.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	format, err := Initialize(ctx, db, func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	store, err := storesqlite.New(db)
	if err != nil {
		t.Fatal(err)
	}
	service, err := managedidentity.NewService(store)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := managedidentity.NewOwner(service, format.DomainRef, strings.Repeat("b", 64))
	if err != nil {
		t.Fatal(err)
	}
	image := "postgres@sha256:" + strings.Repeat("a", 64)
	selection, err := owner.ResolveBase(ctx, "sha256:"+strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(root, "source")
	if err := os.MkdirAll(project, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "master.xml"), []byte(`<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"/>`), 0600); err != nil {
		t.Fatal(err)
	}
	sources := inputbundle.Store{Root: filepath.Join(root, "bundles")}
	bundle, err := sources.PublishRoots(ctx, []inputbundle.MountedRoot{{Path: "project", Source: project}})
	if err != nil {
		t.Fatal(err)
	}
	q, err := queue.New(db)
	if err != nil {
		t.Fatal(err)
	}
	request := searchPreflightRequest(t, image, json.RawMessage(`1`))
	job := queue.JobRecord{JobID: "guard-job", PrepareKind: "lb", Status: "queued", Purpose: "prepare", ImageID: image, ResolvedImageID: image, LineageRef: selection.LineageRef, IdentityDigest: selection.IdentityDigest, CreatedAt: "2026-10-28T00:00:00Z", RequestJSON: &request}
	if admitGuard {
		if err := q.AdmitLiquibaseJob(ctx, job, "latest", bundle.ManifestDigest); err != nil {
			t.Fatal(err)
		}
	}
	psql := `{"prepare_kind":"psql","psql_args":["-c","select 1"]}`
	if err := q.CreateJob(ctx, queue.JobRecord{JobID: "psql-history", PrepareKind: "psql", Status: "queued", ImageID: image, ResolvedImageID: image, LineageRef: selection.LineageRef, IdentityDigest: selection.IdentityDigest, CreatedAt: "2026-10-28T00:00:00Z", RequestJSON: &psql}); err != nil {
		t.Fatal(err)
	}
	return db
}

func finalizationSnapshotData(t *testing.T, db *sql.DB, originalColumns map[string][]string) map[string][]string {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	result := map[string][]string{}
	for _, table := range tables {
		projection := "*"
		if columns := originalColumns[table]; len(columns) > 0 {
			quoted := make([]string, len(columns))
			for i, column := range columns {
				quoted[i] = `"` + strings.ReplaceAll(column, `"`, `""`) + `"`
			}
			projection = strings.Join(quoted, ",")
		}
		rows, err := db.Query(`SELECT ` + projection + ` FROM "` + strings.ReplaceAll(table, `"`, `""`) + `"`)
		if err != nil {
			t.Fatal(err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		if len(originalColumns[table]) == 0 {
			originalColumns[table] = append([]string(nil), columns...)
		}
		result[table] = nil
		for rows.Next() {
			values := make([]any, len(columns))
			pointers := make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := rows.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(values)
			if err != nil {
				t.Fatal(err)
			}
			result[table] = append(result[table], string(encoded))
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		sort.Strings(result[table])
	}
	return result
}

func completeCatalogForMigrationTest(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT name,coalesce(sql,'') FROM sqlite_master ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	catalog := map[string]string{}
	for rows.Next() {
		var name, ddl string
		if err := rows.Scan(&name, &ddl); err != nil {
			t.Fatal(err)
		}
		catalog[name] = ddl
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return catalog
}

// The delegating observer never invents a SQLite response or prevents writes.
// Therefore a rolled-back migration cannot masquerade as pre-DDL rejection.
type finalizationPreflightAuditDriver struct {
	writes    []string
	readFault string
	injected  bool
}

func (d *finalizationPreflightAuditDriver) Open(name string) (driver.Conn, error) {
	c, err := (&modernsqlite.Driver{}).Open(name)
	if err != nil {
		return nil, err
	}
	return &finalizationPreflightAuditConn{Conn: c, audit: d}, nil
}

type finalizationPreflightAuditConn struct {
	driver.Conn
	audit *finalizationPreflightAuditDriver
}

var finalizationWriteStatement = regexp.MustCompile(`(?im)(^|;)\s*(?:--[^\r\n]*(?:\r?\n|$)\s*)*(CREATE|ALTER|DROP|INSERT|UPDATE|DELETE|REPLACE|REINDEX|VACUUM)\b`)

func (c *finalizationPreflightAuditConn) observe(query string) {
	if finalizationWriteStatement.MatchString(query) {
		summary := strings.Join(strings.Fields(query), " ")
		if len(summary) > 120 {
			summary = summary[:120]
		}
		c.audit.writes = append(c.audit.writes, summary)
	}
}

func (c *finalizationPreflightAuditConn) BeginTx(ctx context.Context, options driver.TxOptions) (driver.Tx, error) {
	return c.Conn.(driver.ConnBeginTx).BeginTx(ctx, options)
}

func (c *finalizationPreflightAuditConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.observe(query)
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}

func (c *finalizationPreflightAuditConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.observe(query)
	if !c.audit.injected && c.audit.readFault != "" {
		matches := (c.audit.readFault == "marker" && strings.Contains(query, "name='prepare_liquibase_finalization_store_format'")) ||
			(c.audit.readFault == "jobs_table" && strings.Contains(query, "name='prepare_jobs'")) ||
			(c.audit.readFault == "unfinished_jobs" && strings.Contains(query, "SELECT EXISTS(SELECT 1 FROM prepare_jobs")) ||
			(c.audit.readFault == "instance_owner" && strings.Contains(query, "FROM instances i") && strings.Contains(query, "instance_access"))
		if matches {
			c.audit.injected = true
			return nil, errors.New("injected pre-DDL read failure")
		}
	}
	return c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
}

func (c *finalizationPreflightAuditConn) Prepare(query string) (driver.Stmt, error) {
	c.observe(query)
	return c.Conn.Prepare(query)
}

func (c *finalizationPreflightAuditConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	c.observe(query)
	return c.Conn.(driver.ConnPrepareContext).PrepareContext(ctx, query)
}
