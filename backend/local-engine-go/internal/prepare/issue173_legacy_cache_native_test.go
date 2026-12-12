//go:build liquibase_search_path_native

package prepare

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare/driverbundle"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/sqliteconn"
	"github.com/sqlrs/engine-local/internal/statefs"
	storepkg "github.com/sqlrs/engine-local/internal/store"
	storesqlite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

const issue173LegacyCommit = "45e281ee987b5e591583b66cb64ec52b3d81dfc0"

// SP14: actual old normal writers qualify their own native cache first. The
// current engine then sees those real sealed snapshots, starts fresh SQL and
// leaves historical identities intact. No schema/authority SQL is synthesized.
// See liquibase-search-path-tests.md section 8 and the completion programme.
func TestIssue173LegacyBroadSearchCache(t *testing.T) {
	if os.Getenv("SQLRS_LIQUIBASE_DOCKER_E2E") != "1" {
		t.Fatal("explicit native prerequisites required")
	}
	base := os.Getenv("SQLRS_ISSUE173_LEGACY_BASE_ROOT")
	if !filepath.IsAbs(base) {
		t.Fatal("pinned legacy source prerequisite required")
	}
	manifestBytes, err := os.ReadFile(filepath.Join(base, ".issue173-legacy-source.json"))
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		SourceCommit    string            `json:"sourceCommit"`
		SourceFiles     map[string]string `json:"sourceFiles"`
		AddedTest       string            `json:"addedTest"`
		AddedTestSHA256 string            `json:"addedTestSHA256"`
		ArchiveSHA256   string            `json:"archiveSHA256"`
	}
	if err := json.Unmarshal(manifestBytes, &source); err != nil || source.SourceCommit != issue173LegacyCommit || len(source.SourceFiles) == 0 {
		t.Fatal("invalid pinned producer manifest", err)
	}
	checkSources := func() {
		t.Helper()
		for name, digest := range source.SourceFiles {
			if issue173NativeFileSHA(t, filepath.Join(base, filepath.FromSlash(name))) != digest {
				t.Fatal("legacy producer source changed", name)
			}
		}
		if issue173NativeFileSHA(t, filepath.Join(base, filepath.FromSlash(source.AddedTest))) != source.AddedTestSHA256 {
			t.Fatal("legacy producer test changed")
		}
		count := 0
		err := filepath.WalkDir(base, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			relative, err := filepath.Rel(base, path)
			if err != nil {
				return err
			}
			name := filepath.ToSlash(relative)
			if _, ok := source.SourceFiles[name]; !ok && name != source.AddedTest && name != ".issue173-legacy-source.json" {
				t.Fatalf("unrecorded legacy producer input: %s", name)
			}
			count++
			return nil
		})
		if err != nil || count != len(source.SourceFiles)+2 {
			t.Fatal("legacy source inventory changed", err, count)
		}

	}
	checkSources()
	owned := t.TempDir()
	exported := filepath.Join(owned, "legacy")
	goExe, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("legacy/current child toolchain_sha256=%s", issue173NativeFileSHA(t, goExe))
	command := exec.CommandContext(t.Context(), goExe, "test", "./internal/prepare", "-mod=readonly", "-p=1", "-run=^TestIssue173ExportLegacySearchCache$", "-count=1", "-timeout=20m", "-json")
	command.Dir = filepath.Join(base, "backend", "local-engine-go")
	// Workspace/export selection is child-only test setup, never product input.
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.EqualFold(key, "GOWORK") && !strings.EqualFold(key, "SQLRS_ISSUE173_LEGACY_EXPORT") {
			command.Env = append(command.Env, entry)
		}
	}
	command.Env = append(command.Env, "GOWORK="+filepath.Join(base, "go.work"), "SQLRS_ISSUE173_LEGACY_EXPORT="+exported)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err = command.Run()
	transcript := stdout.Bytes()
	if err != nil {
		t.Fatalf("legacy native producer failed: %v\n%s\n%s", err, transcript, stderr.Bytes())
	}
	checkSources()
	// The native producer is one selected test; no skips/build-only success.
	var passes, failures, skips int
	for _, line := range strings.Split(string(transcript), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var event struct{ Action, Test string }
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal("producer transcript", err)
		}
		if event.Test != "" {
			switch event.Action {
			case "pass":
				passes++
			case "fail":
				failures++
			case "skip":
				skips++
			}
		}
	}
	if passes != 1 || failures != 0 || skips != 0 {
		t.Fatal("legacy producer did not qualify", passes, failures, skips)
	}
	transcriptHash := sha256.Sum256(transcript)
	t.Logf("legacy producer commit=%s archive_sha256=%s test_sha256=%s transcript_sha256=%x pass=1 fail=0 skip=0", source.SourceCommit, source.ArchiveSHA256, source.AddedTestSHA256, transcriptHash)
	metaBytes, err := os.ReadFile(filepath.Join(exported, "legacy-cache.json"))
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		SourceCommit         string                `json:"sourceCommit"`
		Jobs                 []string              `json:"jobs"`
		States               []storepkg.StateEntry `json:"states"`
		ExecutionFingerprint string                `json:"executionFingerprint"`
		EffectiveDigest      string                `json:"effectiveDigest"`
		Runtimes             []string              `json:"runtimesAbsent"`
		Invocations          int                   `json:"sqlInvocations"`
		Request              Request               `json:"request"`
	}
	if err := json.Unmarshal(metaBytes, &meta); err != nil || meta.SourceCommit != issue173LegacyCommit || len(meta.States) != 3 || len(meta.Jobs) != 2 || meta.Invocations != 3 || len(meta.Runtimes) == 0 {
		t.Fatal("legacy native history prerequisite", err)
	}
	// Keep managed operation targets at their original absolute paths.
	root := exported
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Minute)
	t.Cleanup(cancel)
	db, err := sqliteconn.Open(filepath.Join(root, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	format, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil })
	if err != nil {
		t.Fatal("finished legacy store did not reopen", err)
	}
	st, err := storesqlite.New(db)
	if err != nil {
		t.Fatal(err)
	}
	q, err := queue.New(db)
	if err != nil {
		t.Fatal(err)
	}
	secrets, err := instanceaccess.OpenSecrets(filepath.Join(root, "secrets"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = secrets.Close() })
	access, err := instanceaccess.NewServiceWithPublicationPins(db, secrets, format.DomainRef, q)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := managedidentity.NewService(st)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := managedidentity.NewOwner(ids, format.DomainRef, strings.Repeat("b", 64))
	if err != nil {
		t.Fatal(err)
	}
	runtime := &mainPathNativeRuntime{DockerRuntime: engineRuntime.NewDocker(engineRuntime.Options{ManagedSecrets: secrets, ProtectedRoot: filepath.Join(root, "secrets")}), db: db}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), time.Minute)
		defer stop()
		for _, id := range runtime.allocated {
			if len(id) != 64 {
				t.Error("invalid owned cleanup ID")
				continue
			}
			if exec.CommandContext(cleanup, "docker", "inspect", id).Run() == nil {
				if err := runtime.Stop(cleanup, id); err != nil {
					t.Error("owned cleanup", err)
				}
			}
		}
	})
	for _, id := range meta.Runtimes {
		if len(id) != 64 {
			t.Fatal("invalid legacy runtime ID")
		}
		if err := runtime.VerifyContainerAbsent(ctx, id); err != nil {
			t.Fatal("legacy runtime was not disposed before handoff", err)
		}
	}
	stateFS := statefs.NewManager(statefs.Options{Backend: "copy", StateStoreRoot: root})
	observed := &issue173LegacyStoreObserver{Store: st}
	m, err := NewPrepareService(Options{Store: observed, Queue: q, Runtime: runtime, StateFS: stateFS, DBMS: dbms.NewPostgres(runtime), StateStoreRoot: root, Identity: owner, Access: access, ContainerLiquibase: &LiquibaseContainerDeps{Images: &mainPathImageResolver{image: engineRuntime.RunnerImageBinding{RequestedTag: "5.0.4", Platform: engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, ManifestDigest: "sha256:89efc0141afc7c7afe8df1b8fecf30a755da2e29a55e259c3dadd24adc9aea11", DigestRef: "liquibase/liquibase@sha256:89efc0141afc7c7afe8df1b8fecf30a755da2e29a55e259c3dadd24adc9aea11"}}, Runtime: runtime, Sources: inputbundle.Store{Root: filepath.Join(root, "bundles")}, Drivers: driverbundle.New(filepath.Join(root, "drivers"), filepath.Join(root, "engine", "sqlrs-engine")), MaterializedRoot: filepath.Join(root, "materialized")}})
	if err != nil {
		t.Fatal("current service did not read completed legacy history", err)
	}
	oldStates, err := st.ListStates(ctx, storepkg.StateFilters{})
	if err != nil || len(oldStates) != 3 {
		t.Fatal("legacy states unavailable", err)
	}
	oldIDs := map[string]bool{}
	for i, state := range oldStates {
		original, found, err := st.GetState(ctx, state.StateID)
		if err != nil || !found {
			t.Fatal("legacy cache row", err)
		}
		oldStates[i] = original
		oldIDs[state.StateID] = true
		selection, err := owner.RestoreStored(ctx, managedImageDigest(state.ImageID), state.LineageRef, state.IdentityDigest)
		if err != nil {
			t.Fatal("legacy target identity", err)
		}
		if err := access.CheckSeal(ctx, state.StateID, selection.IdentityBinding); err != nil {
			t.Fatal("legacy seal is not a valid cache prerequisite", err)
		}
		paths, err := resolveStatePaths(root, state.ImageID, state.StateID, stateFS)
		if err != nil {
			t.Fatal(err)
		}
		if err := statefs.VerifyPublishedMarker(paths.stateDir, snapshotKind(stateFS)); err != nil {
			t.Fatal("legacy snapshot marker", err)
		}
		fingerprint, found, err := q.GetLiquibaseStateExecution(ctx, state.StateID)
		if err != nil || !found || fingerprint != meta.ExecutionFingerprint {
			t.Fatal("legacy state binding", err)
		}
	}
	oldRecord, found, err := q.GetLiquibaseExecutionForJob(ctx, meta.Jobs[0])
	if err != nil || !found || oldRecord.ExecutionFingerprint != meta.ExecutionFingerprint || oldRecord.EffectiveConfigDigest != meta.EffectiveDigest {
		t.Fatal("legacy execution record", err)
	}
	request := meta.Request
	request.WorkDir = filepath.Join(root, "project")
	observed.record = true
	accepted, err := m.Submit(ctx, request)
	observed.record = false
	if err != nil {
		t.Fatal("current native admission", err)
	}
	status, found := m.Get(accepted.JobID)
	if !found || status.Status != StatusSucceeded || status.Result == nil || len(runtime.runners) != 3 || oldIDs[status.Result.StateID] {
		t.Fatal("current search adopted old cache or did not execute all steps", status.Error, len(runtime.runners))
	}
	mainPathAssertRows(t, ctx, status.Result.DSN, 3, 2)
	for i := range runtime.runners {
		if runtime.runners[i] != runtime.runners[0] || runtime.databases[i] != runtime.databases[0] {
			t.Fatal("current native path replaced a reusable container")
		}
	}
	instances, err := st.ListInstances(ctx, storepkg.InstanceFilters{})
	if err != nil || len(instances) != 1 || instances[0].RuntimeID == nil || *instances[0].RuntimeID != runtime.databases[2] {
		t.Fatal("current result lost its exact working database", err)
	}
	for _, id := range runtime.allocated {
		if id != *instances[0].RuntimeID {
			if err := runtime.VerifyContainerAbsent(ctx, id); err != nil {
				t.Fatal("current temporary runtime leaked before fallback", err)
			}
		}
	}

	for _, id := range observed.queries {
		if oldIDs[id] {
			t.Fatal("new search requested a broad-search cache key", id)
		}
	}
	current, found, err := q.GetLiquibaseExecutionForJob(ctx, accepted.JobID)
	if err != nil || !found || current.EffectiveConfigDigest == oldRecord.EffectiveConfigDigest || current.ExecutionFingerprint == oldRecord.ExecutionFingerprint || current.PolicyRevision != "lb-container-v2" {
		t.Fatal("search revision missing or replay policy changed", err)
	}
	for _, pair := range [][2]string{{current.TargetIdentityDigest, oldRecord.TargetIdentityDigest}, {current.ImageManifestDigest, oldRecord.ImageManifestDigest}, {current.DriverDigest, oldRecord.DriverDigest}} {
		if pair[0] == "" || pair[0] != pair[1] {
			t.Fatal("legacy comparison changed unrelated pinned identity", pair)
		}
	}
	states, err := st.ListStates(ctx, storepkg.StateFilters{})
	if err != nil || len(states) != 6 {
		t.Fatal("old cache was overwritten or new checkpoints missing", err, len(states))
	}
	for _, before := range oldStates {
		after, found, err := st.GetState(ctx, before.StateID)
		if err != nil || !found || !reflect.DeepEqual(after, before) {
			t.Fatal("legacy state history changed", err)
		}
	}
	after, found, err := q.GetLiquibaseExecutionForJob(ctx, meta.Jobs[0])
	if err != nil || !found || !reflect.DeepEqual(after, oldRecord) {
		t.Fatal("legacy execution history rewritten", err)
	}
}

type issue173LegacyStoreObserver struct {
	storepkg.Store
	record  bool
	queries []string
}

func (s *issue173LegacyStoreObserver) GetState(ctx context.Context, id string) (storepkg.StateEntry, bool, error) {
	if s.record {
		s.queries = append(s.queries, id)
	}
	return s.Store.GetState(ctx, id)
}

func issue173NativeFileSHA(t *testing.T, path string) string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.New()
	_, readErr := io.Copy(hash, file)
	if err := errors.Join(readErr, file.Close()); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(hash.Sum(nil))
}
