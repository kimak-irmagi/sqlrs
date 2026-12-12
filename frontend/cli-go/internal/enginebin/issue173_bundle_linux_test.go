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
)

// F14 observes real non-root filesystem refusals. An inaccessible available
// bundle cannot authorize PATH fallback or usable executable/driver metadata.
func TestIssue173LinuxArtifactPermissionRefusal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("artifact permission controls require non-root execution")
	}
	for _, kind := range []string{"nonexecutable", "engine-read", "jdbc-read", "bundle-stat"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			engine := writeELF(t, root, "sqlrs-engine", 62)
			path, mode := engine, os.FileMode(0700)
			var read func() error
			switch kind {
			case "jdbc-read":
				path, mode = filepath.Join(root, "lib", JDBCDriverFileName), 0600
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				data := []byte("owned JDBC fixture")
				if err := os.WriteFile(path, data, mode); err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256(data)
				read = func() error {
					got, err := readBundledJDBCWithDigest(engine, "sha256:"+hex.EncodeToString(sum[:]))
					if (err != nil && got != nil) || (err == nil && !bytes.Equal(got, data)) {
						t.Fatalf("driver authority lost: bytes=%d err=%v", len(got), err)
					}
					return err
				}
			case "bundle-stat":
				path = root
				read = func() error {
					lookups := 0
					r := Resolver{Executable: func() (string, error) { return filepath.Join(root, "sqlrs"), nil }, LookPath: func(string) (string, error) { lookups++; return engine, nil }}
					got, err := r.Resolve(Request{Kind: KindHost, TargetOS: "linux", TargetArch: "amd64"})
					if lookups != 0 || (err != nil && got != (Resolved{})) || (err == nil && got.Origin != OriginBundle) {
						t.Fatalf("bundle refusal fell back: %+v lookups=%d err=%v", got, lookups, err)
					}
					return err
				}
			default:
				read = func() error {
					got, err := Validate(engine, "linux", "amd64")
					if err != nil && got != (Validation{}) {
						t.Fatal("refusal returned metadata", got)
					}
					return err
				}
			}
			before, err := os.ReadFile(engine)
			if err != nil {
				t.Fatal(err)
			}
			if err := read(); err != nil {
				t.Fatal("intact artifact refused", err)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			mode = info.Mode().Perm()
			denied := os.FileMode(0)
			if kind == "nonexecutable" {
				denied = 0600
			}
			if kind == "engine-read" {
				denied = 0100
			}
			if err := os.Chmod(path, denied); err != nil {
				t.Fatal(err)
			}
			var once sync.Once
			restore := func() {
				once.Do(func() {
					if err := os.Chmod(path, mode); err != nil {
						t.Error(err)
					}
				})
			}
			t.Cleanup(restore)
			err = read()
			if kind == "nonexecutable" {
				if err == nil || err.Error() != "file is not executable" {
					t.Fatal("nonexecutable engine accepted", err)
				}
			} else if !errors.Is(err, os.ErrPermission) {
				t.Fatal("permission refusal concealed", err)
			}
			restore()
			if err := read(); err != nil {
				t.Fatal("restored artifact refused", err)
			}
			if after, err := os.ReadFile(engine); err != nil || !bytes.Equal(after, before) {
				t.Fatal("refusal changed executable", err)
			}
		})
	}
}
