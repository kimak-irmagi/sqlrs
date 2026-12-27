//go:build linux || darwin

package prepare

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/store"
)

// E03/C01-C03 require actual non-root filesystem refusals, as approved in
// issue173-linux-prepare-residual-2026-12-11.md and capacity failure semantics.
type issue173ResidualStateFixture struct {
	m       *PrepareService
	p       preparedRequest
	db      *sql.DB
	fs      *fakeStateFS
	runtime *managedFailureRuntime
	stateID string
	paths   statePaths
	payload []byte
}

func issue173ResidualState(t *testing.T) issue173ResidualStateFixture {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Fatal("residual permission qualification requires a non-root process")
	}
	m, p, db, fs, runtime := managedExecutionFixture(t)
	stateID := strings.Repeat("d", 64)
	paths, err := resolveStatePaths(m.stateStoreRoot, p.effectiveImageID(), stateID, fs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.stateDir, 0700); err != nil {
		t.Fatal(err)
	}
	payload := []byte("owned residual state payload")
	for name, data := range map[string][]byte{"PG_VERSION": []byte("17"), "data": payload} {
		if err := os.WriteFile(filepath.Join(paths.stateDir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.store.CreateState(t.Context(), store.StateCreate{
		StateID: stateID, StateFingerprint: stateID, ImageID: p.effectiveImageID(),
		PrepareKind: "psql", PrepareArgsNormalized: p.argsNormalized, CreatedAt: "2026-12-01T00:00:00Z",
		LineageRef: p.managed.LineageRef, IdentityDigest: p.managed.IdentityDigest,
	}); err != nil {
		t.Fatal(err)
	}
	m.config = &fakeConfigStore{values: map[string]any{
		"cache.capacity.maxBytes": int64(1024), "cache.capacity.reserveBytes": int64(0),
		"cache.capacity.highWatermark": 0.90, "cache.capacity.lowWatermark": 0.80,
		"cache.capacity.minStateAge": "0s",
	}}
	return issue173ResidualStateFixture{m: m, p: p, db: db, fs: fs, runtime: runtime,
		stateID: stateID, paths: paths, payload: payload}
}

// Chmod is confined to a real owned directory. Both explicit restoration and
// cleanup restoration run before the fixture's database and directory cleanup.
func issue173ResidualChmod(t *testing.T, root, path string, mode os.FileMode) func() {
	t.Helper()
	owned, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(owned, target)
	if err != nil || !filepath.IsAbs(owned) || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		t.Fatal("permission target escaped the owned fixture", path, err)
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		t.Fatal("permission target is not an owned directory", path, err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	restore := func() {
		if err := os.Chmod(path, info.Mode().Perm()); err != nil {
			t.Error("cannot restore fixture permissions", path, err)
		}
	}
	t.Cleanup(restore)
	return restore
}

func (f issue173ResidualStateFixture) assertUnchanged(t *testing.T, before map[string][]string, peer *sql.DB) {
	t.Helper()
	if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
		t.Fatal("measurement/inspection changed persistent ownership or catalog rows")
	}
	for name, expected := range map[string][]byte{"PG_VERSION": []byte("17"), "data": f.payload} {
		data, err := os.ReadFile(filepath.Join(f.paths.stateDir, name))
		if err != nil || !reflect.DeepEqual(data, expected) {
			t.Fatal("measurement/inspection changed state bytes", name, err)
		}
	}
	if len(f.fs.removeCalls) != 0 || len(f.fs.snapshotCalls) != 0 || len(f.runtime.initCalls) != 0 || len(f.runtime.startCalls) != 0 || len(f.m.psql.(*fakePsqlRunner).runs) != 0 {
		t.Fatal("capacity/inspection advanced into disposal, execution or publication")
	}
}

func TestIssue173ResidualCachedInspectionPermission(t *testing.T) {
	f := issue173ResidualState(t)
	peer := issue174ManagerPeer(t, f.db)
	before := issue174ManagerInventory(t, peer)
	if dirty, failure := f.m.snapshot.invalidateDirtyCachedState(t.Context(), "residual-inspection", f.p, f.stateID); dirty || failure != nil {
		t.Fatal("valid cached-state control was invalidated", dirty, failure)
	}
	restore := issue173ResidualChmod(t, f.m.stateStoreRoot, f.paths.stateDir, 0)
	if _, err := os.Stat(filepath.Join(f.paths.stateDir, "PG_VERSION")); !os.IsPermission(err) {
		t.Fatal("fixture did not establish actual inspection denial", err)
	}
	dirty, failure := f.m.snapshot.invalidateDirtyCachedState(t.Context(), "residual-inspection", f.p, f.stateID)
	restore()
	if dirty || failure == nil || failure.Code != "internal_error" || failure.Message != "cannot inspect cached state PG_VERSION" || !strings.Contains(failure.Details, "permission denied") {
		t.Fatal("inspection denial was treated as absence or lost its cause", dirty, failure)
	}
	f.assertUnchanged(t, before, peer)
}

func TestIssue173ResidualNativeCapacityMeasurement(t *testing.T) {
	f := issue173ResidualState(t)
	peer := issue174ManagerPeer(t, f.db)
	before := issue174ManagerInventory(t, peer)
	engine := filepath.Dir(filepath.Dir(f.paths.statesDir))
	foreign := filepath.Join(f.m.stateStoreRoot, "jobs", "foreign", "runtime", "sentinel")
	if err := os.MkdirAll(filepath.Dir(foreign), 0700); err != nil {
		t.Fatal(err)
	}
	sentinel := []byte(strings.Repeat("foreign", 1024))
	for _, path := range []string{filepath.Join(f.m.stateStoreRoot, "engines", "note"), filepath.Join(engine, "version-note"), foreign} {
		if err := os.WriteFile(path, sentinel, 0600); err != nil {
			t.Fatal(err)
		}
	}
	usage, err := measureCacheUsage(f.m.stateStoreRoot)
	if err != nil || usage != int64(len(f.payload)+len("17")) {
		t.Fatal("native usage included non-cache files or lost state bytes", usage, err)
	}
	if failure := f.m.ensureCacheCapacity(t.Context(), "residual-capacity", "prepare_step"); failure != nil {
		t.Fatal("under-budget native preflight did not succeed", failure)
	}
	for _, path := range []string{filepath.Join(f.m.stateStoreRoot, "engines", "note"), filepath.Join(engine, "version-note"), foreign} {
		if data, err := os.ReadFile(path); err != nil || !reflect.DeepEqual(data, sentinel) {
			t.Fatal("capacity control changed a non-cache sentinel", path, err)
		}
	}
	f.assertUnchanged(t, before, peer)
}

func TestIssue173ResidualCapacityPermissionRefusals(t *testing.T) {
	for _, mode := range []string{"engine-list", "version-list", "state-walk"} {
		t.Run(mode, func(t *testing.T) {
			f := issue173ResidualState(t)
			peer := issue174ManagerPeer(t, f.db)
			before := issue174ManagerInventory(t, peer)
			if failure := f.m.ensureCacheCapacity(t.Context(), "residual-capacity", "prepare_step"); failure != nil {
				t.Fatal("native measurement positive control failed", failure)
			}
			denied := filepath.Join(f.m.stateStoreRoot, "engines")
			if mode == "version-list" {
				denied = filepath.Dir(filepath.Dir(f.paths.statesDir))
			} else if mode == "state-walk" {
				denied = f.paths.stateDir
			}
			restore := issue173ResidualChmod(t, f.m.stateStoreRoot, denied, 0)
			_, original := os.ReadDir(denied)
			if !os.IsPermission(original) {
				t.Fatal("native listing/walk denial was not established", original)
			}
			failure := f.m.ensureCacheCapacity(t.Context(), "residual-capacity", "prepare_step")
			restore()
			var details map[string]any
			if failure == nil || failure.Code != "cache_enforcement_unavailable" || failure.Message != "cannot measure cache usage" || json.Unmarshal([]byte(failure.Details), &details) != nil || details["phase"] != "prepare_step" || details["error"] != original.Error() {
				t.Fatal("measurement refusal lost original cause/phase", failure, original)
			}
			if _, err := os.Lstat(filepath.Join(f.m.stateStoreRoot, evictLockFileName)); !os.IsNotExist(err) {
				t.Fatal("failed measurement attempted eviction", err)
			}
			f.assertUnchanged(t, before, peer)
		})
	}
}

func TestIssue173ResidualEvictionLockPermission(t *testing.T) {
	f := issue173ResidualState(t)
	f.m.config.(*fakeConfigStore).values["cache.capacity.maxBytes"] = int64(16)
	peer := issue174ManagerPeer(t, f.db)
	before := issue174ManagerInventory(t, peer)
	usage, err := measureCacheUsage(f.m.stateStoreRoot)
	if err != nil || usage <= 16 {
		t.Fatal("native fixture did not establish actual capacity pressure", usage, err)
	}
	foreign := filepath.Join(f.m.stateStoreRoot, "foreign.lock")
	if err := os.WriteFile(foreign, []byte("foreign lock"), 0600); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(f.m.stateStoreRoot, evictLockFileName)
	if _, err := os.Lstat(lock); !os.IsNotExist(err) {
		t.Fatal("exclusive target lock already exists", err)
	}
	restore := issue173ResidualChmod(t, f.m.stateStoreRoot, f.m.stateStoreRoot, 0500)
	failure := f.m.ensureCacheCapacity(t.Context(), "residual-capacity", "prepare_step")
	restore()
	var details map[string]any
	if failure == nil || failure.Code != "cache_enforcement_unavailable" || failure.Message != "cannot acquire cache eviction lock" || json.Unmarshal([]byte(failure.Details), &details) != nil || details["phase"] != "prepare_step" {
		t.Fatal("eviction lock refusal lost classification/phase", failure)
	}
	cause, ok := details["error"].(string)
	if !ok || !strings.Contains(cause, lock) || !strings.Contains(cause, "permission denied") {
		t.Fatal("eviction lock refusal lost its original cause", details)
	}
	if _, err := os.Lstat(lock); !os.IsNotExist(err) {
		t.Fatal("refused eviction created a lock", err)
	}
	if data, err := os.ReadFile(foreign); err != nil || string(data) != "foreign lock" {
		t.Fatal("refused eviction touched a foreign lock", err)
	}
	f.assertUnchanged(t, before, peer)
}
