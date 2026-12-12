package inputbundle

import (
	"os"
	"path/filepath"
	"testing"
)

// F07 requires a portable view to reject file/directory ancestor collisions
// before reading client bytes. See issue173-completion-program-2026-12-07.md.
func TestIssue173SelectedTopologyRefusesFileAncestors(t *testing.T) {
	for _, mode := range []string{"file-child", "directory-child"} {
		t.Run(mode, func(t *testing.T) {
			root := physicalInputTestRoot(t)
			source := filepath.Join(root, "source.sql")
			const data = "select 173;\n"
			if err := os.WriteFile(source, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			ops := &issue173SelectedOps{}
			store := NewWithFileOps(filepath.Join(root, "cas"), ops)
			files := []SelectedFile{{File: File{Path: "project/parent", Source: source}, ExpectedDigest: hash([]byte(data))}}
			var directories []string
			if mode == "file-child" {
				files = append(files, SelectedFile{File: File{Path: "project/parent/child.sql", Source: source}, ExpectedDigest: hash([]byte(data))})
			} else {
				directories = []string{"project/parent/empty"}
			}
			ref, err := store.PublishView(t.Context(), files, directories)
			if err == nil || ref != (BundleRef{}) || ops.opens != 0 || ops.walks != 0 {
				t.Fatalf("invalid topology acquired authority or read source: ref=%+v err=%v opens=%d walks=%d", ref, err, ops.opens, ops.walks)
			}
			if _, err := os.Stat(store.Root); !os.IsNotExist(err) {
				t.Fatal("invalid topology created CAS storage", err)
			}
			got, err := os.ReadFile(source)
			if err != nil || string(got) != data {
				t.Fatal("topology refusal changed source", err)
			}
		})
	}
}
