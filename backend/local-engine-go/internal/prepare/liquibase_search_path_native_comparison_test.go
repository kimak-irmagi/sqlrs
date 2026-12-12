//go:build liquibase_search_path_native

package prepare

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare/driverbundle"
	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// This separate native suite has no prerequisite skips. Qualification must run
// it explicitly with -tags liquibase_search_path_native; ordinary hermetic runs
// do not qualify it. Requirements: liquibase-search-path-tests.md §9, V01-V18.
// Reference arguments and expected identities never use product path helpers.
type searchNativeCase struct {
	id, roots, defaults, resource string
	searchPresent, negative       bool
	markers, identities           []string
}

func searchNativeCases() []searchNativeCase {
	main := []string{"master.xml::main::sqlrs"}
	cwd := []string{"cwd-only.xml::cwd::sqlrs"}
	return []searchNativeCase{
		{"V01", "db", "", "master.xml", true, false, []string{"SELECT 17001;"}, main},
		{"V02", "   ", "", "cwd-only.xml", true, false, []string{"SELECT 17002;"}, cwd},
		{"V03", "db,,shared", "", "cwd-only.xml", true, false, []string{"SELECT 17002;"}, cwd},
		{"V04", "db,", "", "cwd-only.xml", true, true, nil, nil},
		{"V05", "db, ", "", "cwd-only.xml", true, false, []string{"SELECT 17002;"}, cwd},
		{"V06", ",", "", "cwd-only.xml", true, true, nil, nil},
		{"V07", "", "searchPath=db\n", "cwd-only.xml", true, true, nil, nil},
		{"V08", "", "searchPath=db\n", "cwd-only.xml", false, true, nil, nil},
		{"V09", "", "liquibase.searchPath=db, \n", "cwd-only.xml", false, true, nil, nil},
		{"V10", "", "liquibase.searchPath=\nsearchPath=db\n", "cwd-only.xml", false, true, nil, nil},
		{"V11", "a,b", "liquibase.duplicateFileMode=ERROR\n", "duplicate.xml", true, true, nil, nil},
		{"V12", "a,b", "liquibase.duplicateFileMode=WARN\n", "duplicate.xml", true, false, []string{"SELECT 17003;"}, []string{"duplicate.xml::first::sqlrs"}},
		{"V13", "b,a", "liquibase.duplicateFileMode=WARN\n", "duplicate.xml", true, false, []string{"SELECT 17004;"}, []string{"duplicate.xml::second::sqlrs"}},
		{"V14", "a,a", "", "duplicate.xml", true, false, []string{"SELECT 17003;"}, []string{"duplicate.xml::first::sqlrs"}},
		{"V15", "", "liquibase.searchPath=café\n", "master.xml", false, false, []string{"SELECT 17005;"}, main},
		{"V16", "", "liquibase.searchPath=caf\\u00e9\n", "master.xml", false, false, []string{"SELECT 17006;"}, main},
		{"V17", "", "liquibase.searchPath=d\\\n b\n", "master.xml", false, false, []string{"SELECT 17001;"}, main},
		{"V18", "db,shared", "", "nested-main.xml", true, false, []string{"SELECT 17007;", "SELECT 17008;", "SELECT 17009;"}, []string{"stable/child.xml::nested::sqlrs", "stable/common.xml::common::sqlrs"}},
	}
}

// searchNativeFixture is an independently authored logical tree. Distinct SQL
// markers expose wrong-file selection, including the two properties encodings.
func searchNativeFixture(t *testing.T, root string, tc searchNativeCase) {
	t.Helper()
	wrap := func(body string) string {
		return `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="http://www.liquibase.org/xml/ns/dbchangelog https://www.liquibase.org/xml/ns/dbchangelog/dbchangelog-latest.xsd">` + body + `</databaseChangeLog>`
	}
	change := func(id, marker string) string {
		return wrap(`<changeSet id="` + id + `" author="sqlrs"><sql>SELECT ` + marker + `;</sql></changeSet>`)
	}
	files := map[string]string{
		"db/master.xml": change("main", "17001"), "cwd-only.xml": change("cwd", "17002"),
		"a/duplicate.xml": change("first", "17003"), "b/duplicate.xml": change("second", "17004"),
		"cafÃ©/master.xml": change("main", "17005"), "café/master.xml": change("main", "17006"),
		"fixture.properties": tc.defaults,
		"db/nested-main.xml": wrap(`<include file="parts/child.xml" relativeToChangelogFile="true"/><include file="common.xml" relativeToChangelogFile="false"/>`),
		"db/parts/child.xml": strings.Replace(wrap(`<changeSet id="nested" author="sqlrs"><sqlFile path="local.sql" relativeToChangelogFile="true"/><sqlFile path="shared.sql" relativeToChangelogFile="false"/></changeSet>`), `<databaseChangeLog `, `<databaseChangeLog logicalFilePath="stable/child.xml" `, 1),
		"shared/common.xml":  strings.Replace(change("common", "17009"), `<databaseChangeLog `, `<databaseChangeLog logicalFilePath="stable/common.xml" `, 1),
		"db/parts/local.sql": "SELECT 17007;\n", "shared/shared.sql": "SELECT 17008;\n",
	}
	for name, contents := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{"db", "shared"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
}

// searchNativeExec reuses one exact owned container for version inspection and
// its offline invocation. Cleanup validates its independent ownership label and
// removes by immutable ID, including after a failed exec. No global pruning.
func searchNativeExec(t *testing.T, image, workdir string, mounts []engineRuntime.Mount, args []string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	sum := sha256.Sum256([]byte(t.TempDir()))
	token := hex.EncodeToString(sum[:])
	create := []string{"create", "--platform=linux/amd64", "--name=sqlrs-sp-" + token[:20], "--label=sqlrs.search-path-test=" + token, "--network=none", "--user=1001:1001", "--entrypoint=/bin/sh", "--workdir=" + workdir, "--env=LIQUIBASE_ANALYTICS_ENABLED=false"}
	for _, mount := range mounts {
		if !mount.ReadOnly || !filepath.IsAbs(mount.HostPath) {
			t.Fatal("native comparison requires an absolute read-only source")
		}
		create = append(create, "--mount", "type=bind,source="+mount.HostPath+",target="+mount.ContainerPath+",readonly")
	}
	create = append(create, image, "-c", "exec sleep 600")
	output, err := runDockerE2ECommand(ctx, create...)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSpace(string(output))
	if len(id) != 64 {
		t.Fatal("Docker returned an invalid container ID")
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cleanupCancel()
		label, err := runDockerE2ECommand(cleanupCtx, "inspect", "--format={{index .Config.Labels \"sqlrs.search-path-test\"}}", id)
		if err != nil || strings.TrimSpace(string(label)) != token {
			t.Error("exact owned-container cleanup could not be proved", err)
			return
		}
		if _, err := runDockerE2ECommand(cleanupCtx, "rm", "-f", id); err != nil {
			t.Error(err)
		}
	})
	if _, err := runDockerE2ECommand(ctx, "start", id); err != nil {
		t.Fatal(err)
	}
	output, err = exec.CommandContext(ctx, "docker", append([]string{"exec", id, "/liquibase/liquibase"}, args...)...).CombinedOutput()
	return string(output), err
}

var searchNativeIdentity = regexp.MustCompile(`(?im)^-- Changeset (.+?)\s*$`)
var searchNativeMarker = regexp.MustCompile(`(?i)SELECT 1700[1-9];`)

func searchNativeAssert(t *testing.T, tc searchNativeCase, output string, err error) {
	t.Helper()
	if tc.negative {
		lower := strings.ToLower(output)
		lookupFailure := strings.Contains(lower, "not found") || strings.Contains(lower, "does not exist") || strings.Contains(lower, "could not find") || strings.Contains(lower, "found 2 files") || strings.Contains(lower, "multiple files")
		if err == nil || !lookupFailure {
			t.Fatalf("expected native resource refusal, got err=%v output=%s", err, output)
		}
		return
	}
	if err != nil {
		t.Fatalf("offline command failed: %v output=%s", err, output)
	}
	var identities []string
	for _, match := range searchNativeIdentity.FindAllStringSubmatch(output, -1) {
		identities = append(identities, match[1])
	}
	if !reflect.DeepEqual(identities, tc.identities) {
		t.Errorf("ordered resource identities=%q want=%q", identities, tc.identities)
	}
	var markers []string
	for _, marker := range searchNativeMarker.FindAllString(output, -1) {
		markers = append(markers, strings.ToUpper(marker))
	}
	if !reflect.DeepEqual(markers, tc.markers) {
		t.Errorf("selected SQL markers=%q want=%q", markers, tc.markers)
	}
}

// TestLiquibaseSearchPathNativeComparison is the approved V01-V18 matrix,
// pinned separately for 5.0.3/5.0.4. References use literal native CLI args and a
// private read-only fixture; product cases use real admission, verified CAS,
// Docker image inspection, driver selection and protected-config preparation.
// Only mutable-tag resolution is replaced with the fixed, verified test pin.
func TestLiquibaseSearchPathNativeComparison(t *testing.T) {
	for _, pin := range []struct{ version, digest string }{
		{"5.0.3", "sha256:17f98b85e6d4c33b84ee409d055f1526227c77b55dd30e3879ec5088716a32eb"},
		{"5.0.4", "sha256:89efc0141afc7c7afe8df1b8fecf30a755da2e29a55e259c3dadd24adc9aea11"},
	} {
		t.Run(pin.version, func(t *testing.T) {
			image := "liquibase/liquibase@" + pin.digest
			ctx := context.Background()
			rt := engineRuntime.NewDocker(engineRuntime.Options{})
			imageBinding := engineRuntime.RunnerImageBinding{RequestedTag: pin.version, Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: pin.digest, DigestRef: image}
			if _, err := rt.EnsureRunnerImage(ctx, imageBinding); err != nil {
				t.Fatal("pinned native image unavailable", err)
			}
			inspection, err := rt.InspectRunnerImage(ctx, imageBinding)
			if err != nil || inspection.LiquibaseVersion != pin.version {
				t.Fatal("pinned image version not verified", err, inspection.LiquibaseVersion)
			}
			t.Logf("version=%s manifest=%s inspected_java=%d", pin.version, pin.digest, inspection.JavaMajor)
			for _, tc := range searchNativeCases() {
				t.Run(tc.id, func(t *testing.T) {
					project := filepath.Join(t.TempDir(), "project")
					searchNativeFixture(t, project, tc)
					command := "update-sql"
					if tc.negative {
						command = "validate"
					}
					common := []string{"--show-banner=false", "--log-level=off", "--url=offline:postgresql?changeLogFile=/tmp/sqlrs-search-history.csv"}
					referenceOK := t.Run("reference", func(t *testing.T) {
						args := append([]string(nil), common...)
						args = append(args, "--defaults-file=/reference/project/fixture.properties")
						if tc.searchPresent {
							args = append(args, "--search-path="+tc.roots)
						}
						args = append(args, command, "--changelog-file="+tc.resource)
						output, err := searchNativeExec(t, image, "/reference/project", []engineRuntime.Mount{{HostPath: project, ContainerPath: "/reference/project", ReadOnly: true}}, args)
						searchNativeAssert(t, tc, output, err)
					})
					t.Run("projected", func(t *testing.T) {
						if !referenceOK {
							t.Fatal("native oracle failed; projected parity cannot be qualified")
						}
						m, base, db, _, _ := managedExecutionFixture(t)
						if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
							t.Fatal(err)
						}
						// Resolve from the already fixed test pin, never latest or a
						// registry fallback; the real runtime verifies its bytes.
						m.containerLiquibase = &LiquibaseContainerDeps{Images: &bindingImageResolver{image: imageBinding}, Runtime: rt, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "native-bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "native-projections")}
						jar, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "dist", "deps", driverbundle.DriverFileName))
						if err != nil {
							t.Fatal("standard verified JDBC artifact unavailable", err)
						}
						engine := filepath.Join(m.stateStoreRoot, "engine", "sqlrs-engine")
						if err := os.MkdirAll(filepath.Join(filepath.Dir(engine), "lib"), 0700); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(engine, []byte("test-location"), 0700); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(filepath.Dir(engine), "lib", driverbundle.DriverFileName), jar, 0600); err != nil {
							t.Fatal(err)
						}
						m.containerLiquibase.Drivers = driverbundle.New(filepath.Join(m.stateStoreRoot, "native-drivers"), engine)
						args := []string{"--defaults-file", filepath.Join(project, "fixture.properties")}
						if tc.searchPresent {
							args = append(args, "--search-path", tc.roots)
						}
						args = append(args, "update-sql", "--changelog-file", tc.resource)
						prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: pin.version, WorkDir: project, LiquibaseArgs: args})
						if err != nil {
							// Separately approved on 2026-11-01: missing-root cases
							// may refuse before admission. Do not credit arbitrary
							// validation failures, or bypass native duplicate ERROR.
							missingRoot := tc.id == "V04" || tc.id == "V06" || tc.id == "V07" || tc.id == "V08" || tc.id == "V09" || tc.id == "V10"
							var validation ValidationError
							if missingRoot && tc.negative && errors.As(err, &validation) && validation.Code == "invalid_argument" && validation.Message == "path does not exist within Liquibase search roots" {
								for _, table := range []string{"prepare_jobs", "prepare_tasks", "liquibase_job_bindings", "liquibase_execution_bindings", "prepare_artifact_leases"} {
									var count int
									if readErr := db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); readErr != nil || count != 0 {
										t.Fatalf("early refusal left %s rows=%d err=%v", table, count, readErr)
									}
								}
								t.Log("lookup refused before job admission; no tasks, bindings or leases")
								return
							}
							t.Fatal("product admission did not reach the native lookup boundary", err)
						}
						prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
						job := queue.JobRecord{JobID: "native-search", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
						if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
							t.Fatal(err)
						}
						bound, closeCopy, err := m.bindContainerLiquibase(ctx, job.JobID, prepared)
						if closeCopy != nil {
							t.Cleanup(func() {
								if err := closeCopy(); err != nil {
									t.Error(err)
								}
							})
						}
						if err != nil {
							t.Fatal(err)
						}
						if bound.liquibaseImageID != image {
							t.Fatal("runner pin silently changed")
						}
						preparedArgs := append([]string(nil), bound.normalizedArgs...)
						if tc.negative {
							for i, arg := range preparedArgs {
								if arg == "update-sql" {
									preparedArgs[i] = "validate"
								}
							}
						}
						// This configuration target is owner-attached metadata. The
						// independent reference below executes with its offline URL.
						operation, err := m.access.Assign(ctx, "native-comparison", filepath.Join(m.stateStoreRoot, "comparison-runtime"), base.managed.Key, base.managed.IdentityBinding)
						if err != nil {
							t.Fatal(err)
						}
						runtimeBinding := managedidentity.RuntimeBinding{IdentityBinding: base.managed.IdentityBinding, PhysicalIdentity: operation.PhysicalIdentity, RuntimeRef: "comparison-config-runtime"}
						if err := m.access.Attach(ctx, operation, runtimeBinding); err != nil {
							t.Fatal(err)
						}
						instance := engineRuntime.Instance{ID: runtimeBinding.RuntimeRef, Binding: runtimeBinding, Host: "127.0.0.1", Port: 1}
						run, protected, err := m.liquibaseContainerRequestWithConfig(bound, instance, preparedArgs, "test-only-unused-password", func(options effectiveconfig.ProtectedOptions) (*effectiveconfig.ProtectedConfig, error) {
							options.Root = filepath.Join(m.stateStoreRoot, "native-settings")
							return effectiveconfig.CreateProtected(options)
						})
						if err != nil {
							t.Fatal(err)
						}
						t.Cleanup(func() {
							if err := protected.Close(); err != nil {
								t.Error(err)
							}
						})
						// Offline URL is an oracle-only override AFTER admission. No
						// host-runner fallback or client connection flag is introduced.
						output, err := searchNativeExec(t, run.ImageID, run.WorkDir, run.Mounts, append(append([]string(nil), common...), run.Args...))
						searchNativeAssert(t, tc, output, err)
						if bound.liquibaseFingerprint == "" {
							t.Error("native product path lost its pinned execution identity")
						}
					})
				})
			}
		})
	}
}
