//go:build !windows

package prepare

import (
	"os"
	"path/filepath"
	"testing"
)

func issue171BuildForeignLink(t *testing.T, root string) (string, string) {
	t.Helper()
	foreign := filepath.Join(root, "foreign")
	link := filepath.Join(root, "link")
	if err := os.Symlink(foreign, link); err != nil {
		t.Fatal(err)
	}
	return link, foreign
}
