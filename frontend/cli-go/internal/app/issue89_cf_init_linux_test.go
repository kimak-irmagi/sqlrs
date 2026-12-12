//go:build linux

// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// CF01.1 strengthens the existing provisioning controls with update-byte
// preservation. No real provisioning or native engine process is permitted.
func TestIssue89CFInitUpdateBtrfsPreservation(t *testing.T) {
	for _, fail := range []bool{true, false} {
		t.Run(map[bool]string{true: "refusal", false: "success"}[fail], func(t *testing.T) {
			root := t.TempDir()
			original := "client:\n  output: human\nx-user: preserved\n"
			writeProjectConfig(t, root, original)
			path := filepath.Join(root, ".sqlrs", "config.yaml")
			store := filepath.Join(root, "mounted")
			calls := 0
			withInitLocalBtrfsStub(t, func(opts localBtrfsInitOptions) (localBtrfsInitResult, error) {
				calls++
				if opts.StoreType != "image" || opts.StorePath != filepath.Join(root, "disk.img") {
					t.Fatal("wrong provisioning owner", opts)
				}
				if fail {
					return localBtrfsInitResult{}, errors.New("cf-provision-refused")
				}
				return localBtrfsInitResult{StorePath: store}, nil
			})
			var output bytes.Buffer
			err := runInit(&output, root, "", []string{"local", "--update", "--snapshot", "btrfs", "--store", "image", filepath.Join(root, "disk.img")}, false)
			if calls != 1 {
				t.Fatal("unexpected provisioning/fallback", calls)
			}
			if fail {
				var exit *ExitError
				if !errors.As(err, &exit) || exit.Code != 1 || !strings.Contains(err.Error(), "cf-provision-refused") {
					t.Fatal("lost provisioning refusal", err)
				}
				if got, readErr := os.ReadFile(path); readErr != nil || string(got) != original {
					t.Fatal("failed update rewrote config", string(got), readErr)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				cfg := loadConfigMap(t, path)
				if nestedString(cfg, "engine", "storePath") != store || cfg["x-user"] != "preserved" {
					t.Fatal("lost provisioned path or user data", cfg)
				}
			}
		})
	}
}
