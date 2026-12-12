package inputbundle

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
)

// F07 extends the existing provider capability to exact selected publication.
// It must never enumerate an allowed root or lose the collector's digest.
// Requirements: issue173-completion-program-2026-12-07.md.
type issue173SelectedOps struct {
	fileops.Native
	opens, walks int
	refuseOpen   bool
}

func (o *issue173SelectedOps) Open(path string) (io.ReadCloser, error) {
	o.opens++
	if o.refuseOpen {
		return nil, errS01BundleIO
	}
	return o.Native.Open(path)
}

func (o *issue173SelectedOps) WalkDir(string, fs.WalkDirFunc) error {
	o.walks++
	return errors.New("selected publication cannot enumerate a host root")
}

func TestIssue173PublishViewRetainsProviderAndExpectedBytes(t *testing.T) {
	for _, variant := range []string{"valid", "wrong-digest", "read-refused"} {
		t.Run(variant, func(t *testing.T) {
			root := physicalInputTestRoot(t)
			source := filepath.Join(root, "selected.sql")
			const data = "select 173;\n"
			if err := os.WriteFile(source, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			// Foreign siblings are outside the selected closure, even when readable.
			if err := os.WriteFile(filepath.Join(root, "private.sql"), []byte("private"), 0600); err != nil {
				t.Fatal(err)
			}
			ops := &issue173SelectedOps{refuseOpen: variant == "read-refused"}
			store := NewWithFileOps(filepath.Join(root, "cas"), ops)
			digest := hash([]byte(data))
			if variant == "wrong-digest" {
				digest = hash([]byte("different observed bytes"))
			}
			selected := []SelectedFile{{File: File{Path: "project/db/selected.sql", Source: source}, ExpectedDigest: digest}}
			ref, err := store.PublishView(t.Context(), selected, []string{"project/empty"})
			if ops.walks != 0 || ops.opens != 1 {
				t.Fatalf("publication lost exact read boundary: walks=%d opens=%d", ops.walks, ops.opens)
			}
			if variant != "valid" {
				if err == nil || ref != (BundleRef{}) {
					t.Fatal("refused selected bytes acquired a bundle", err)
				}
				entries, readErr := os.ReadDir(filepath.Join(store.Root, "manifests"))
				if readErr != nil || len(entries) != 0 {
					t.Fatal("refusal published a manifest", readErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			manifest, err := store.ReadManifest(ref)
			want := Manifest{Files: []Entry{{Path: "project/db/selected.sql", Digest: hash([]byte(data)), Size: int64(len(data))}}, Directories: []string{"project/empty"}}
			if err != nil || !reflect.DeepEqual(manifest, want) {
				t.Fatalf("selected manifest = %+v, error=%v", manifest, err)
			}
			view := filepath.Join(root, "view")
			if err := store.Materialize(t.Context(), ref, view); err != nil {
				t.Fatal(err)
			}
			actual, err := os.ReadFile(filepath.Join(view, "project/db/selected.sql"))
			if err != nil || string(actual) != data {
				t.Fatal("captured bytes changed", err)
			}
			if info, err := os.Stat(filepath.Join(view, "project/empty")); err != nil || !info.IsDir() {
				t.Fatal("empty directory lost", err)
			}
			if _, err := os.Stat(filepath.Join(view, "private.sql")); !os.IsNotExist(err) {
				t.Fatal("foreign sibling copied", err)
			}
		})
	}
}
