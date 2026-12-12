package inputbundle

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// B01: malformed untrusted manifests never become a usable bundle identity.
func TestS01ManifestAdmission(t *testing.T) {
	digest := hash([]byte("payload"))
	entry := func(path, d string, size int) string {
		return fmt.Sprintf(`{"files":[{"path":%q,"digest":%q,"size":%d}]}`, path, d, size)
	}
	cases := map[string]string{
		"json": "{", "empty": "{}", "null": "null", "empty-files": `{"files":[]}`,
		"bad-directory": `{"directories":["../escape"]}`, "duplicate-directory": `{"directories":["a","A"]}`,
		"bad-path": entry("../escape", digest, 7), "bad-digest": entry("a", "bad", 7), "negative-size": entry("a", digest, -1),
		"directory-file-collision": fmt.Sprintf(`{"directories":["a"],"files":[{"path":"A","digest":%q,"size":7}]}`, digest),
		"duplicate-file":           fmt.Sprintf(`{"files":[{"path":"a","digest":%q,"size":7},{"path":"A","digest":%q,"size":7}]}`, digest, digest),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			s := Store{Root: physicalInputTestRoot(t)}
			old, e := s.PublishMixed(t.Context(), nil, []MemoryFile{{Path: "old", Data: []byte("old")}})
			if e != nil {
				t.Fatal(e)
			}
			ref := BundleRef{ManifestDigest: hash([]byte(raw))}
			if e := os.WriteFile(filepath.Join(s.Root, "manifests", ref.ManifestDigest[7:]+".json"), []byte(raw), 0600); e != nil {
				t.Fatal(e)
			}
			before := s01BundleInventory(t, s.Root)
			m, e := s.ReadManifest(ref)
			if e == nil || !reflect.DeepEqual(m, Manifest{}) {
				t.Fatal("malformed manifest granted identity", e)
			}
			if !reflect.DeepEqual(before, s01BundleInventory(t, s.Root)) {
				t.Fatal("manifest admission rewrote CAS")
			}
			if _, e := s.ReadManifest(old); e != nil {
				t.Fatal(e)
			}
		})
	}
	t.Run("wrong-content-digest", func(t *testing.T) {
		s := Store{Root: physicalInputTestRoot(t)}
		ref, e := s.PublishMixed(t.Context(), nil, []MemoryFile{{Path: "a", Data: []byte("a")}})
		if e != nil {
			t.Fatal(e)
		}
		p := filepath.Join(s.Root, "manifests", ref.ManifestDigest[7:]+".json")
		if e := os.Chmod(p, 0600); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte("{}"), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := s.ReadManifest(ref); e == nil {
			t.Fatal("wrong digest accepted")
		}
	})
}

// B02: source changes occur at observed native boundaries, without sleeps or
// fabricated successful reads. The complete old CAS remains immutable.
func TestS01CaptureChangedSource(t *testing.T) {
	for _, kind := range []string{"second-read", "during-read", "directory-list", "cancel-read", "cancel-list"} {
		t.Run(kind, func(t *testing.T) {
			root := physicalInputTestRoot(t)
			source := filepath.Join(root, "source")
			if e := os.Mkdir(source, 0700); e != nil {
				t.Fatal(e)
			}
			input := filepath.Join(source, "input")
			if e := os.WriteFile(input, []byte("original"), 0600); e != nil {
				t.Fatal(e)
			}
			native := Store{Root: filepath.Join(root, "cas")}
			if _, e := native.PublishBlob(t.Context(), []byte("old")); e != nil {
				t.Fatal(e)
			}
			before := s01BundleInventory(t, native.Root)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			walks := 0
			changed := false
			c := &s01BundleOps{}
			c.hook = func(op, p string) error {
				if op == "walk" {
					walks++
				}
				if changed {
					return nil
				}
				if kind == "directory-list" && op == "walk" && walks == 2 {
					changed = true
					return os.WriteFile(filepath.Join(source, "new"), []byte("new"), 0600)
				}
				if kind == "cancel-list" && op == "walk" {
					changed = true
					cancel()
				}
				if p == input && ((kind == "second-read" && op == "read-file") || (kind == "during-read" && op == "read")) {
					changed = true
					return os.WriteFile(input, []byte("replaced"), 0600)
				}
				if kind == "cancel-read" && p == input && op == "read" {
					changed = true
					cancel()
				}
				return nil
			}
			s := NewWithFileOps(native.Root, c)
			var ref BundleRef
			var e error
			if strings.Contains(kind, "list") {
				ref, e = s.PublishRoots(ctx, []MountedRoot{{Path: "sql", Source: source}})
			} else {
				ref, e = s.Publish(ctx, []File{{Path: "sql/input", Source: input}})
			}
			if e == nil || !changed || ref != (BundleRef{}) {
				t.Fatal("changed capture granted binding", kind, e, changed)
			}
			after := s01BundleInventory(t, native.Root)
			for p, h := range before {
				if after[p] != h {
					t.Fatal("old source artifact changed")
				}
			}
		})
	}
}

// B03/B04: corruption is observed read-only, and conflicting publication is
// rejected without replacing old destination or CAS bytes.
func TestS01BlobAndViewRefusals(t *testing.T) {
	for _, kind := range []string{"invalid-digest", "zero-bound", "oversize", "missing", "corrupt", "directory", "cancel-after-read", "empty-destination", "different-destination", "directory-destination"} {
		t.Run("blob/"+kind, func(t *testing.T) {
			root := physicalInputTestRoot(t)
			s := Store{Root: filepath.Join(root, "cas")}
			data := []byte("helper")
			digest, e := s.PublishBlob(t.Context(), data)
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			bound := int64(1024)
			p := s.blobPath(digest)
			dest := filepath.Join(root, "helper")
			switch kind {
			case "invalid-digest":
				digest = "invalid"
			case "zero-bound":
				bound = 0
			case "oversize":
				bound = 1
			case "missing":
				if e := os.Remove(p); e != nil {
					t.Fatal(e)
				}
			case "corrupt":
				if e := os.Chmod(p, 0600); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(p, []byte("broken"), 0600); e != nil {
					t.Fatal(e)
				}
			case "directory":
				if e := os.Remove(p); e != nil {
					t.Fatal(e)
				}
				if e := os.Mkdir(p, 0700); e != nil {
					t.Fatal(e)
				}
			case "cancel-after-read":
				c := &s01BundleOps{}
				c.hook = func(op, path string) error {
					if op == "read-file" && path == p {
						cancel()
					}
					return nil
				}
				s = NewWithFileOps(s.Root, c)
			case "empty-destination":
				dest = ""
			case "different-destination":
				if e := os.WriteFile(dest, []byte("preserve"), 0600); e != nil {
					t.Fatal(e)
				}
			case "directory-destination":
				if e := os.Mkdir(dest, 0700); e != nil {
					t.Fatal(e)
				}
			}
			if strings.Contains(kind, "destination") {
				if e := s.MaterializeBlob(ctx, digest, dest, bound); e == nil {
					t.Fatal("bad destination accepted")
				}
			} else {
				if b, e := s.ReadBlob(ctx, digest, bound); e == nil || b != nil {
					t.Fatal("bad blob became bytes", e)
				}
			}
			if kind == "different-destination" {
				b, e := os.ReadFile(dest)
				if e != nil || string(b) != "preserve" {
					t.Fatal("foreign bytes replaced")
				}
			}
		})
	}
	for _, kind := range []string{"extra-file", "extra-directory", "missing-file", "missing-directory", "changed-bytes", "relative", "cancelled"} {
		t.Run("view/"+kind, func(t *testing.T) {
			root := physicalInputTestRoot(t)
			source := filepath.Join(root, "source")
			if e := os.MkdirAll(filepath.Join(source, "empty"), 0700); e != nil {
				t.Fatal(e)
			}
			if e := os.WriteFile(filepath.Join(source, "input"), []byte("input"), 0600); e != nil {
				t.Fatal(e)
			}
			s := Store{Root: filepath.Join(root, "cas")}
			ref, e := s.PublishRoots(t.Context(), []MountedRoot{{Path: "sql", Source: source}})
			if e != nil {
				t.Fatal(e)
			}
			view := filepath.Join(root, "view")
			if e := s.Materialize(t.Context(), ref, view); e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			switch kind {
			case "extra-file":
				e = os.WriteFile(filepath.Join(view, "extra"), []byte("foreign"), 0600)
			case "extra-directory":
				e = os.Mkdir(filepath.Join(view, "extra"), 0700)
			case "missing-file":
				e = os.Remove(filepath.Join(view, "sql", "input"))
			case "missing-directory":
				e = os.Remove(filepath.Join(view, "sql", "empty"))
			case "changed-bytes":
				p := filepath.Join(view, "sql", "input")
				if e := os.Chmod(p, 0600); e != nil {
					t.Fatal(e)
				}
				e = os.WriteFile(p, []byte("other"), 0600)
			case "relative":
				view = "relative"
			case "cancelled":
				cancel()
			}
			if e != nil {
				t.Fatal(e)
			}
			before := s01BundleInventory(t, s.Root)
			if e := s.VerifyMaterialized(ctx, ref, view); e == nil {
				t.Fatal("changed view accepted")
			}
			if !reflect.DeepEqual(before, s01BundleInventory(t, s.Root)) {
				t.Fatal("verification repaired CAS")
			}
		})
	}
}
