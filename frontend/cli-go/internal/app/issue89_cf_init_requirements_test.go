// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// CF02.1 exercises the existing path boundaries, not discovery or execution.
// Requirements: issue89-cli-coverage-followup-2026-10-27.md, CF02.1.
func TestIssue89CFSourcePathSemantics(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".sqlrs", "config.yaml")
	for _, tc := range []struct{ name, input, want string }{
		{"empty", "  ", ""},
		{"absolute", filepath.Join(root, "engine"), filepath.Join(root, "engine")},
		{"config-relative", "../bin/engine", filepath.Join(root, "bin", "engine")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveConfigRelativeEnginePath(tc.input, configPath); got != tc.want {
				t.Fatalf("config-relative path = %q, want %q", got, tc.want)
			}
		})
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, input, base, want string }{
		{"empty", " ", root, ""},
		{"absolute", filepath.Join(root, "engine"), "", filepath.Join(root, "engine")},
		{"explicit-base", "bin/engine", root, filepath.Join(root, "bin", "engine")},
		{"process-base", "bin/engine", "", filepath.Join(cwd, "bin", "engine")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeEngineSourcePath(tc.input, tc.base); got != tc.want {
				t.Fatalf("source path = %q, want %q", got, tc.want)
			}
		})
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal("path computation mutated its input directory", entries, err)
	}
}

// CF02.2 uses supported environment inputs only. The resolver does not create
// directories; test-scoped overrides never change the user's home files.
func TestIssue89CFStateRootPrecedence(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SQLRS_STATE_STORE", filepath.Join(root, "explicit"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "xdg"))
	t.Setenv("APPDATA", filepath.Join(root, "roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "local"))
	if got, err := defaultStoreRoot(); err != nil || got != filepath.Join(root, "explicit") {
		t.Fatal("explicit store root lost precedence", got, err)
	}
	t.Setenv("SQLRS_STATE_STORE", "")
	want := filepath.Join(root, "xdg", "sqlrs", "store")
	if runtime.GOOS == "windows" {
		want = filepath.Join(root, "local", "sqlrs", "store")
	}
	if runtime.GOOS != "darwin" {
		if got, err := defaultStoreRoot(); err != nil || got != want {
			t.Fatal("default root", got, err, want)
		}
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal("root resolution created global state", entries, err)
	}
}
