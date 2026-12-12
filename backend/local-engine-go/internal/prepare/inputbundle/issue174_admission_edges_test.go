package inputbundle

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// B01/B02/B03: reject malformed admission before granting any artifact identity.
func TestS01InputAdmissionEdges(t *testing.T) {
	ctx := t.Context()
	root := physicalInputTestRoot(t)
	s := Store{Root: filepath.Join(root, "cas")}
	if _, e := (Store{}).PublishBlob(ctx, []byte("a")); e == nil {
		t.Fatal("empty root accepted")
	}
	if _, e := s.PublishBlob(ctx, nil); e == nil {
		t.Fatal("empty blob accepted")
	}
	if _, e := s.ReadManifest(BundleRef{}); e == nil {
		t.Fatal("empty reference accepted")
	}
	if _, e := s.PublishRoots(ctx, nil); e == nil {
		t.Fatal("no mounted roots accepted")
	}
	if _, e := s.PublishMixed(ctx, nil, nil); e == nil {
		t.Fatal("empty bundle accepted")
	}
	dir := filepath.Join(root, "source")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := s.PublishRoots(ctx, []MountedRoot{{Path: "sql", Source: dir}, {Path: "sql", Source: dir}}); e == nil {
		t.Fatal("duplicate root accepted")
	}
	if _, e := s.Publish(ctx, []File{{Path: "a", Source: dir}}); e == nil {
		t.Fatal("directory became a regular source")
	}
	if _, e := s.PublishMixed(ctx, nil, []MemoryFile{{Path: "../escape", Data: []byte("a")}}); e == nil {
		t.Fatal("unsafe memory path accepted")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e := s.PublishMixed(cancelled, nil, []MemoryFile{{Path: "a", Data: []byte("a")}}); e == nil {
		t.Fatal("cancelled memory publication accepted")
	}
	if _, e := s.Publish(cancelled, []File{{Path: "a", Source: dir}}); e == nil {
		t.Fatal("cancelled capture accepted")
	}
	blob := []byte("nonregular")
	if e := os.Mkdir(s.blobPath(hash(blob)), 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := s.PublishBlob(ctx, blob); e == nil {
		t.Fatal("directory adopted as blob")
	}
	ref, e := s.PublishMixed(ctx, nil, []MemoryFile{{Path: "a", Data: []byte("a")}})
	if e != nil {
		t.Fatal(e)
	}
	if e := s.Materialize(ctx, ref, ""); e == nil {
		t.Fatal("empty view destination accepted")
	}
	if e := s.Materialize(cancelled, ref, filepath.Join(root, "cancelled-view")); e == nil {
		t.Fatal("cancelled materialization accepted")
	}
}

// B05: a real successful exclusive link with a lost reply may settle only by
// reading the exact content; it must never overwrite a competing inode.
func TestS01BlobLinkSettlement(t *testing.T) {
	root := physicalInputTestRoot(t)
	c := &s01BundleOps{linkAfter: true}
	s := NewWithFileOps(root, c)
	digest, e := s.PublishBlob(t.Context(), []byte("committed"))
	if e != nil || digest != hash([]byte("committed")) {
		t.Fatal("exact readback did not settle committed link", e)
	}
	b, e := s.ReadBlob(t.Context(), digest, 1024)
	if e != nil || string(b) != "committed" {
		t.Fatal("settlement lost exact bytes", e)
	}
}

// B02: the native walker reports an actual vanished directory at its callback.
func TestS01MountedRootVanished(t *testing.T) {
	root := physicalInputTestRoot(t)
	source := filepath.Join(root, "source")
	if e := os.Mkdir(source, 0700); e != nil {
		t.Fatal(e)
	}
	c := &s01BundleOps{}
	removed := false
	c.hook = func(op, p string) error {
		if op == "walk" && !removed {
			removed = true
			return os.Remove(p)
		}
		return nil
	}
	ref, e := NewWithFileOps(filepath.Join(root, "cas"), c).PublishRoots(t.Context(), []MountedRoot{{Path: "sql", Source: source}})
	if e == nil || ref != (BundleRef{}) || !removed {
		t.Fatal("vanished root granted a capture", e)
	}
}
