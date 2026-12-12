package prepare

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// TestLiquibaseSearchPathProtectedSettings covers SP18's protected settings
// projection after real admission and bundle verification. Selected file-bearing
// aliases must not leak back into generated defaults and override the bound
// view; a partial Close failure must keep its exact locator for a safe retry.
func TestLiquibaseSearchPathProtectedSettings(t *testing.T) {
	ctx := context.Background()
	m, base, db, _, _ := managedExecutionFixture(t)
	if _, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	q := m.queue.(*queue.SQLiteStore)
	project := filepath.Join(m.stateStoreRoot, "settings-source")
	if err := os.MkdirAll(filepath.Join(project, "db"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "db", "master.xml"), []byte(`<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"/>`), 0600); err != nil {
		t.Fatal(err)
	}
	// Both aliases are admitted bytes, but explicit CLI db takes precedence.
	const properties = "searchPath=ignored-root\nliquibase.searchPath=db\nliquibase.command.contextFilter=dev\n"
	if err := os.WriteFile(filepath.Join(project, "fixture.properties"), []byte(properties), 0600); err != nil {
		t.Fatal(err)
	}
	digest := "sha256:" + strings.Repeat("a", 64)
	resolver := &bindingImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "latest", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: digest, DigestRef: "liquibase/liquibase@" + digest}}
	runner := &bindingImageRuntime{inspection: engineRuntime.RunnerImageInspection{LiquibaseVersion: "5.0.4", JavaMajor: 21, PostgreSQLJars: []engineRuntime.RunnerJar{{Path: "/liquibase/internal/lib/postgresql.jar", Digest: "sha256:" + strings.Repeat("b", 64)}}}}
	m.containerLiquibase = &LiquibaseContainerDeps{Images: resolver, Runtime: runner, Sources: inputbundle.Store{Root: filepath.Join(m.stateStoreRoot, "settings-bundles")}, MaterializedRoot: filepath.Join(m.stateStoreRoot, "settings-copies")}
	prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, LiquibaseVersion: "latest", WorkDir: project, LiquibaseArgs: []string{"--defaults-file", filepath.Join(project, "fixture.properties"), "--search-path", "db", "update", "--changelog-file", filepath.Join(project, "db", "master.xml")}})
	if err != nil {
		t.Fatal(err)
	}
	prepared.managed, prepared.resolvedImageID = base.managed, base.effectiveImageID()
	job := queue.JobRecord{JobID: "search-settings", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.effectiveImageID(), LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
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
	lease, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
	if err != nil || !found {
		t.Fatal(err)
	}
	// Configuration metadata is attached through the actual owner. This is
	// not evidence of a running PostgreSQL container (E12 / SP18).
	operation, err := m.access.Assign(ctx, "search-settings", filepath.Join(m.stateStoreRoot, "settings-runtime"), base.managed.Key, base.managed.IdentityBinding)
	if err != nil {
		t.Fatal(err)
	}
	runtimeBinding := managedidentity.RuntimeBinding{IdentityBinding: base.managed.IdentityBinding, PhysicalIdentity: operation.PhysicalIdentity, RuntimeRef: "settings-config-runtime"}
	if err := m.access.Attach(ctx, operation, runtimeBinding); err != nil {
		t.Fatal(err)
	}
	instance := engineRuntime.Instance{ID: runtimeBinding.RuntimeRef, Binding: runtimeBinding, Host: "127.0.0.1", Port: 1}
	atRoot := func(root string) (LiquibaseRunRequest, *effectiveconfig.ProtectedConfig, error) {
		return m.liquibaseContainerRequestWithConfig(bound, instance, bound.normalizedArgs, "test-only-password", func(options effectiveconfig.ProtectedOptions) (*effectiveconfig.ProtectedConfig, error) {
			options.Root = root
			return effectiveconfig.CreateProtected(options)
		})
	}
	t.Run("settings_root_blocked", func(t *testing.T) {
		blocker := filepath.Join(m.stateStoreRoot, "settings-root-obstacle")
		if err := os.WriteFile(blocker, []byte("keep owned obstacle"), 0600); err != nil {
			t.Fatal(err)
		}
		_, protected, err := atRoot(blocker)
		if protected != nil {
			t.Cleanup(func() {
				if err := protected.Close(); err != nil {
					t.Error(err)
				}
			})
		}
		if err == nil || protected != nil {
			t.Error("unavailable protected settings returned a runnable configuration")
		}
		if data, err := os.ReadFile(blocker); err != nil || string(data) != "keep owned obstacle" {
			t.Error("failed settings preparation changed the obstacle", err)
		}
	})
	t.Run("aliases_and_partial_close", func(t *testing.T) {
		run, protected, err := atRoot(filepath.Join(m.stateStoreRoot, "protected-settings"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := protected.Close(); err != nil {
				t.Error(err)
			}
		})
		body, err := os.ReadFile(protected.HostPath)
		if err != nil {
			t.Fatal(err)
		}
		contextCount := 0
		for _, line := range strings.Split(string(body), "\n") {
			key, _, _ := strings.Cut(line, "=")
			lower := strings.ToLower(key)
			if lower == "searchpath" || lower == "liquibase.searchpath" || strings.Contains(lower, "changelogfile") || strings.Contains(lower, "defaultsfile") {
				t.Error("file-bearing alias leaked into generated settings", key)
			}
			if line == "liquibase.command.contextFilter=dev" {
				contextCount++
			}
		}
		if contextCount != 1 {
			t.Error("ordinary context setting lost or duplicated", contextCount)
		}
		defaultsCount, searchCount := 0, 0
		for _, arg := range run.Args {
			if strings.HasPrefix(arg, "--defaults-file=") {
				defaultsCount++
				if arg != "--defaults-file="+protected.ContainerPath {
					t.Error("request retained project defaults instead of protected settings")
				}
			}
			if arg == "--searchPath" || arg == "--search-path" || strings.HasPrefix(arg, "--searchPath=") || strings.HasPrefix(arg, "--search-path=") {
				searchCount++
			}
		}
		if defaultsCount != 1 || searchCount != 1 {
			t.Error("selected defaults/search parameters not emitted exactly once", defaultsCount, searchCount)
		}
		for _, mount := range run.Mounts {
			if !mount.ReadOnly {
				t.Error("settings/source projection became writable")
			}
		}
		// An owned obstruction makes file removal succeed and directory
		// removal fail. Close must retain its locator without touching peers.
		obstacle := filepath.Join(filepath.Dir(protected.HostPath), "test-owned-retained-entry")
		if err := os.WriteFile(obstacle, []byte("partial cleanup boundary"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Remove(obstacle); err != nil && !os.IsNotExist(err) {
				t.Error(err)
			}
		})
		if err := protected.Close(); err == nil {
			t.Fatal("partial protected-directory cleanup failure was hidden")
		}
		if _, err := os.Stat(filepath.Dir(protected.HostPath)); err != nil {
			t.Error("failed settings cleanup lost its exact locator", err)
		}
		if err := os.Remove(obstacle); err != nil {
			t.Fatal(err)
		}
		if err := protected.Close(); err != nil {
			t.Fatal("settings cleanup retry failed", err)
		}
		if err := protected.Close(); err != nil {
			t.Error("repeated settings cleanup failed", err)
		}
	})
	after, found, err := q.GetLiquibaseJobBinding(ctx, job.JobID)
	if err != nil || !found || !reflect.DeepEqual(after, lease) {
		t.Error("settings projection released/changed admitted source ownership", err)
	}
}
