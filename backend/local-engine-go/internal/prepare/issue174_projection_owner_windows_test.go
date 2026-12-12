// Audited reuse: issue173-completion-program-2026-12-07.md F05.
package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"

	"golang.org/x/sys/windows"
)

// issue173SharingReadScope keeps native read-denial fixtures independent of
// optional process privileges. Only a cloned token on the pinned test thread is
// modified; the prior thread token is restored before the thread is released.
// This is test setup for the approved F05/F14 native-provider requirements.
func issue173SharingReadScope(t *testing.T) func() {
	t.Helper()
	runtime.LockOSThread()
	var prior windows.Token
	installed := false
	var once sync.Once
	restore := func() {
		once.Do(func() {
			if installed {
				if err := windows.SetThreadToken(nil, prior); err != nil {
					t.Errorf("restore native sharing thread token: %v", err)
					// Keep this thread pinned until the test goroutine exits, rather
					// than allowing an unknown security context to be reused.
					if prior != 0 {
						_ = prior.Close()
					}
					return
				}
			}
			if prior != 0 {
				if err := prior.Close(); err != nil {
					t.Error(err)
				}
			}
			runtime.UnlockOSThread()
		})
	}
	t.Cleanup(restore)
	access := uint32(windows.TOKEN_QUERY | windows.TOKEN_DUPLICATE | windows.TOKEN_IMPERSONATE)
	if err := windows.OpenThreadToken(windows.CurrentThread(), access, true, &prior); errors.Is(err, windows.ERROR_NO_TOKEN) {
		prior = 0
	} else if err != nil {
		t.Fatal("read original native sharing thread token", err)
	}
	source := prior
	if source == 0 {
		if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY|windows.TOKEN_DUPLICATE, &source); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := source.Close(); err != nil {
				t.Error(err)
			}
		}()
	}
	var restricted windows.Token
	if err := windows.DuplicateTokenEx(source, windows.TOKEN_QUERY|windows.TOKEN_IMPERSONATE|windows.TOKEN_ADJUST_PRIVILEGES, nil, windows.SecurityImpersonation, windows.TokenImpersonation, &restricted); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := restricted.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := windows.AdjustTokenPrivileges(restricted, true, nil, 0, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := windows.SetThreadToken(nil, restricted); err != nil {
		t.Fatal(err)
	}
	installed = true
	return restore
}

// O02/O03 use native Windows share denial, not chmod assumptions or a product
// syscall hook. Only the test-owned marker/staging file is opened exclusively.
func issue174ProjectionExclusive(t *testing.T, path string) func() {
	t.Helper()
	restoreToken := issue173SharingReadScope(t)
	readable, err := os.Open(path)
	if err != nil {
		t.Fatal("native sharing fixture is unreadable before lock", err)
	}
	if err := readable.Close(); err != nil {
		t.Fatal(err)
	}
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
			restoreToken()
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
