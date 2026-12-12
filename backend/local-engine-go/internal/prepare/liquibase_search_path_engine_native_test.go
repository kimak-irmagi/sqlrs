//go:build liquibase_search_path_native

package prepare

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sqlrs/engine-local/internal/prepare/driverbundle"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// searchEngineCaptureObservation retains only the native verifier error, never
// stream bytes. It helps distinguish unavailable local access from a resource
// lookup or a failed Liquibase command; all Docker/proof behavior is delegated.
type searchEngineCaptureObservation struct {
	*mainPathNativeRuntime
	captureError   error
	sessionCreates []string
}

func (r *searchEngineCaptureObservation) ReadCompleteLiquibaseOutput(ctx context.Context, name, id, dir string, identity engineRuntime.CaptureIdentity, limit int64) (engineRuntime.CompleteCapture, error) {
	output, err := r.DockerRuntime.ReadCompleteLiquibaseOutput(ctx, name, id, dir, identity, limit)
	r.captureError = err
	return output, err
}

// searchEngineNativeFixture reuses the real engine/access/session wiring, but
// fixes the already inspected public 5.0.4 image and standard verified JDBC.
// It has no opt-out/skip branch and owns all temporary state and containers.
// searchEngineNativeState extends the current complete normal service only
// with independent observations; it grants no recovery continuation authority.
type searchEngineNativeState struct {
	mainPathNativeFixture
	project string
	db      *sql.DB
	rt      *searchEngineCaptureObservation
}

// CreateContainer preserves the original exact reusable-session create count.
func (r *searchEngineCaptureObservation) CreateContainer(ctx context.Context, request engineRuntime.RunRequest) (string, error) {
	if request.Labels["sqlrs.liquibase.session"] != "" {
		r.sessionCreates = append(r.sessionCreates, request.Name)
	}
	return r.mainPathNativeRuntime.CreateContainer(ctx, request)
}

func searchEngineNativeFixture(t *testing.T) *searchEngineNativeState {
	t.Helper()
	jar, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "dist", "deps", driverbundle.DriverFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SQLRS_JDBC_JAR_PATH", jar)
	if os.Getenv("SQLRS_LIQUIBASE_DOCKER_E2E") != "1" {
		t.Fatal("explicit native Docker prerequisites are required")
	}
	base := newMainPathNativeFixture(t)
	observer := &searchEngineCaptureObservation{mainPathNativeRuntime: base.rt}
	f := &searchEngineNativeState{mainPathNativeFixture: base, project: base.req.WorkDir, db: base.rt.db, rt: observer}
	f.m.runtime = observer
	digest := "sha256:89efc0141afc7c7afe8df1b8fecf30a755da2e29a55e259c3dadd24adc9aea11"
	f.m.containerLiquibase.Images = &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "5.0.4", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: digest, DigestRef: "liquibase/liquibase@" + digest}}
	searchEngineWriteFixture(t, f.project, 0700, 0600)
	f.req.LiquibaseArgs = []string{"--search-path", "db,shared", "--changelog-file", "master.xml", "update"}
	return f
}

// searchEngineWriteFixture shares only fixed input bytes, not product parsing,
// binding or materialization. The independent reference has a readable mounted
// leaf beneath its private test parent; engine inputs remain owner-private.
func searchEngineWriteFixture(t *testing.T, project string, dirMode, fileMode os.FileMode) {
	t.Helper()
	wrap := func(body string) string {
		return `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="http://www.liquibase.org/xml/ns/dbchangelog https://www.liquibase.org/xml/ns/dbchangelog/dbchangelog-latest.xsd">` + body + `</databaseChangeLog>`
	}
	files := map[string]string{
		"db/master.xml":        wrap(`<include file="parts/schema.xml" relativeToChangelogFile="true"/><include file="data.xml" relativeToChangelogFile="false"/><changeSet id="finish" author="sqlrs"><sql>INSERT INTO sqlrs_search_path_probe VALUES(2);</sql></changeSet>`),
		"db/parts/schema.xml":  strings.Replace(wrap(`<changeSet id="schema" author="sqlrs"><sql>CREATE TABLE sqlrs_search_path_probe(id integer PRIMARY KEY);</sql></changeSet>`), `<databaseChangeLog `, `<databaseChangeLog logicalFilePath="stable/schema.xml" `, 1),
		"shared/data.xml":      strings.Replace(wrap(`<changeSet id="data" author="sqlrs"><sqlFile path="rows.sql" relativeToChangelogFile="false"/></changeSet>`), `<databaseChangeLog `, `<databaseChangeLog logicalFilePath="stable/data.xml" `, 1),
		"shared/rows.sql":      "INSERT INTO sqlrs_search_path_probe VALUES(1);\n",
		"outside.xml":          wrap(`<changeSet id="outside" author="sqlrs"><sql>CREATE TABLE must_not_apply_outside_root(id integer);</sql></changeSet>`),
		"reference.properties": "",
	}
	for name, body := range files {
		path := filepath.Join(project, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), fileMode); err != nil {
			t.Fatal(err)
		}
	}
}

// searchEngineJournal reads real DATABASECHANGELOG and schema/data, never
// fabricating checksums from command success. Its result is also compared with
// the independent native DB journal, not merely a checksum-format pattern.
func searchEngineJournal(t *testing.T, ctx context.Context, dsn string) [][]string {
	t.Helper()
	conn, err := pgconn.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	rows, err := conn.Exec(ctx, `SELECT filename,id,author,md5sum FROM databasechangelog ORDER BY orderexecuted; SELECT count(*),sum(id) FROM sqlrs_search_path_probe; SELECT data_type FROM information_schema.columns WHERE table_schema='public' AND table_name='sqlrs_search_path_probe' AND column_name='id';`).ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatal("real Liquibase journal/schema unreadable", err)
	}
	want := [][]string{{"stable/schema.xml", "schema", "sqlrs"}, {"stable/data.xml", "data", "sqlrs"}, {"master.xml", "finish", "sqlrs"}}
	if len(rows[0].Rows) != len(want) {
		t.Fatal("wrong journal row count", len(rows[0].Rows))
	}
	var result [][]string
	checksum := regexp.MustCompile(`^9:[0-9a-f]{32}$`)
	for i, row := range rows[0].Rows {
		var actual []string
		for _, value := range row {
			actual = append(actual, string(value))
		}
		if len(actual) != 4 || !reflect.DeepEqual(actual[:3], want[i]) || !checksum.MatchString(actual[3]) {
			t.Errorf("wrong ordered identity/checksum: %q", actual)
		}
		result = append(result, actual)
	}
	if len(rows[1].Rows) != 1 || string(rows[1].Rows[0][0]) != "2" || string(rows[1].Rows[0][1]) != "3" || len(rows[2].Rows) != 1 || string(rows[2].Rows[0][0]) != "integer" {
		t.Fatal("prepared schema or row content differs from the fixture")
	}
	return result
}

// TestLiquibaseSearchPathEngineNative prepares D01/D02's product-side journal,
// warm cache and runtime-reuse checks, plus D03's before-apply refusal. It does
// not claim the remaining mount/UID/private-parent or D04-D08 gates complete.
func TestLiquibaseSearchPathEngineNative(t *testing.T) {
	var nativeJournal [][]string
	var nativePostgresImage string
	referenceOK := t.Run("native_reference", func(t *testing.T) {
		project := filepath.Join(t.TempDir(), "reference-project")
		searchEngineWriteFixture(t, project, 0755, 0644)
		nativeJournal, nativePostgresImage = searchEngineReferenceDatabase(t, project)
	})
	for _, name := range []string{"D01_relative_nested_chain", "D02_eligible_absolute", "D03_outside_root"} {
		t.Run(name, func(t *testing.T) {
			if !referenceOK {
				t.Fatal("independent native DB prerequisite failed; product comparison not qualified")
			}
			if len(nativeJournal) != 3 || nativePostgresImage == "" {
				t.Fatal("native_reference must be selected together with the product comparison")
			}
			f := searchEngineNativeFixture(t)
			if name == "D02_eligible_absolute" {
				f.req.LiquibaseArgs = []string{"--search-path", "db,shared", "--changelog-file", filepath.Join(f.project, "db", "master.xml"), "update"}
			}
			if name == "D03_outside_root" {
				f.req.LiquibaseArgs = []string{"--search-path", "db,shared", "--changelog-file", filepath.Join(f.project, "outside.xml"), "update"}
			}
			accepted, err := f.m.Submit(f.ctx, f.req)
			if name == "D03_outside_root" {
				// Refusal may be synchronous validation or a saved terminal
				// validation outcome; the contract requires no apply, not a
				// particular scheduling choice for reporting the refusal.
				if err != nil {
					var validation ValidationError
					if !errors.As(err, &validation) || validation.Code != "invalid_argument" {
						t.Error("outside-root result was not an input refusal", err)
					}
				} else {
					status, found := f.m.Get(accepted.JobID)
					if !found || status.Status != StatusFailed || status.Error == nil || status.Error.Code != "invalid_argument" {
						t.Error("outside-root job was not refused before apply")
					}
				}
				if len(f.rt.runners) != 0 || len(f.rt.sessionCreates) != 0 {
					t.Error("outside-root refusal followed SQL/session work")
				}
				return
			}
			if err != nil {
				t.Fatal("nested resource prepare was not admitted", err)
			}
			status, found := f.m.Get(accepted.JobID)
			if !found || status.Status != StatusSucceeded || status.Result == nil {
				if observer, ok := f.m.runtime.(*searchEngineCaptureObservation); ok && observer.captureError != nil {
					t.Logf("native capture verifier failure: permission=%t error_type=%T", errors.Is(observer.captureError, os.ErrPermission), observer.captureError)
				}
				t.Fatalf("nested prepare did not finish: status=%s problem=%+v", status.Status, status.Error)
			}
			instance, exists, err := f.m.store.GetInstance(f.ctx, status.Result.InstanceID)
			if err != nil || !exists || instance.RuntimeID == nil {
				t.Fatal("published product DB lacks its physical identity", err)
			}
			actualImage, err := runDockerE2ECommand(f.ctx, "inspect", "--format={{.Image}}", *instance.RuntimeID)
			if err != nil || strings.TrimSpace(string(actualImage)) != nativePostgresImage {
				t.Fatal("native/product PostgreSQL images differ; comparison unqualified", err)
			}
			if len(f.rt.runners) != 3 || len(f.rt.databases) != 3 || len(f.rt.sessionCreates) != 1 {
				t.Fatal("three changes did not use exactly one reusable session", len(f.rt.runners), len(f.rt.sessionCreates))
			}
			for i := 1; i < 3; i++ {
				if f.rt.runners[i] != f.rt.runners[0] || f.rt.databases[i] != f.rt.databases[0] {
					t.Error("normal prepare recreated a Liquibase/DB container")
				}
			}
			journal := searchEngineJournal(t, f.ctx, status.Result.DSN)
			if !reflect.DeepEqual(journal, nativeJournal) {
				t.Error("product ordered identities/checksums differ from the independent native DB")
			}
			initialInvocations := len(f.rt.runners)
			warm, err := f.m.Submit(f.ctx, f.req)
			if err != nil {
				t.Fatal(err)
			}
			cached, found := f.m.Get(warm.JobID)
			if !found || cached.Status != StatusSucceeded || cached.Result == nil || len(f.rt.runners) != initialInvocations {
				t.Fatal("warm prepare reapplied SQL or did not complete")
			}
			if !reflect.DeepEqual(journal, searchEngineJournal(t, f.ctx, cached.Result.DSN)) {
				t.Error("warm result changed ordered journal/checksums")
			}
			assertSuccessfulLiquibaseContainerRetirement(t, f)
		})
	}
}
