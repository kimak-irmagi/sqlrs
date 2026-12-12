package inputbundle

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// SP11/SP12/SP18: exact capture uses real CAS bytes and logical directories,
// and cannot publish a manifest if collection and capture disagree.
func TestPublishViewExactSources(t *testing.T) {
	root := physicalInputTestRoot(t)
	source := filepath.Join(root, "selected.xml")
	original := []byte("<databaseChangeLog/>")
	if err := os.WriteFile(source, original, 0600); err != nil {
		t.Fatal(err)
	}
	ignored := filepath.Join(root, "private.sql")
	if err := os.WriteFile(ignored, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	s := Store{Root: filepath.Join(root, "cas")}
	files := []SelectedFile{{File: File{Path: "project/db/master.xml", Source: source}, ExpectedDigest: hash(original)}}
	dirs := []string{"project", "project/db", "project/empty"}
	ref, err := s.PublishView(context.Background(), files, dirs)
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := s.ReadManifest(ref)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(manifest.Files, []Entry{{Path: "project/db/master.xml", Digest: hash(original), Size: int64(len(original))}}) || !reflect.DeepEqual(manifest.Directories, dirs) {
		t.Fatalf("unexpected exact view: %+v", manifest)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "copy")
	if err := s.Materialize(context.Background(), ref, dest); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(filepath.Join(dest, "project", "db", "master.xml"))
	if err != nil || string(actual) != string(original) {
		t.Fatal("captured bytes differ", err)
	}
	if info, err := os.Stat(filepath.Join(dest, "project", "empty")); err != nil || !info.IsDir() {
		t.Fatal("empty selected directory lost", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "private.sql")); !os.IsNotExist(err) {
		t.Fatal("unrelated source entered view", err)
	}
}

func TestPublishViewRefusesUnprovedCapture(t *testing.T) {
	for _, variant := range []string{"changed", "invalid_digest", "directory_collision", "duplicate_file", "invalid_directory", "canceled"} {
		t.Run(variant, func(t *testing.T) {
			root := physicalInputTestRoot(t)
			source := filepath.Join(root, "master.xml")
			if err := os.WriteFile(source, []byte("original"), 0600); err != nil {
				t.Fatal(err)
			}
			s := Store{Root: filepath.Join(root, "cas")}
			files := []SelectedFile{{File: File{Path: "project/master.xml", Source: source}, ExpectedDigest: hash([]byte("original"))}}
			dirs := []string{"project"}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch variant {
			case "changed":
				if err := os.WriteFile(source, []byte("mutated!"), 0600); err != nil {
					t.Fatal(err)
				}
			case "invalid_digest":
				files[0].ExpectedDigest = "unverified"
			case "directory_collision":
				dirs = append(dirs, "project/master.xml")
			case "duplicate_file":
				files = append(files, files[0])
			case "invalid_directory":
				dirs = append(dirs, "../escape")
			case "canceled":
				cancel()
			}
			ref, err := s.PublishView(ctx, files, dirs)
			if err == nil || ref.ManifestDigest != "" {
				t.Fatalf("unproved capture published: %+v %v", ref, err)
			}
			manifests, err := os.ReadDir(filepath.Join(s.Root, "manifests"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if len(manifests) != 0 {
				t.Fatal("failed capture published a manifest")
			}
		})
	}
}

// SP18 cancellation also applies to a view containing only required directories.
func TestPublishViewDirectoryOnlyCancellation(t *testing.T) {
	root := physicalInputTestRoot(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := Store{Root: filepath.Join(root, "cas")}
	ref, err := s.PublishView(ctx, nil, []string{"project", "project/empty"})
	if err == nil || ref.ManifestDigest != "" {
		t.Fatalf("canceled directory view published: %+v %v", ref, err)
	}
}
