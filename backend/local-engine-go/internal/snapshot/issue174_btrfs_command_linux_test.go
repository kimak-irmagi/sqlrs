//go:build linux

package snapshot

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestIssue174BtrfsCommandChild is an explicitly selected child of SB01. It
// reports a command failure, never evidence of native filesystem capability.
// See docs/architecture/issue174-snapshot-command-test-amendment-2026-11-29.md.
func TestIssue174BtrfsCommandChild(t *testing.T) {
	if os.Getenv("SQLRS_ISSUE174_BTRFS_COMMAND_CHILD") != "1" {
		return
	}
	separator := -1
	for i, arg := range os.Args {
		if arg == "--" {
			separator = i
			break
		}
	}
	if separator < 0 {
		os.Exit(90)
	}
	encoded, err := json.Marshal(os.Args[separator+1:])
	if err != nil {
		os.Exit(91)
	}
	if err := os.WriteFile(os.Getenv("SQLRS_ISSUE174_BTRFS_COMMAND_TRACE"), encoded, 0600); err != nil {
		os.Exit(92)
	}
	if _, err := os.Stdout.WriteString("owned stdout\n"); err != nil {
		os.Exit(93)
	}
	if _, err := os.Stderr.WriteString("owned stderr\n"); err != nil {
		os.Exit(94)
	}
	os.Exit(7)
}

// TestIssue174BtrfsMetadataCommandContract exercises the unchanged default
// metadata adapter. Sequential environment ownership isolates the child command;
// no snapshot, mount, or product function replacement is involved (SB01–SB02).
func TestIssue174BtrfsMetadataCommandContract(t *testing.T) {
	dir := t.TempDir()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// A quoted executable and "$@" preserve every argument as data, including
	// quotes, spaces and shell metacharacters in the requested subvolume path.
	quotedBinary := "'" + strings.ReplaceAll(binary, "'", "'\"'\"'") + "'"
	script := "#!/bin/sh\nexec " + quotedBinary + " -test.run='^TestIssue174BtrfsCommandChild$' -- \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "btrfs"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SQLRS_ISSUE174_BTRFS_COMMAND_CHILD", "1")
	savedPath := filepath.Join(dir, "saved subvolume ; '$HOME' $(exit 99)")

	t.Run("SB01_failure_preserves_arguments_and_combined_output", func(t *testing.T) {
		trace := filepath.Join(dir, "failure-child.json")
		t.Setenv("SQLRS_ISSUE174_BTRFS_COMMAND_TRACE", trace)
		out, err := runBtrfsShowFn(t.Context(), savedPath)
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 7 {
			t.Fatalf("command error = %v, want real exit 7", err)
		}
		if out != "owned stdout\nowned stderr\n" {
			t.Fatalf("combined output = %q", out)
		}
		raw, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		var args []string
		if err := json.Unmarshal(raw, &args); err != nil {
			t.Fatal(err)
		}
		if want := []string{"subvolume", "show", savedPath}; !reflect.DeepEqual(args, want) {
			t.Fatalf("arguments = %#v, want %#v", args, want)
		}
	})

	t.Run("SB02_pre_cancelled_never_starts_child", func(t *testing.T) {
		trace := filepath.Join(dir, "cancelled-child.json")
		t.Setenv("SQLRS_ISSUE174_BTRFS_COMMAND_TRACE", trace)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		out, err := runBtrfsShowFn(ctx, savedPath)
		if !errors.Is(err, context.Canceled) || out != "" {
			t.Fatalf("pre-cancelled command = (%q, %v)", out, err)
		}
		if _, err := os.Stat(trace); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("pre-cancelled command child marker: %v", err)
		}
	})
}
