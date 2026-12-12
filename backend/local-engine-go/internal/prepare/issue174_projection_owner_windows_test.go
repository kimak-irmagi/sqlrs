// Audited reuse: issue173-completion-program-2026-12-07.md F05.
package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"golang.org/x/sys/windows"
)

// O02/O03 use native Windows share denial, not chmod assumptions or a product
// syscall hook. Only the test-owned marker/staging file is opened exclusively.
func issue174ProjectionExclusive(t *testing.T, path string) func() {
	t.Helper()
	// Open the physical spelling for the native handle; product reads keep
	// the original locator and must independently observe sharing denial.
	nativePath, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(nativePath)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal("cannot establish native sharing-denial fixture", err)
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
	// Establish the native read-denial prerequisite independently of the
	// product reader. A valid handle alone does not prove the intended fault.
	probe, probeErr := os.Open(path)
	if probe != nil {
		var held, opened windows.ByHandleFileInformation
		heldErr := windows.GetFileInformationByHandle(handle, &held)
		openedErr := windows.GetFileInformationByHandle(windows.Handle(probe.Fd()), &opened)
		t.Logf("sharing prerequisite: locator=%q native=%q held=%+v (%v) opened=%+v (%v)", path, nativePath, held, heldErr, opened, openedErr)
		if err := probe.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if !errors.Is(probeErr, windows.ERROR_SHARING_VIOLATION) {
		t.Fatalf("native sharing-denial prerequisite not established: %v", probeErr)
	}
	return close
}

func TestIssue174ProjectionWindowsMarkerSharing(t *testing.T) {
	for _, operation := range []string{"cleanup", "close", "reopen"} {
		t.Run(operation, func(t *testing.T) {
			o, j, c, a := newIssue174Projection(t)
			ref, err := c.protectedRef(strings.Repeat("b", 24))
			if err != nil {
				t.Fatal(err)
			}
			before := issue174ProjectionInventory(t, o.root)
			unlock := issue174ProjectionExclusive(t, filepath.Join(j.root, "owner.json"))
			switch operation {
			case "cleanup":
				err = o.CleanupJob(t.Context(), a.intent)
			case "close":
				err = c.Close()
			case "reopen":
				_, err = o.reopenCopy(t.Context(), a.job, ref)
			}
			if err == nil {
				t.Fatal("unreadable native marker granted authority")
			}
			unlock()
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
				t.Fatal("native marker read failure changed payload")
			}
			if err := o.CleanupJob(t.Context(), a.intent); err != nil {
				t.Fatal("native sharing recovery lost cleanup locator", err)
			}
		})
	}
}

func TestIssue174ProjectionWindowsPublicationSharing(t *testing.T) {
	for _, boundary := range []string{"pending-remove", "marker-publish"} {
		t.Run(boundary, func(t *testing.T) {
			a := &issue174ProjectionAuthority{job: "native-publication"}
			o, err := newLiquibaseProjectionOwner(filepath.Join(t.TempDir(), "materialized"), a)
			if err != nil {
				t.Fatal(err)
			}
			var unlock func()
			o.hook = func(cut string) error {
				if cut != "before:ownership_publish" {
					return nil
				}
				if boundary == "pending-remove" {
					return errIssue174WorkflowRefused
				}
				unlock = issue174ProjectionExclusive(t, filepath.Join(o.job(a.job).root, "owner.pending"))
				return nil
			}
			if _, err := o.OpenJob(t.Context(), a.job); err == nil {
				t.Fatal("native publication control missed staging boundary")
			}
			if boundary == "pending-remove" {
				unlock = issue174ProjectionExclusive(t, filepath.Join(o.job(a.job).root, "owner.pending"))
				o.hook = nil
				if _, err := o.OpenJob(t.Context(), a.job); err == nil {
					t.Fatal("native locked pending file was adopted")
				}
			}
			if unlock == nil {
				t.Fatal("native sharing boundary was not reached")
			}
			if _, err := os.Stat(filepath.Join(o.job(a.job).root, "owner.json")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("refused native publication created marker", err)
			}
			unlock()
			o.hook = nil
			if _, err := o.OpenJob(t.Context(), a.job); err != nil {
				t.Fatal("native publication could not resume after sharing denial", err)
			}
		})
	}
}
