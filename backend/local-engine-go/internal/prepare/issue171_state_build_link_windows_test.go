package prepare

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Directory junctions exercise a real Windows reparse point without requiring
// SeCreateSymbolicLinkPrivilege. The foreign sentinel and link both survive.
func issue171BuildForeignLink(t *testing.T, root string) (string, string) {
	t.Helper()
	target := filepath.Join(root, "foreign-directory")
	link := filepath.Join(root, "link")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Fatalf("junction prerequisite: %v: %s", err, output)
	}
	return link, filepath.Join(target, "foreign")
}
