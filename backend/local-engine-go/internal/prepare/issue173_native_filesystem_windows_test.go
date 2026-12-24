// F05/F07: native refusals on exclusively owned files, without global hooks.
package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// A real read-sharing denial must propagate from capacity measurement, preserve
// the tree, and allow a successful retry after the owner releases the handle.
// See issue173-completion-program-2026-12-07.md F05/F07.
func TestIssue173CapacityWindowsEnumerationRefusal(t *testing.T) {
	for _, level := range []string{"store", "engines", "engine"} {
		t.Run(level, func(t *testing.T) {
			root := t.TempDir()
			states := filepath.Join(root, "engines", "postgres", "v17", "states")
			if err := os.MkdirAll(states, 0700); err != nil {
				t.Fatal(err)
			}
			payload := filepath.Join(states, "owned")
			original := []byte("independent cache payload\n")
			if err := os.WriteFile(payload, original, 0600); err != nil {
				t.Fatal(err)
			}
			var path string
			switch level {
			case "store":
				path = root
			case "engines":
				path = filepath.Join(root, "engines")
			case "engine":
				path = filepath.Join(root, "engines", "postgres")
			}
			release := issue174ProjectionShare(t, path, windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE)
			if _, err := os.ReadDir(path); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
				t.Fatal("native directory read denial prerequisite", err)
			}
			if level == "store" {
				if _, err := measureStoreUsage(root); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
					t.Fatal("store measurement concealed unavailable inventory", err)
				}
			} else {
				if _, err := measureCacheUsage(root); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
					t.Fatal("cache measurement concealed unavailable inventory", err)
				}
			}
			release()
			if got, err := os.ReadFile(payload); err != nil || !reflect.DeepEqual(got, original) {
				t.Fatal("failed observation changed cache payload", err)
			}
			if n, err := measureCacheUsage(root); err != nil || n < int64(len(original)) {
				t.Fatal("capacity observation did not recover", n, err)
			}
		})
	}
}

// OT171-03: genuine Windows open denial preserves bytes and callback authority.
// Repair permits descriptor acquisition; the persistent file is not deleted.
// See docs/architecture/issue171-test-program-2026-12-13.md.
func TestIssue173CapacityWindowsStaleLockDeletionRefusal(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, evictLockFileName)
	original := []byte("owned stale lock\n")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-24 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	release := issue174ProjectionShare(t, path, windows.FILE_SHARE_READ)
	called := false
	if err := withEvictLock(t.Context(), root, func() error { called = true; return nil }); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) || called {
		t.Fatal("open failure granted lock or lost cause", err, called)
	}
	if got, err := os.ReadFile(path); err != nil || !reflect.DeepEqual(got, original) {
		t.Fatal("failed descriptor acquisition changed contents", err)
	}
	release()
	if err := withEvictLock(t.Context(), root, func() error { called = true; return nil }); err != nil || !called {
		t.Fatal("lock did not recover after release", err, called)
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		t.Fatal("successful release lost persistent descriptor file", err)
	}
	if got, err := os.ReadFile(path); err != nil || !reflect.DeepEqual(got, original) {
		t.Fatal("repaired descriptor acquisition changed original bytes", err)
	}
}

// Initializing a base must stop before InitBase when removing its old owned
// contents fails. Native sharing denial is not an initialization permission.
func TestIssue173BaseWindowsResetRefusal(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "old-owned-payload")
	original := []byte("preserve on failed reset\n")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	release := issue174ProjectionShare(t, path, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE)
	rt := &fakeRuntime{}
	m := newManagerWithDeps(t, &fakeStore{}, newQueueStore(t), &testDeps{runtime: rt})
	if err := m.ensureBaseState(t.Context(), "postgres:17", root); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		t.Fatal("base reset lost native denial", err)
	}
	if len(rt.initCalls) != 0 {
		t.Fatal("reset failure reached initialization", len(rt.initCalls))
	}
	if got, err := os.ReadFile(path); err != nil || !reflect.DeepEqual(got, original) {
		t.Fatal("failed reset changed payload", err)
	}
	if initMarkerExists(root) {
		t.Fatal("failed reset published initialized marker")
	}
	release()
	if err := m.ensureBaseState(t.Context(), "postgres:17", root); err != nil || len(rt.initCalls) != 1 || !initMarkerExists(root) {
		t.Fatal("released base did not initialize exactly once", err, len(rt.initCalls))
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("successful reset retained stale payload", err)
	}
}
