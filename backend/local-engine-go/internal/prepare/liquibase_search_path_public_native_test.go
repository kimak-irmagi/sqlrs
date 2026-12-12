//go:build liquibase_search_path_native

package prepare

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// These are unchanged existing public oracles plus immutable Git-blob manifests.
// SP22: liquibase-search-path-tests.md sections 3 and 9.
//
//go:embed testdata/issue173-public/*
var publicSearchEvidence embed.FS

type publicSearchSpec struct {
	name, input, commit, version, image, database, changelog, oracle string
	steps                                                            int
}

type publicSearchManifest struct {
	Commit string `json:"commit"`
	Files  map[string]struct {
		GitBlob string `json:"gitBlob"`
		SHA256  string `json:"sha256"`
		Size    int    `json:"size"`
	} `json:"files"`
}

// publicSearchCopy verifies each original Git blob before an owned copy, without
// checking out or executing any upstream program. Original sources stay read-only.
func publicSearchCopy(t *testing.T, spec publicSearchSpec, target string, mode fs.FileMode) {
	t.Helper()
	root := os.Getenv("SQLRS_SEARCH_PATH_PUBLIC_INPUTS")
	if !filepath.IsAbs(root) {
		t.Fatal("absolute immutable public-fixture inputs required")
	}
	data, err := publicSearchEvidence.ReadFile("testdata/issue173-public/" + spec.input + ".manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest publicSearchManifest
	if err := json.Unmarshal(data, &manifest); err != nil || manifest.Commit != spec.commit || len(manifest.Files) == 0 {
		t.Fatal("public fixture manifest differs", err)
	}
	source := filepath.Join(root, spec.input)
	seen := 0
	err = filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("public fixture link")
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		want, ok := manifest.Files[rel]
		if !ok || !entry.Type().IsRegular() {
			return fmt.Errorf("unlisted/nonregular public fixture")
		}
		bytes, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		blob := sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(bytes))), bytes...))
		sum := sha256.Sum256(bytes)
		if len(bytes) != want.Size || hex.EncodeToString(blob[:]) != want.GitBlob || hex.EncodeToString(sum[:]) != want.SHA256 {
			return fmt.Errorf("public fixture bytes differ: %s", rel)
		}
		out := filepath.Join(target, filepath.FromSlash(rel))
		within, err := filepath.Rel(target, out)
		if err != nil || within == ".." || strings.HasPrefix(within, ".."+string(filepath.Separator)) || filepath.IsAbs(within) {
			return fmt.Errorf("public fixture coordinate escapes")
		}
		if err := os.MkdirAll(filepath.Dir(out), mode); err != nil {
			return err
		}
		if err := os.WriteFile(out, bytes, mode&0666); err != nil {
			return err
		}
		seen++
		return nil
	})
	if err != nil || seen != len(manifest.Files) {
		t.Fatal("public fixture copy incomplete", err, seen, len(manifest.Files))
	}
}

// publicSearchSQL retains the checked-in full schema/checksum oracle. Its former
// psql routing line is removed because both owned databases are named postgres.
func publicSearchSQL(t *testing.T, spec publicSearchSpec) (string, string, string) {
	t.Helper()
	data, err := publicSearchEvidence.ReadFile("testdata/issue173-public/" + spec.input + ".sql")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "\\c ") {
			lines = append(lines, line)
		}
	}
	want, err := publicSearchEvidence.ReadFile("testdata/issue173-public/" + spec.oracle + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	var raw []string
	for _, line := range strings.Split(strings.TrimSpace(string(want)), "\n") {
		p := strings.Split(strings.TrimSpace(line), "|")
		if len(p) == 8 && (p[0] == "change" || p[0] == "changelog") {
			raw = append(raw, strings.Join([]string{p[4], p[2], p[3], p[5]}, "|"))
		}
	}
	if len(raw) != spec.steps {
		t.Fatal("fixed oracle has wrong public changeset count", len(raw))
	}
	return strings.Join(lines, "\n"), strings.TrimSpace(strings.ReplaceAll(string(want), "\r\n", "\n")), strings.Join(raw, "\n")
}

const publicSearchSeedRows = `SELECT id,login,activated,lang_key FROM jhi_user ORDER BY id; SELECT name FROM jhi_authority ORDER BY name; SELECT user_id,authority_name FROM jhi_user_authority ORDER BY user_id,authority_name;`

const publicSearchRawJournal = `SELECT filename,id,author,md5sum FROM databasechangelog ORDER BY orderexecuted;`

// publicSearchReference uses direct native Liquibase on a separate exact-ID DB.
// It shares only public source bytes and fixed expected oracles with the engine.
func publicSearchReference(t *testing.T, spec publicSearchSpec, empty bool) (string, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	project := filepath.Join(t.TempDir(), "reference")
	publicSearchCopy(t, spec, project, 0755)
	args := publicSearchArgs(t, spec, project, empty)
	jar, err := filepath.Abs(os.Getenv("SQLRS_JDBC_JAR_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	db := searchReferenceContainer(t, ctx, []string{"--network=none", "--env=POSTGRES_HOST_AUTH_METHOD=trust", spec.database})
	if _, err := runDockerE2ECommand(ctx, "start", db); err != nil {
		t.Fatal(err)
	}
	ready, cancelReady := context.WithTimeout(ctx, 60*time.Second)
	defer cancelReady()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		if _, err := runDockerE2ECommand(ready, "exec", db, "pg_isready", "-h", "127.0.0.1", "-U", "postgres"); err == nil {
			break
		}
		select {
		case <-ready.Done():
			t.Fatal("public reference DB unavailable")
		case <-ticker.C:
		}
	}
	command := []string{"--network=container:" + db, "--user=1001:1001", "--env=LIQUIBASE_ANALYTICS_ENABLED=false", "--entrypoint=/liquibase/liquibase", "--workdir=/reference/project", "--mount", "type=bind,source=" + project + ",target=/reference/project,readonly", "--mount", "type=bind,source=" + jar + ",target=/reference-driver/postgresql.jar,readonly", spec.image, "--show-banner=false", "--log-level=off", "--classpath=/reference-driver/postgresql.jar", "--url=jdbc:postgresql://127.0.0.1:5432/postgres", "--username=postgres"}
	if empty {
		for i, arg := range args {
			if strings.HasPrefix(arg, "--defaults-file=") {
				args[i] = "--defaults-file=/reference/project/search.properties"
			}
		}
	}
	runner := searchReferenceContainer(t, ctx, append(command, args...))
	if _, err := runDockerE2ECommand(ctx, "start", "--attach", runner); err != nil {
		t.Fatalf("public native update failed: %v", err)
	}
	query, want, rawWant := publicSearchSQL(t, spec)
	read := func(sql string) string {
		out, err := runDockerE2ECommand(ctx, "exec", db, "psql", "-X", "-U", "postgres", "-d", "postgres", "-At", "-F", "|", "-v", "ON_ERROR_STOP=1", "-c", sql)
		if err != nil {
			t.Fatalf("public native oracle unavailable: %T", err)
		}
		return strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n"))
	}
	actual, raw := read(query), read(publicSearchRawJournal)
	if spec.input == "jhipster" && read(publicSearchSeedRows) != "1|admin|t|en\n2|user|t|en\nROLE_ADMIN\nROLE_USER\n1|ROLE_ADMIN\n1|ROLE_USER\n2|ROLE_USER" {
		t.Fatal("public native seed data differs")
	}
	if actual != want || raw != rawWant {
		t.Fatal("public native schema/checksum/raw resource identity differs from fixed oracle")
	}
	image, err := runDockerE2ECommand(ctx, "inspect", "--format={{.Image}}", db)
	if err != nil {
		t.Fatal(err)
	}
	return actual, raw, strings.TrimSpace(string(image))
}

// publicSearchArgs rotates explicit roots and empty CLI inheritance without
// editing upstream changelogs. The only generated file belongs to this fixture.
func publicSearchArgs(t *testing.T, spec publicSearchSpec, project string, empty bool) []string {
	t.Helper()
	args := []string{"--search-path=.", "--changelog-file=" + spec.changelog}
	if empty {
		path := filepath.Join(project, "search.properties")
		if err := os.WriteFile(path, []byte("liquibase.searchPath=.\n"), 0644); err != nil {
			t.Fatal(err)
		}
		args[0] = "--search-path="
		args = append(args, "--defaults-file="+path)
	}
	// context-filter is command-scoped in the pinned 5.0.3 CLI.
	args = append(args, "update")
	if spec.input == "jhipster" {
		args = append(args, "--context-filter=prod")
	}
	return args
}

func publicSearchQuery(t *testing.T, ctx context.Context, dsn, query string) string {
	t.Helper()
	conn, err := pgconn.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("public product DB unavailable: %T", err)
	}
	defer conn.Close(ctx)
	results, err := conn.Exec(ctx, query).ReadAll()
	if err != nil {
		t.Fatalf("public product oracle unavailable: %T", err)
	}
	var lines []string
	for _, result := range results {
		for _, row := range result.Rows {
			values := make([]string, len(row))
			for i, value := range row {
				values[i] = string(value)
			}
			lines = append(lines, strings.Join(values, "|"))
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// TestLiquibaseSearchPathPublicNative implements already approved D07/D08. A
// missing input/image/DB is a failure, never a successful qualification skip.
func TestLiquibaseSearchPathPublicNative(t *testing.T) {
	if os.Getenv("SQLRS_LIQUIBASE_DOCKER_E2E") != "1" {
		t.Fatal("explicit public native prerequisites required")
	}
	specs := []publicSearchSpec{
		{"D07_JHipster", "jhipster", "6b000b5d23a36c45e01472471b84a44fa2464044", "5.0.3", "liquibase/liquibase@sha256:17f98b85e6d4c33b84ee409d055f1526227c77b55dd30e3879ec5088716a32eb", "postgres@sha256:7352e0c4d62bbac8aa69d95e40220a60967c4a19f9c4f65b4d118175f7ce9e3b", "config/liquibase/master.xml", "jhipster", 8},
		{"D08_MobilityData_user", "mobilitydata", "ed866e07b9af277ae78305d17e87ea34f4e6674b", "5.0.4", "liquibase/liquibase@sha256:89efc0141afc7c7afe8df1b8fecf30a755da2e29a55e259c3dadd24adc9aea11", "postgis/postgis@sha256:2a60827705ad26af212f31ca6ed4884f9fa95fffbe7eed5be516fece1bca25f8", "changelog_user.xml", "mobilitydata-user", 12},
		{"D08_MobilityData_main", "mobilitydata", "ed866e07b9af277ae78305d17e87ea34f4e6674b", "5.0.4", "liquibase/liquibase@sha256:89efc0141afc7c7afe8df1b8fecf30a755da2e29a55e259c3dadd24adc9aea11", "postgis/postgis@sha256:2a60827705ad26af212f31ca6ed4884f9fa95fffbe7eed5be516fece1bca25f8", "changelog.xml", "mobilitydata-main", 102},
	}
	for _, spec := range specs {
		t.Run(spec.name, func(t *testing.T) {
			for _, empty := range []bool{false, true} {
				name := "explicit_roots"
				if empty {
					name = "empty_override"
				}
				t.Run(name, func(t *testing.T) {
					native, rawNative, pgImage := publicSearchReference(t, spec, empty)
					base := newMainPathNativeFixture(t)
					if spec.steps > 12 {
						// The 102-step public workload owns its execution budget.
						// Preserve the existing small fixture and performance gates.
						ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
						t.Cleanup(cancel)
						base.ctx = ctx
					}
					observer := &searchEngineCaptureObservation{mainPathNativeRuntime: base.rt}
					f := &searchEngineNativeState{mainPathNativeFixture: base, project: base.req.WorkDir, db: base.rt.db, rt: observer}
					f.m.runtime = observer
					publicSearchCopy(t, spec, f.project, 0700)
					f.req.ImageID = spec.database
					f.req.LiquibaseVersion = spec.version
					f.req.LiquibaseArgs = publicSearchArgs(t, spec, f.project, empty)
					digest := strings.TrimPrefix(spec.image, "liquibase/liquibase@")
					f.m.containerLiquibase.Images = &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: spec.version, Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: digest, DigestRef: spec.image}}
					accepted, err := f.m.Submit(f.ctx, f.req)
					if err != nil {
						t.Fatal("public fixture admission failed", err)
					}
					status, found := f.m.Get(accepted.JobID)
					if !found || status.Status != StatusSucceeded || status.Result == nil {
						t.Fatalf("public fixture prepare incomplete: status=%s error=%+v", status.Status, status.Error)
					}
					instance, found, err := f.m.store.GetInstance(f.ctx, status.Result.InstanceID)
					if err != nil || !found || instance.RuntimeID == nil {
						t.Fatal("public result lacks physical identity", err)
					}
					image, err := runDockerE2ECommand(f.ctx, "inspect", "--format={{.Image}}", *instance.RuntimeID)
					if err != nil || strings.TrimSpace(string(image)) != pgImage {
						t.Fatal("native/product database image mismatch", err)
					}
					query, want, rawWant := publicSearchSQL(t, spec)
					if actual := publicSearchQuery(t, f.ctx, status.Result.DSN, query); actual != native || actual != want {
						t.Fatal("public product schema/checksum differs from native/fixed oracle")
					}
					if raw := publicSearchQuery(t, f.ctx, status.Result.DSN, publicSearchRawJournal); raw != rawNative || raw != rawWant {
						t.Fatal("public product raw resource names differ from native/fixed oracle")
					}
					if spec.input == "jhipster" && publicSearchQuery(t, f.ctx, status.Result.DSN, publicSearchSeedRows) != "1|admin|t|en\n2|user|t|en\nROLE_ADMIN\nROLE_USER\n1|ROLE_ADMIN\n1|ROLE_USER\n2|ROLE_USER" {
						t.Fatal("public product seed data differs")
					}
					if len(f.rt.runners) != spec.steps || len(f.rt.databases) != spec.steps || len(f.rt.sessionCreates) != 1 {
						t.Fatal("public chain invocation/session count differs", len(f.rt.runners), len(f.rt.sessionCreates))
					}
					for i := 1; i < len(f.rt.runners); i++ {
						if f.rt.runners[i] != f.rt.runners[0] || f.rt.databases[i] != f.rt.databases[0] {
							t.Fatal("public chain recreated its reusable container")
						}
					}
					warm, err := f.m.Submit(f.ctx, f.req)
					if err != nil {
						t.Fatal(err)
					}
					cached, found := f.m.Get(warm.JobID)
					if !found || cached.Status != StatusSucceeded || cached.Result == nil || len(f.rt.runners) != spec.steps || publicSearchQuery(t, f.ctx, cached.Result.DSN, query) != native || publicSearchQuery(t, f.ctx, cached.Result.DSN, publicSearchRawJournal) != rawNative {
						t.Fatal("public warm cache reapplied SQL or changed result")
					}
					assertSuccessfulLiquibaseContainerRetirement(t, f)
				})
			}
		})
	}
}
