// Audited F05/F07 reuse: existing native OS/provider capabilities only.
package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"golang.org/x/sys/windows"
)

// O02/O03/T03: native Windows share denial at directory enumeration and actual
// payload/copy/job deletion. The handle belongs exclusively to a test-owned
// projection. See issue174-coverage-program-2026-11-18.md. No native runtime
// absence proof is supplied by this filesystem qualification.
func issue174ProjectionShare(t *testing.T, path string, sharing uint32) func() {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	flags := uint32(windows.FILE_ATTRIBUTE_NORMAL)
	if info.IsDir() {
		flags |= windows.FILE_FLAG_BACKUP_SEMANTICS
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, sharing, nil, windows.OPEN_EXISTING, flags, 0)
	if err != nil {
		t.Fatal("cannot establish native sharing fixture", err)
	}
	var once sync.Once
	close := func() {
		once.Do(func() {
			if err := windows.CloseHandle(handle); err != nil {
				t.Error(err)
			}
		})
	}
	t.Cleanup(close)
	return close
}

func TestIssue174ProjectionWindowsEnumerationRefusal(t *testing.T) {
	for _, level := range []string{"job", "copies", "copy", "payload"} {
		t.Run(level, func(t *testing.T) {
			o, j, c, a := newIssue174Projection(t)
			if marked, _, err := j.validate(); err != nil || !marked {
				t.Fatal("normal complete projection control failed", err)
			}
			path := j.root
			switch level {
			case "copies":
				path = filepath.Join(j.root, "copies")
			case "copy":
				path = c.root
			case "payload":
				path = c.Sources
			}
			before := issue174ProjectionInventory(t, o.root)
			release := issue174ProjectionShare(t, path, windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE)
			if _, err := os.ReadDir(path); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
				t.Fatal("fixture did not reach actual directory read denial", err)
			}
			if err := o.CleanupJob(t.Context(), a.intent); err == nil {
				t.Fatal("unreadable owned subtree granted deletion authority")
			}
			if err := c.Close(); err == nil {
				t.Fatal("copy close ignored unreadable complete ownership")
			}
			release()
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
				t.Fatal("enumeration refusal removed payload or changed ownership")
			}
			if err := o.CleanupJob(t.Context(), a.intent); err != nil {
				t.Fatal("native enumeration recovery lost original cleanup identity", err)
			}
			if err := o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent); err != nil {
				t.Fatal("continued cleanup left projection", err)
			}
		})
	}
}

func TestIssue174ProjectionWindowsDeleteRefusal(t *testing.T) {
	for _, level := range []string{"payload", "copy", "job"} {
		t.Run(level, func(t *testing.T) {
			o, j, c, a := newIssue174Projection(t)
			other, err := j.AllocateCopy(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(other.Sources, "preserved"), []byte("other copy"), 0600); err != nil {
				t.Fatal(err)
			}
			otherBefore := issue174ProjectionInventory(t, other.root)
			path := j.root
			if level == "copy" {
				path = c.root
			}
			if level == "payload" {
				path = filepath.Join(c.Sources, "nested", "owned")
				if err := os.Chmod(path, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if marked, _, err := j.validate(); err != nil || !marked {
				t.Fatal("normal deletion control lost complete ownership", err)
			}
			release := issue174ProjectionShare(t, path, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE)
			if level == "copy" {
				err = c.Close()
			} else {
				err = o.CleanupJob(t.Context(), a.intent)
			}
			if err == nil {
				t.Fatal("native deletion refusal reported cleanup success")
			}
			// At this point a directory target must already be empty: otherwise an
			// earlier structural failure could masquerade as the required sharing cut.
			if level != "payload" {
				entries, err := os.ReadDir(path)
				if err != nil || len(entries) != 0 {
					t.Fatal("delete boundary was not reached on an empty owned directory", err, len(entries))
				}
			}
			if err := os.Remove(path); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
				t.Fatal("fixture did not reach actual native delete denial", err)
			}
			if level == "copy" && !reflect.DeepEqual(otherBefore, issue174ProjectionInventory(t, other.root)) {
				t.Fatal("per-copy failure deleted another copy")
			}
			if level != "job" {
				if _, err := os.Stat(filepath.Join(j.root, "owner.json")); err != nil {
					t.Fatal("partial deletion lost the job owner marker", err)
				}
			}
			release()
			if level == "copy" {
				if err := c.Close(); err != nil {
					t.Fatal("copy deletion could not resume", err)
				}
				if !reflect.DeepEqual(otherBefore, issue174ProjectionInventory(t, other.root)) {
					t.Fatal("resumed per-copy close removed another copy")
				}
			}
			if err := o.CleanupJob(t.Context(), a.intent); err != nil {
				t.Fatal("partial native cleanup lost its original locator", err)
			}
			if err := o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent); err != nil {
				t.Fatal("continued native deletion left projection", err)
			}
			if err := c.Close(); err != nil {
				t.Fatal("late copy close recreated or refused already removed parent", err)
			}
		})
	}
}
