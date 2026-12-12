package fileops

import (
	"io"
	"io/fs"
	"path/filepath"
	"testing"
)

// F01 of issue174-s01-residual-plan-2026-11-18: default operations act on
// genuine owned files, including the staged handle and exclusive publication.
func TestNativeOwnedFiles(t *testing.T) {
	n := Native{}
	root := t.TempDir()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(n.MkdirAll(filepath.Join(root, "parent"), 0700))
	check(n.Mkdir(filepath.Join(root, "empty"), 0700))
	dir, err := n.MkdirTemp(root, "stage-")
	check(err)
	f, err := n.CreateTemp(dir, "payload-")
	check(err)
	check(f.Chmod(0600))
	_, err = f.Write([]byte("owned"))
	check(err)
	check(f.Sync())
	check(f.Close())
	link := filepath.Join(root, "link")
	check(n.Link(f.Name(), link))
	r, err := n.Open(link)
	check(err)
	body, err := io.ReadAll(r)
	check(err)
	check(r.Close())
	if string(body) != "owned" {
		t.Fatal("wrong staged bytes")
	}
	check(n.Chmod(link, 0600))
	info, err := n.Lstat(link)
	check(err)
	if !info.Mode().IsRegular() || info.Size() != 5 {
		t.Fatal("wrong inode")
	}
	check(n.WriteFile(filepath.Join(root, "parent", "other"), []byte("other"), 0600))
	body, err = n.ReadFile(filepath.Join(root, "parent", "other"))
	check(err)
	if string(body) != "other" {
		t.Fatal("wrong ordinary bytes")
	}
	entries, err := n.ReadDir(dir)
	check(err)
	if len(entries) != 1 {
		t.Fatal("staged file missing")
	}
	count := 0
	check(n.WalkDir(dir, func(_ string, _ fs.DirEntry, err error) error { count++; return err }))
	if count != 2 {
		t.Fatal("wrong traversal", count)
	}
	check(n.Rename(link, filepath.Join(root, "renamed")))
	check(n.Remove(filepath.Join(root, "renamed")))
	check(n.RemoveAll(dir))
}
