package enginebin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// F14 in issue173-completion-program-2026-12-07.md preserves artifact
// validation: a malformed available bundle cannot become a missing bundle.
func TestIssue173BundledJDBCShapeRefusal(t *testing.T) {
	if got, err := ReadBundledJDBC(""); err == nil || got != nil || !strings.Contains(err.Error(), "engine path is required") {
		t.Fatalf("empty engine acquired a driver: bytes=%d err=%v", len(got), err)
	}
	root := t.TempDir()
	engine := filepath.Join(root, "sqlrs-engine")
	jar := filepath.Join(root, "lib", JDBCDriverFileName)
	if err := os.MkdirAll(jar, 0700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(jar, "foreign")
	if err := os.WriteFile(sentinel, []byte("preserved"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadBundledJDBC(engine); err == nil || got != nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("directory became missing/usable JDBC: bytes=%d err=%v", len(got), err)
	}
	if got, err := os.ReadFile(sentinel); err != nil || string(got) != "preserved" {
		t.Fatal("bundle validation changed foreign contents", err)
	}
	if err := os.Remove(sentinel); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(jar); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadBundledJDBC(engine); err != nil || got != nil {
		t.Fatalf("genuinely missing bundle was replaced: bytes=%d err=%v", len(got), err)
	}
}
