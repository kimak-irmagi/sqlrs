package effectiveconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// OA06: the trusted owner's factory forwards the existing S01 capability;
// returned configurations retain it through Close. No new file/secret grammar.
// See issue173-coverage-boundary-amendment-2026-12-08.md.
func TestOA06FactoryCapabilityLifetime(t *testing.T) {
	a, b := &s01ConfigOps{}, &s01ConfigOps{}
	fa, fb := NewFactory(a), NewFactory(b)
	options := ProtectedOptions{Root: t.TempDir(), URL: "jdbc:postgresql://127.0.0.1/postgres", Username: "sqlrs", Password: "private-password"}
	cfg, e := fa.CreateProtected(options)
	if e != nil {
		t.Fatal(e)
	}
	if cfg.ops != a {
		t.Fatal("factory lost selected capability")
	}
	bBefore := len(b.events)
	if e := cfg.Close(); e != nil {
		t.Fatal(e)
	}
	if len(b.events) != bBefore {
		t.Fatal("another factory intercepted Close")
	}
	for _, variant := range []string{"native", "selected"} {
		t.Run(variant, func(t *testing.T) {
			factory := fa
			if variant == "native" {
				factory = NewFactory(nil)
			}
			options.Root = t.TempDir()
			ref := "plan-" + strings.Repeat("a", 24) + "-input"
			made, e := factory.CreatePlannedProtected(options, ref)
			if e != nil {
				t.Fatal(e)
			}
			bytes, e := os.ReadFile(made.HostPath)
			if e != nil || !strings.Contains(string(bytes), options.Password) {
				t.Fatal("native protected bytes", e)
			}
			reopened, e := factory.OpenPlannedProtected(options.Root, ref)
			if e != nil {
				t.Fatal(e)
			}
			if variant == "selected" && (made.ops != a || reopened.ops != a) {
				t.Fatal("planned/open handles lost original capability")
			}
			if e := reopened.Close(); e != nil {
				t.Fatal(e)
			}
			if e := made.Close(); e != nil {
				t.Fatal("late Close", e)
			}
			if _, e := os.Lstat(filepath.Join(options.Root, ref)); !os.IsNotExist(e) {
				t.Fatal("protected owner still present", e)
			}
		})
	}
	options.Root = t.TempDir()
	second, e := fb.CreateProtected(options)
	if e != nil {
		t.Fatal(e)
	}
	before := append([]string(nil), a.events...)
	if e := second.Close(); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(before, a.events) {
		t.Fatal("factory capability mutated")
	}
}
