package inputset

import (
	"os"
	"path/filepath"
	"testing"
)

// F14: object reads outside the selected repository cannot acquire an object
// identity, bytes or directory metadata, even if the host file is readable.
func TestIssue173GitObjectBoundaryRefusesForeignInputs(t *testing.T) {
	root, foreign := t.TempDir(), filepath.Join(t.TempDir(), "foreign.sql")
	const sentinel = "foreign source must survive\n"
	if err := os.WriteFile(foreign, []byte(sentinel), 0600); err != nil {
		t.Fatal(err)
	}
	view := NewGitRevFileSystem(root, "HEAD")
	if oid, err := view.BlobOID(foreign); err == nil || oid != "" {
		t.Fatal("foreign blob identity", oid, err)
	}
	if data, err := view.ReadFile(foreign); err == nil || data != nil {
		t.Fatal("foreign bytes", err)
	}
	if info, err := view.Stat(foreign); err == nil || info != nil {
		t.Fatal("foreign metadata", err)
	}
	if entries, err := view.ReadDir(foreign); err == nil || entries != nil {
		t.Fatal("foreign enumeration", err)
	}
	if oid, err := view.BlobOID(root); err == nil || oid != "" {
		t.Fatal("repository root became a blob", oid, err)
	}
	data, err := os.ReadFile(foreign)
	if err != nil || string(data) != sentinel {
		t.Fatal("boundary refusal modified foreign bytes", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("boundary refusal mutated repository", err)
	}
}
