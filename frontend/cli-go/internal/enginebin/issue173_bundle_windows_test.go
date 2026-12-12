package enginebin

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"golang.org/x/sys/windows"
)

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
