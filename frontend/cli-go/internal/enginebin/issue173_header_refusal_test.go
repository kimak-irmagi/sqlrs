package enginebin

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// F14: an unavailable executable header cannot produce usable metadata or
// conceal the OS read refusal. No additional product dependency is introduced.
func TestIssue173UnavailableHeaderRefusesMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owned-engine")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	format, arch, err := inspect(file)
	if !errors.Is(err, os.ErrClosed) || format != "" || arch != "" {
		t.Fatalf("unavailable header became usable: format=%q arch=%q err=%v", format, arch, err)
	}
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Fatal("inspection modified the owned artifact", err)
	}
}
