//go:build !windows

package prepare

import (
	"os"
	"testing"
)

// A01 requires an unprivileged Unix runner so chmod supplies a genuine denial.
func issue171DenyEvictionOpen(t *testing.T, path string) (func(), error) {
	t.Helper()
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	release := func() {
		if err := os.Chmod(path, 0600); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(release)
	file, err := os.OpenFile(path, os.O_RDWR, 0600)
	if file != nil {
		_ = file.Close()
	}
	if !os.IsPermission(err) {
		t.Fatal("native write-open denial not established; use unprivileged runner", err)
	}
	return release, os.ErrPermission
}
