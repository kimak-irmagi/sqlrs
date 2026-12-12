package prepare

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

var errSearchRollbackReply = errors.New("rollback response unavailable after real rollback")

// searchRollbackConnector adds only a rollback-response cut to the existing
// semantic SQLite adapter. The underlying rollback really runs; this does not
// simulate a rollback refused before effect or uncertain committed writes.
type searchRollbackConnector struct {
	publicationBoundaryConnector
	loseReply, observed, completed bool
}

func (c *searchRollbackConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.publicationBoundaryConnector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &searchRollbackConn{publicationBoundaryConn: conn.(*publicationBoundaryConn), owner: c}, nil
}

type searchRollbackConn struct {
	*publicationBoundaryConn
	owner *searchRollbackConnector
}

func (c *searchRollbackConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *searchRollbackConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	tx, err := c.publicationBoundaryConn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &searchRollbackTx{Tx: tx, owner: c.owner}, nil
}

type searchRollbackTx struct {
	driver.Tx
	owner *searchRollbackConnector
}

func (t *searchRollbackTx) Rollback() error {
	err := t.Tx.Rollback()
	if t.owner.fault.enabled && t.owner.fault.fired {
		t.owner.observed, t.owner.completed = true, err == nil
		if t.owner.loseReply {
			return errors.Join(err, errSearchRollbackReply)
		}
	}
	return err
}

// searchRollbackAdmission records the actual published bundle locator passed
// into the real queue transaction. It neither replaces publication nor invents
// a lease, successful admission, or an externally running executor.
type searchRollbackAdmission struct {
	*queue.SQLiteStore
	bundle string
}

func (q *searchRollbackAdmission) AdmitLiquibaseJob(ctx context.Context, job queue.JobRecord, tag, bundle string) error {
	q.bundle = bundle
	return q.SQLiteStore.AdmitLiquibaseJob(ctx, job, tag, bundle)
}

// TestLiquibaseSearchPathAdmissionRollbackDiagnostics covers the rollback
// response-loss portion of F6 in liquibase-search-path-tests.md §7. Each primary
// failure has a successful-rollback control; both diagnostics must survive the
// combined case. Physical rollback is independently observed, not inferred
// from the error. Actual source bytes and an unrelated sentinel must survive.
func TestLiquibaseSearchPathAdmissionRollbackDiagnostics(t *testing.T) {
	for _, primary := range []string{"after_job_write", "lease_authority_read", "after_lease_write"} {
		for _, loseReply := range []bool{false, true} {
			name := primary + "/rollback_ok"
			if loseReply {
				name = primary + "/rollback_reply_lost"
			}
			t.Run(name, func(t *testing.T) {
				ctx := context.Background()
				m, base, db, _, _ := managedExecutionFixture(t)
				if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
					t.Fatal(err)
				}
				truth := m.queue.(*queue.SQLiteStore)
				project := filepath.Join(m.stateStoreRoot, "rollback-source")
				if err := os.MkdirAll(project, 0700); err != nil {
					t.Fatal(err)
				}
				const content = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="rollback" author="sqlrs"><sql>select 1601;</sql></changeSet></databaseChangeLog>`
				if err := os.WriteFile(filepath.Join(project, "master.xml"), []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
				sentinel := filepath.Join(m.stateStoreRoot, "unrelated-sentinel")
				if err := os.WriteFile(sentinel, []byte("keep unrelated bytes"), 0600); err != nil {
					t.Fatal(err)
				}
				m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "rollback-bundles")}}
				prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: []string{"update", "--changelog-file", filepath.Join(project, "master.xml")}})
				if err != nil {
					t.Fatal(err)
				}
				fault := &publicationBoundaryFault{kind: "exec-after", match: func(query string, _ []driver.NamedValue) bool {
					return strings.Contains(query, "INSERT INTO prepare_jobs")
				}}
				if primary == "after_lease_write" {
					fault.match = func(query string, _ []driver.NamedValue) bool {
						return strings.Contains(query, "INSERT INTO prepare_artifact_leases")
					}
				} else if primary == "lease_authority_read" {
					fault.kind = "query"
					fault.match = func(query string, _ []driver.NamedValue) bool {
						return strings.Contains(query, "FROM sqlite_master") && strings.Contains(query, "liquibase_artifact_leases") && strings.Contains(query, "prepare_artifact_leases")
					}
				}
				connector := &searchRollbackConnector{publicationBoundaryConnector: publicationBoundaryConnector{path: filepath.Join(m.stateStoreRoot, "state.db"), fault: fault}, loseReply: loseReply}
				writerDB := sql.OpenDB(connector)
				writerDB.SetMaxOpenConns(1)
				t.Cleanup(func() { _ = writerDB.Close() })
				writer, err := queue.New(writerDB)
				if err != nil {
					t.Fatal(err)
				}
				capture := &searchRollbackAdmission{SQLiteStore: writer}
				m.queue = capture
				job := queue.JobRecord{JobID: "rollback-admission", PrepareKind: "lb", Status: "queued", Purpose: "prepare", SnapshotMode: "always", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
				fault.enabled = true
				admitErr := m.admitContainerLiquibase(ctx, job, prepared)
				fault.enabled = false
				if !fault.fired || !connector.observed || !connector.completed {
					t.Fatal("required primary failure and real successful rollback were not both reached")
				}
				if !errors.Is(admitErr, errPublicationBoundary) {
					t.Error("original admission error lost", admitErr)
				}
				if errors.Is(admitErr, errSearchRollbackReply) != loseReply {
					t.Error("rollback diagnostic lost or invented", admitErr)
				}
				if _, found, err := truth.GetJob(ctx, job.JobID); err != nil || found {
					t.Error("proved rollback left a job", found, err)
				}
				if _, found, err := truth.GetLiquibaseJobBinding(ctx, job.JobID); err != nil || found {
					t.Error("proved rollback left a source selector", found, err)
				}
				var leases, tasks, attempts int
				if err := db.QueryRow(`SELECT
(SELECT count(*) FROM prepare_artifact_leases WHERE owner_kind='job' AND owner_id=?),
(SELECT count(*) FROM prepare_tasks WHERE job_id=?),
(SELECT count(*) FROM prepare_step_attempts WHERE job_id=?)`, job.JobID, job.JobID, job.JobID).Scan(&leases, &tasks, &attempts); err != nil || leases != 0 || tasks != 0 || attempts != 0 {
					t.Error("proved rollback left ownership/execution intent", leases, tasks, attempts, err)
				}
				ref := inputbundle.BundleRef{ManifestDigest: capture.bundle}
				manifest, err := m.containerLiquibase.Sources.ReadManifest(ref)
				if err != nil || len(manifest.Files) != 1 {
					t.Fatal("published source locator/manifest lost", err)
				}
				probe := filepath.Join(t.TempDir(), "verified-source-copy")
				if err := m.containerLiquibase.Sources.Materialize(ctx, ref, probe); err != nil {
					t.Fatal("published bytes no longer recoverable", err)
				}
				if data, err := os.ReadFile(filepath.Join(probe, filepath.FromSlash(manifest.Files[0].Path))); err != nil || string(data) != content {
					t.Error("published source bytes changed", err)
				}
				if data, err := os.ReadFile(sentinel); err != nil || string(data) != "keep unrelated bytes" {
					t.Error("unrelated file removed/changed", err)
				}
			})
		}
	}
}
