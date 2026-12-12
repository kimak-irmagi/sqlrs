package driverbundle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
)

// D01/D02: malformed retained references and invalid parent namespaces cannot
// acquire an artifact or cleanup handle. Keep native zero/default construction.
func TestS01DriverAdmissionEdges(t *testing.T) {
	root := physicalDriverTestRoot(t)
	s := New(filepath.Join(root, "cas"), filepath.Join(root, "engine"))
	if s.expectedDigest != DriverDigest {
		t.Fatal("default release checksum changed")
	}
	if _, e := (Store{}).Publish(t.Context()); e == nil {
		t.Fatal("empty store accepted")
	}
	if _, e := locatePackaged(""); e == nil {
		t.Fatal("empty executable accepted")
	}
	if e := verifyFile(fileops.Native{}, filepath.Join(root, "unused"), "bad"); e == nil {
		t.Fatal("bad checksum admitted")
	}
	if e := driverProjectionParents(fileops.Native{}, "relative"); e == nil {
		t.Fatal("relative parent admitted")
	}
	if e := (*Materialized)(nil).Close(); e != nil {
		t.Fatal(e)
	}
	if e := (&Materialized{}).Close(); e != nil {
		t.Fatal(e)
	}
	for _, b := range []Binding{{}, {Mode: "embedded"}, {Mode: "mounted", Digest: DriverDigest}, {Mode: "mounted", Digest: "foreign", ArtifactRef: "foreign"}} {
		if h, e := s.Materialize(t.Context(), b, filepath.Join(root, "view")); e == nil || h != nil {
			t.Fatal("invalid driver binding admitted", e)
		}
		if h, e := s.OpenMaterialized(t.Context(), b, filepath.Join(root, "view")); e == nil || h != nil {
			t.Fatal("invalid retained binding admitted", e)
		}
	}
	p := filepath.Join(root, "parent-file")
	if e := os.WriteFile(p, []byte("preserve"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := driverProjectionParents(fileops.Native{}, p); e == nil {
		t.Fatal("file adopted as a directory")
	}
}
