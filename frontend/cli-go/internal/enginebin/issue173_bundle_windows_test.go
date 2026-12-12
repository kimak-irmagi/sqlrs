package enginebin

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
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

// F14 uses an actual owned-file sharing denial, with intact controls before
// and after it. Chmod is not a Windows read-permission observation.
func TestIssue173WindowsArtifactReadRefusal(t *testing.T) {
	for _, kind := range []string{"engine", "jdbc"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			engine := writeELF(t, root, "sqlrs-engine", 62)
			path := engine
			var read func() error
			if kind == "engine" {
				read = func() error {
					got, err := Validate(engine, "linux", "amd64")
					if err != nil && got != (Validation{}) {
						t.Fatal("read refusal returned executable metadata", got)
					}
					return err
				}
			} else {
				path = filepath.Join(root, "lib", JDBCDriverFileName)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				data := []byte("owned JDBC fixture")
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256(data)
				read = func() error {
					got, err := readBundledJDBCWithDigest(engine, "sha256:"+hex.EncodeToString(sum[:]))
					if (err != nil && got != nil) || (err == nil && !bytes.Equal(got, data)) {
						t.Fatalf("driver read lost exact-byte authority: bytes=%d err=%v", len(got), err)
					}
					return err
				}
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := read(); err != nil {
				t.Fatal("intact artifact refused", err)
			}
			restoreToken := issue173SharingReadScope(t)
			readable, err := os.Open(path)
			if err != nil {
				t.Fatal("native artifact is unreadable before lock", err)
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
				t.Fatal("cannot establish sharing denial", err)
			}
			var once sync.Once
			unlock := func() {
				once.Do(func() {
					if err := windows.CloseHandle(handle); err != nil {
						t.Error(err)
					}
					restoreToken()
				})
			}
			t.Cleanup(unlock)
			// Independently establish F14's native read-denial prerequisite.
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
				t.Fatalf("native artifact sharing-denial prerequisite not established: %v", probeErr)
			}
			err = read()
			var pathErr *os.PathError
			if !errors.As(err, &pathErr) || pathErr.Op != "open" || pathErr.Path != path || !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
				t.Fatal("sharing refusal was hidden or treated as absence", err)
			}
			unlock()
			if err := read(); err != nil {
				t.Fatal("restored artifact refused", err)
			}
			if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, before) {
				t.Fatal("read refusal changed artifact bytes", err)
			}
		})
	}
}
