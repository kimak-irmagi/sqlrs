package effectiveconfig

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
)

var errS01ConfigIO = errors.New("protected provider I/O refused")

type s01ConfigOps struct {
	fileops.Native
	events       []string
	failAt, hits int
	partialWrite bool
}

func (c *s01ConfigOps) step(op string) error {
	c.events = append(c.events, op)
	if len(c.events) == c.failAt {
		c.hits++
		return errS01ConfigIO
	}
	return nil
}
func (c *s01ConfigOps) MkdirAll(p string, m fs.FileMode) error {
	if e := c.step("mkdir-all"); e != nil {
		return e
	}
	return c.Native.MkdirAll(p, m)
}
func (c *s01ConfigOps) MkdirTemp(p, pattern string) (string, error) {
	if e := c.step("mkdir-temp"); e != nil {
		return "", e
	}
	return c.Native.MkdirTemp(p, pattern)
}
func (c *s01ConfigOps) Mkdir(p string, m fs.FileMode) error {
	if e := c.step("mkdir"); e != nil {
		return e
	}
	return c.Native.Mkdir(p, m)
}
func (c *s01ConfigOps) WriteFile(p string, b []byte, m fs.FileMode) error {
	if e := c.step("write-file"); e != nil {
		return e
	}
	if c.partialWrite {
		if err := c.Native.WriteFile(p, b[:len(b)/2], m); err != nil {
			return err
		}
		return errS01ConfigIO
	}
	return c.Native.WriteFile(p, b, m)
}

// E03: a native write may publish partial private bytes before returning its
// failure; creation must not lose the only cleanup locator for those bytes.
func TestS01ProtectedPartialWrite(t *testing.T) {
	root := t.TempDir()
	c := &s01ConfigOps{partialWrite: true}
	h, err := createProtected(ProtectedOptions{Root: root, URL: "jdbc:postgresql://db/postgres", Username: "owner", Password: "private-canary"}, c)
	if !errors.Is(err, errS01ConfigIO) || h != nil {
		t.Fatal("partial write lost its original failure", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("partial credential file leaked", len(entries), err)
	}
}
func (c *s01ConfigOps) Chmod(p string, m fs.FileMode) error {
	if e := c.step("chmod"); e != nil {
		return e
	}
	return c.Native.Chmod(p, m)
}
func (c *s01ConfigOps) Rename(a, b string) error {
	if e := c.step("rename"); e != nil {
		return e
	}
	return c.Native.Rename(a, b)
}
func (c *s01ConfigOps) Remove(p string) error {
	if e := c.step("remove"); e != nil {
		return e
	}
	return c.Native.Remove(p)
}
func (c *s01ConfigOps) Lstat(p string) (fs.FileInfo, error) {
	if e := c.step("lstat"); e != nil {
		return nil, e
	}
	return c.Native.Lstat(p)
}

// F01/E03: create/open/retire and returned Close keep the original capability.
// One-shot refusal permits exact cleanup continuation without new credentials.
func TestS01ProtectedReachedIO(t *testing.T) {
	for _, phase := range []string{"create", "planned", "open", "retire", "close"} {
		t.Run(phase, func(t *testing.T) {
			build := func(t *testing.T) (*s01ConfigOps, func() error, func()) {
				t.Helper()
				root := t.TempDir()
				ref := "plan-" + strings.Repeat("a", 24) + "-input"
				options := ProtectedOptions{Root: root, URL: "jdbc:postgresql://db/postgres", Username: "owner", Password: "private-canary", Properties: map[string]string{"labelFilter": "main"}}
				c := &s01ConfigOps{}
				var handle *ProtectedConfig
				var e error
				if phase == "open" || phase == "retire" || phase == "close" {
					handle, e = createPlannedProtected(options, ref, c)
					if e != nil {
						t.Fatal(e)
					}
				}
				c.events = nil
				call := func() error {
					switch phase {
					case "create":
						handle, e = createProtected(options, c)
						return e
					case "planned":
						handle, e = createPlannedProtected(options, ref, c)
						return e
					case "open":
						handle, e = openPlannedProtected(root, ref, c)
						return e
					case "retire":
						return retirePlannedProtected(root, ref, c)
					default:
						return handle.Close()
					}
				}
				check := func() {
					c.failAt = 0
					if handle != nil {
						if !strings.HasPrefix(handle.HostPath, root+string(os.PathSeparator)) {
							t.Fatal("locator escaped owner")
						}
						if e := handle.Close(); e != nil {
							t.Fatal(e)
						}
					}
					if e := retirePlannedProtected(root, ref, c); e != nil {
						t.Fatal(e)
					}
					entries, e := os.ReadDir(root)
					if e != nil || len(entries) != 0 {
						t.Fatal("private settings leaked", len(entries), e)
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
						t.Fatal("protected refusal escaped", e, c.hits, c.events)
					}
					if strings.Contains(e.Error(), "private-canary") {
						t.Fatal("credential escaped in diagnostic")
					}
					check()
				})
			}
		})
	}
}

func TestS01ProtectedExactOwner(t *testing.T) {
	root := t.TempDir()
	c := &s01ConfigOps{}
	h, e := createProtected(ProtectedOptions{Root: root, URL: "jdbc:postgresql://db/postgres", Username: "owner"}, c)
	if e != nil {
		t.Fatal(e)
	}
	foreign := filepath.Join(root, "foreign")
	if e := os.WriteFile(foreign, []byte("preserve"), 0600); e != nil {
		t.Fatal(e)
	}
	count := len(c.events)
	if e := h.Close(); e != nil {
		t.Fatal(e)
	}
	if len(c.events) != count+2 {
		t.Fatal("returned handle lost capability")
	}
	b, e := os.ReadFile(foreign)
	if e != nil || string(b) != "preserve" {
		t.Fatal("foreign owner changed", e)
	}
}
