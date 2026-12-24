package prepare

import (
	"errors"
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// A01 uses native Windows sharing denial, repaired before its positive retry.
func issue171DenyEvictionOpen(t *testing.T, path string) (func(), error) {
	t.Helper()
	release := issue174ProjectionShare(t, path, windows.FILE_SHARE_READ)
	file, err := os.OpenFile(path, os.O_RDWR, 0600)
	if file != nil {
		_ = file.Close()
	}
	if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		t.Fatal("native write-open denial not established", err)
	}
	return release, windows.ERROR_SHARING_VIOLATION
}
