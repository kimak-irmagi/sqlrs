//go:build liquibase_search_path_native

package prepare

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/driverbundle"
)

// searchReferenceContainer owns a direct native reference container by exact
// ID plus an independent label. It removes its anonymous volumes as well; no
// engine journal or global pruning authorizes reference cleanup.
func searchReferenceContainer(t *testing.T, ctx context.Context, args []string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(t.TempDir()))
	token := hex.EncodeToString(sum[:])
	create := []string{"create", "--name=sqlrs-sp-reference-" + token[:20], "--label=sqlrs.search-path-reference=" + token}
	output, err := runDockerE2ECommand(ctx, append(create, args...)...)
	if err != nil {
		t.Fatal("native reference container create failed", err)
	}
	id := strings.TrimSpace(string(output))
	if _, err := hex.DecodeString(id); err != nil || len(id) != 64 {
		t.Fatal("native reference returned an invalid exact ID")
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		label, err := runDockerE2ECommand(cleanupCtx, "inspect", "--format={{index .Config.Labels \"sqlrs.search-path-reference\"}}", id)
		if err != nil || strings.TrimSpace(string(label)) != token {
			t.Error("native reference cleanup identity unproved", err)
			return
		}
		if _, err := runDockerE2ECommand(cleanupCtx, "rm", "-f", "-v", id); err != nil {
			t.Error("native reference cleanup failed", err)
		}
	})
	return id
}

// searchEngineReferenceDatabase applies the fixed logical tree with native
// Liquibase to an independent owned PostgreSQL. It uses neither engine source
// projection nor its properties/identity helpers. Actual DATABASECHANGELOG
// checksums and schema/data are obtained directly using psql in that database.
func searchEngineReferenceDatabase(t *testing.T, project string) ([][]string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	pgImage, err := runDockerE2ECommand(ctx, "image", "inspect", "postgres:17", "--format={{.Id}}")
	if err != nil {
		t.Fatal("declared PostgreSQL reference image unavailable", err)
	}
	pgPin := strings.TrimSpace(string(pgImage))
	if !strings.HasPrefix(pgPin, "sha256:") || len(pgPin) != 71 {
		t.Fatal("PostgreSQL reference image is not immutable")
	}
	t.Logf("native reference postgres image=%s", pgPin)
	database := searchReferenceContainer(t, ctx, []string{"--network=none", "--env=POSTGRES_HOST_AUTH_METHOD=trust", pgPin})
	if _, err := runDockerE2ECommand(ctx, "start", database); err != nil {
		t.Fatal(err)
	}
	readyCtx, readyCancel := context.WithTimeout(ctx, 45*time.Second)
	defer readyCancel()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		if _, err := runDockerE2ECommand(readyCtx, "exec", database, "pg_isready", "-h", "127.0.0.1", "-U", "postgres"); err == nil {
			break
		}
		select {
		case <-readyCtx.Done():
			t.Fatal("native reference PostgreSQL not ready", readyCtx.Err())
		case <-ticker.C:
		}
	}
	jar, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "dist", "deps", driverbundle.DriverFileName))
	if err != nil {
		t.Fatal(err)
	}
	bytes, err := os.ReadFile(jar)
	if err != nil {
		t.Fatal("standard JDBC reference artifact unavailable", err)
	}
	jarHash := sha256.Sum256(bytes)
	if "sha256:"+hex.EncodeToString(jarHash[:]) != driverbundle.DriverDigest {
		t.Fatal("native JDBC reference artifact differs from the approved fixed digest")
	}
	image := "liquibase/liquibase@sha256:89efc0141afc7c7afe8df1b8fecf30a755da2e29a55e259c3dadd24adc9aea11"
	runner := searchReferenceContainer(t, ctx, []string{
		"--network=container:" + database, "--user=1001:1001", "--env=LIQUIBASE_ANALYTICS_ENABLED=false", "--entrypoint=/liquibase/liquibase", "--workdir=/reference/project",
		"--mount", "type=bind,source=" + project + ",target=/reference/project,readonly",
		"--mount", "type=bind,source=" + jar + ",target=/reference-driver/postgresql.jar,readonly",
		image, "--show-banner=false", "--log-level=off", "--defaults-file=/reference/project/reference.properties", "--classpath=/reference-driver/postgresql.jar",
		"--url=jdbc:postgresql://127.0.0.1:5432/postgres", "--username=postgres", "--search-path=db,shared", "update", "--changelog-file=master.xml",
	})
	if output, err := runDockerE2ECommand(ctx, "start", "--attach", runner); err != nil {
		t.Fatalf("independent native reference update failed: %v output=%s", err, output)
	}
	query := `SELECT filename,id,author,md5sum FROM databasechangelog ORDER BY orderexecuted;`
	output, err := runDockerE2ECommand(ctx, "exec", database, "psql", "-U", "postgres", "-d", "postgres", "-At", "-F", "|", "-c", query)
	if err != nil {
		t.Fatal("independent native journal unavailable", err)
	}
	var journal [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		values := strings.Split(strings.TrimSpace(line), "|")
		if len(values) != 4 {
			t.Fatal("native journal has an unexpected shape")
		}
		journal = append(journal, values)
	}
	if len(journal) != 3 {
		t.Fatal("native reference did not apply the three fixed changes")
	}
	wantIdentities := [][]string{{"stable/schema.xml", "schema", "sqlrs"}, {"stable/data.xml", "data", "sqlrs"}, {"master.xml", "finish", "sqlrs"}}
	checksum := regexp.MustCompile(`^9:[0-9a-f]{32}$`)
	for i, row := range journal {
		if !reflect.DeepEqual(row[:3], wantIdentities[i]) || !checksum.MatchString(row[3]) {
			t.Fatal("independent native ordered identity/checksum differs from the fixed contract")
		}
	}
	output, err = runDockerE2ECommand(ctx, "exec", database, "psql", "-U", "postgres", "-d", "postgres", "-At", "-F", "|", "-c", `SELECT count(*),sum(id) FROM sqlrs_search_path_probe; SELECT data_type FROM information_schema.columns WHERE table_schema='public' AND table_name='sqlrs_search_path_probe' AND column_name='id';`)
	if err != nil || strings.TrimSpace(strings.ReplaceAll(string(output), "\r\n", "\n")) != "2|3\ninteger" {
		t.Fatal("independent native schema/data differ from the fixed input", err)
	}
	return journal, pgPin
}
