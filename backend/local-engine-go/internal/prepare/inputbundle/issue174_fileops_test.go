package inputbundle

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
)

var errS01BundleIO = errors.New("owned provider I/O refused")

// B05 forwards every real operation. Only the selected reached operation is
// refused, with exact call-prefix observations and independent CAS inventory.
type s01BundleOps struct {
	fileops.Native
	events       []string
	failAt, hits int
	hook         func(string, string) error
	linkAfter    bool
}

func (c *s01BundleOps) step(op, path string) error {
	c.events = append(c.events, op)
	if c.hook != nil {
		if err := c.hook(op, path); err != nil {
			return err
		}
	}
	if len(c.events) == c.failAt {
		c.hits++
		return errS01BundleIO
	}
	return nil
}
func (c *s01BundleOps) Chmod(p string, m fs.FileMode) error {
	if e := c.step("chmod", p); e != nil {
		return e
	}
	return c.Native.Chmod(p, m)
}
func (c *s01BundleOps) Mkdir(p string, m fs.FileMode) error {
	if e := c.step("mkdir", p); e != nil {
		return e
	}
	return c.Native.Mkdir(p, m)
}
func (c *s01BundleOps) MkdirAll(p string, m fs.FileMode) error {
	if e := c.step("mkdir-all", p); e != nil {
		return e
	}
	return c.Native.MkdirAll(p, m)
}
func (c *s01BundleOps) MkdirTemp(p, pattern string) (string, error) {
	if e := c.step("mkdir-temp", p); e != nil {
		return "", e
	}
	return c.Native.MkdirTemp(p, pattern)
}
func (c *s01BundleOps) Lstat(p string) (fs.FileInfo, error) {
	if e := c.step("lstat", p); e != nil {
		return nil, e
	}
	return c.Native.Lstat(p)
}
func (c *s01BundleOps) ReadFile(p string) ([]byte, error) {
	if e := c.step("read-file", p); e != nil {
		return nil, e
	}
	return c.Native.ReadFile(p)
}
func (c *s01BundleOps) ReadDir(p string) ([]fs.DirEntry, error) {
	if e := c.step("read-dir", p); e != nil {
		return nil, e
	}
	return c.Native.ReadDir(p)
}
func (c *s01BundleOps) WriteFile(p string, b []byte, m fs.FileMode) error {
	if e := c.step("write-file", p); e != nil {
		return e
	}
	return c.Native.WriteFile(p, b, m)
}
func (c *s01BundleOps) Link(a, b string) error {
	if e := c.step("link", b); e != nil {
		return e
	}
	if err := c.Native.Link(a, b); err != nil {
		return err
	}
	if c.linkAfter {
		return errS01BundleIO
	}
	return nil
}
func (c *s01BundleOps) Rename(a, b string) error {
	if e := c.step("rename", b); e != nil {
		return e
	}
	return c.Native.Rename(a, b)
}
func (c *s01BundleOps) Remove(p string) error {
	if e := c.step("remove", p); e != nil {
		return e
	}
	return c.Native.Remove(p)
}
func (c *s01BundleOps) RemoveAll(p string) error {
	if e := c.step("remove-all", p); e != nil {
		return e
	}
	return c.Native.RemoveAll(p)
}
func (c *s01BundleOps) WalkDir(p string, fn fs.WalkDirFunc) error {
	if e := c.step("walk", p); e != nil {
		return e
	}
	return c.Native.WalkDir(p, fn)
}
func (c *s01BundleOps) Open(p string) (io.ReadCloser, error) {
	if e := c.step("open", p); e != nil {
		return nil, e
	}
	r, e := c.Native.Open(p)
	if e != nil {
		return nil, e
	}
	return &s01BundleReader{ReadCloser: r, c: c, path: p}, nil
}
func (c *s01BundleOps) CreateTemp(p, pattern string) (fileops.StagedFile, error) {
	if e := c.step("create-temp", p); e != nil {
		return nil, e
	}
	f, e := c.Native.CreateTemp(p, pattern)
	if e != nil {
		return nil, e
	}
	return &s01BundleStage{StagedFile: f, c: c}, nil
}

type s01BundleReader struct {
	io.ReadCloser
	c    *s01BundleOps
	path string
}

func (r *s01BundleReader) Read(p []byte) (int, error) {
	if e := r.c.step("read", r.path); e != nil {
		return 0, e
	}
	return r.ReadCloser.Read(p)
}

type s01BundleStage struct {
	fileops.StagedFile
	c *s01BundleOps
}

func (f *s01BundleStage) Chmod(m fs.FileMode) error {
	if e := f.c.step("stage-chmod", f.Name()); e != nil {
		return e
	}
	return f.StagedFile.Chmod(m)
}
func (f *s01BundleStage) Write(p []byte) (int, error) {
	if e := f.c.step("stage-write", f.Name()); e != nil {
		return 0, e
	}
	return f.StagedFile.Write(p)
}
func (f *s01BundleStage) Sync() error {
	if e := f.c.step("stage-sync", f.Name()); e != nil {
		return e
	}
	return f.StagedFile.Sync()
}
func (f *s01BundleStage) Close() error {
	e := f.c.step("stage-close", f.Name())
	closed := f.StagedFile.Close()
	if e != nil {
		return e
	}
	return closed
}

func s01BundleInventory(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if os.IsNotExist(e) {
			return nil
		}
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		b, e := os.ReadFile(p)
		if e == nil {
			out[filepath.ToSlash(rel)] = hash(b)
		}
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestS01BundleReachedIO(t *testing.T) {
	for _, kind := range []string{"publish", "roots", "memory", "blob", "materialize", "verify", "read-blob", "materialize-blob"} {
		t.Run(kind, func(t *testing.T) {
			build := func(t *testing.T) (*s01BundleOps, func() error, func()) {
				t.Helper()
				root := physicalInputTestRoot(t)
				cas := filepath.Join(root, "cas")
				native := Store{Root: cas}
				ctx := t.Context()
				old, err := native.PublishMixed(ctx, nil, []MemoryFile{{Path: "old", Data: []byte("unchanged")}})
				if err != nil {
					t.Fatal(err)
				}
				ref, err := native.PublishMixed(ctx, nil, []MemoryFile{{Path: "nested/new", Data: []byte("new")}})
				if err != nil {
					t.Fatal(err)
				}
				digest, err := native.PublishBlob(ctx, []byte("helper"))
				if err != nil {
					t.Fatal(err)
				}
				source := filepath.Join(root, "source")
				if err := os.MkdirAll(filepath.Join(source, "empty"), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(source, "input"), []byte("source"), 0600); err != nil {
					t.Fatal(err)
				}
				view := filepath.Join(root, "retained")
				if err := native.Materialize(ctx, ref, view); err != nil {
					t.Fatal(err)
				}
				before := s01BundleInventory(t, cas)
				c := &s01BundleOps{}
				store := NewWithFileOps(cas, c)
				call := func() error {
					switch kind {
					case "publish":
						_, e := store.Publish(ctx, []File{{Path: "sql/input", Source: filepath.Join(source, "input")}})
						return e
					case "roots":
						_, e := store.PublishRoots(ctx, []MountedRoot{{Path: "sql", Source: source}})
						return e
					case "memory":
						_, e := store.PublishMixed(ctx, nil, []MemoryFile{{Path: "fresh", Data: []byte("fresh")}})
						return e
					case "blob":
						_, e := store.PublishBlob(ctx, []byte("fresh-helper"))
						return e
					case "materialize":
						return store.Materialize(ctx, ref, filepath.Join(root, "new-view"))
					case "verify":
						return store.VerifyMaterialized(ctx, ref, view)
					case "read-blob":
						_, e := store.ReadBlob(ctx, digest, 1024)
						return e
					default:
						return store.MaterializeBlob(ctx, digest, filepath.Join(root, "helper-view"), 1024)
					}
				}
				check := func() {
					after := s01BundleInventory(t, cas)
					for p, h := range before {
						if after[p] != h {
							t.Fatal("old CAS changed", p)
						}
					}
					if _, e := native.ReadManifest(old); e != nil {
						t.Fatal("old binding lost", e)
					}
					for p := range after {
						if strings.Contains(p, ".artifact-") {
							t.Fatal("staging leaked", p)
						}
					}
				}
				return c, call, check
			}
			c, call, check := build(t)
			if err := call(); err != nil {
				t.Fatal("complete control", err)
			}
			check()
			control := append([]string(nil), c.events...)
			for index, op := range control {
				// Deferred removal errors do not revoke an already completed exclusive
				// publication. Their retry/locator contracts are covered separately.
				if op == "remove" || op == "remove-all" {
					continue
				}
				t.Run(fmt.Sprintf("%03d-%s", index+1, op), func(t *testing.T) {
					c, call, check := build(t)
					c.failAt = index + 1
					err := call()
					if err == nil || c.hits != 1 || len(c.events) < index+1 || !reflect.DeepEqual(c.events[:index+1], control[:index+1]) {
						t.Fatal("reached refusal escaped", err, c.hits, c.events)
					}
					check()
				})
			}
		})
	}
}

func TestS01BundleCapabilityIsolation(t *testing.T) {
	root := physicalInputTestRoot(t)
	c := &s01BundleOps{}
	a := NewWithFileOps(filepath.Join(root, "a"), c)
	b := Store{Root: filepath.Join(root, "b")}
	if _, e := a.PublishBlob(t.Context(), []byte("a")); e != nil {
		t.Fatal(e)
	}
	count := len(c.events)
	if _, e := b.PublishBlob(t.Context(), []byte("b")); e != nil {
		t.Fatal(e)
	}
	if len(c.events) != count {
		t.Fatal("capability escaped its owner")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e := a.ReadBlob(ctx, hash([]byte("a")), 1); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
