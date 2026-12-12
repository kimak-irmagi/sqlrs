package driverbundle

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
)

var errS01DriverIO = errors.New("driver provider I/O refused")

type s01DriverOps struct {
	fileops.Native
	events       []string
	failAt, hits int
}

func (c *s01DriverOps) step(op string) error {
	c.events = append(c.events, op)
	if len(c.events) == c.failAt {
		c.hits++
		return errS01DriverIO
	}
	return nil
}
func (c *s01DriverOps) Open(p string) (io.ReadCloser, error) {
	if e := c.step("open"); e != nil {
		return nil, e
	}
	return c.Native.Open(p)
}
func (c *s01DriverOps) ReadFile(p string) ([]byte, error) {
	if e := c.step("read-file"); e != nil {
		return nil, e
	}
	return c.Native.ReadFile(p)
}
func (c *s01DriverOps) Lstat(p string) (fs.FileInfo, error) {
	if e := c.step("lstat"); e != nil {
		return nil, e
	}
	return c.Native.Lstat(p)
}
func (c *s01DriverOps) ReadDir(p string) ([]fs.DirEntry, error) {
	if e := c.step("read-dir"); e != nil {
		return nil, e
	}
	return c.Native.ReadDir(p)
}
func (c *s01DriverOps) Remove(p string) error {
	if e := c.step("remove"); e != nil {
		return e
	}
	return c.Native.Remove(p)
}
func (c *s01DriverOps) Chmod(p string, m fs.FileMode) error {
	if e := c.step("chmod"); e != nil {
		return e
	}
	return c.Native.Chmod(p, m)
}

// F01/D02: the driver's native validation, nested CAS provider and returned
// cleanup handle share the exact capability chosen by their original owner.
func TestS01DriverReachedIO(t *testing.T) {
	for _, phase := range []string{"publish", "materialize", "reopen", "close"} {
		t.Run(phase, func(t *testing.T) {
			build := func(t *testing.T) (*s01DriverOps, func() error, func()) {
				t.Helper()
				root := physicalDriverTestRoot(t)
				exe := filepath.Join(root, "engine")
				jar := filepath.Join(root, "lib", DriverFileName)
				if e := os.MkdirAll(filepath.Dir(jar), 0700); e != nil {
					t.Fatal(e)
				}
				data := []byte("original driver")
				if e := os.WriteFile(jar, data, 0600); e != nil {
					t.Fatal(e)
				}
				c := &s01DriverOps{}
				s := Store{Root: filepath.Join(root, "cas"), ExecutablePath: exe, expectedDigest: fixtureDigest(data), ops: c}
				binding, e := s.Publish(t.Context())
				if e != nil {
					t.Fatal(e)
				}
				dest := filepath.Join(root, "projection")
				var handle *Materialized
				if phase == "reopen" || phase == "close" {
					handle, e = s.Materialize(t.Context(), binding, dest)
					if e != nil {
						t.Fatal(e)
					}
				}
				c.events = nil
				call := func() error {
					switch phase {
					case "publish":
						_, e := s.Publish(t.Context())
						return e
					case "materialize":
						handle, e = s.Materialize(t.Context(), binding, dest)
						return e
					case "reopen":
						handle, e = s.OpenMaterialized(t.Context(), binding, dest)
						return e
					default:
						return handle.Close()
					}
				}
				check := func() {
					c.failAt = 0
					// No cleanup failure may lose its immutable locator or escape into CAS.
					if handle != nil {
						if handle.HostPath != filepath.Join(dest, DriverFileName) || handle.root != dest {
							t.Fatal("cleanup locator changed")
						}
						if e := handle.Close(); e != nil {
							t.Fatal(e)
						}
					}
					b, e := os.ReadFile(jar)
					if e != nil || !reflect.DeepEqual(b, data) {
						t.Fatal("release source changed", e)
					}
					if _, e := (Store{Root: s.Root, ExecutablePath: exe, expectedDigest: s.expectedDigest}).Publish(t.Context()); e != nil {
						t.Fatal("CAS or original driver lost", e)
					}
				}
				return c, call, check
			}
			c, call, check := build(t)
			if e := call(); e != nil {
				t.Fatal("complete control", e)
			}
			control := append([]string(nil), c.events...)
			check()
			for i, op := range control {
				t.Run(fmt.Sprintf("%03d-%s", i+1, op), func(t *testing.T) {
					c, call, check := build(t)
					c.failAt = i + 1
					e := call()
					if e == nil || c.hits != 1 || len(c.events) < i+1 || !reflect.DeepEqual(c.events[:i+1], control[:i+1]) {
						t.Fatal("driver refusal escaped", e, c.hits, c.events)
					}
					check()
				})
			}
		})
	}
}
