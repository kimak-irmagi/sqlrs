package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/enginebin"
)

// F12: existing WSL repair collaborators must preserve the configured locator,
// stop at the first refusal and leave config bytes to their caller's commit.
// These cross-platform consumer tests do not claim native WSL installation.
// Requirements: issue173-completion-program-2026-12-07.md.
func TestIssue173InitRepairAuthority(t *testing.T) {
	for _, variant := range []string{"missing", "malformed", "disabled", "no-distro", "healthy", "resolve-refused", "install-refused", "wrong-destination", "repaired"} {
		t.Run(variant, func(t *testing.T) {
			withVerifiedWSLDriverFixture(t)
			root := t.TempDir()
			configPath := filepath.Join(root, "config.yaml")
			const installed = "/home/sqlrs/.local/lib/sqlrs/sqlrs-engine"
			body := "engine:\n  wsl:\n    mode: required\n    distro: Ubuntu\n    enginePath: " + installed + "\n"
			switch variant {
			case "malformed":
				body = "engine: [\n"
			case "disabled":
				body = strings.Replace(body, "required", "off", 1)
			case "no-distro":
				body = strings.Replace(body, "Ubuntu", "", 1)
			}
			if variant != "missing" {
				if err := os.WriteFile(configPath, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			source := filepath.Join(root, "source")
			if err := os.WriteFile(source, []byte("owned payload"), 0700); err != nil {
				t.Fatal(err)
			}
			previousValidate, previousResolve, previousInstall := validateInstalledWSLEngineFn, resolveWSLPayloadFn, runWSLCommandWithInputFn
			t.Cleanup(func() {
				validateInstalledWSLEngineFn, resolveWSLPayloadFn, runWSLCommandWithInputFn = previousValidate, previousResolve, previousInstall
			})
			validations, resolutions, installs := 0, 0, 0
			denied := errors.New("repair collaborator refused")
			validateInstalledWSLEngineFn = func(_ context.Context, distro, destination string, verbose bool) error {
				validations++
				if distro != "Ubuntu" || destination != installed || !verbose {
					t.Fatal("validation changed configured identity")
				}
				if variant == "healthy" {
					return nil
				}
				return denied
			}
			resolveWSLPayloadFn = func(explicit string) (enginebin.Resolved, error) {
				resolutions++
				if explicit != "explicit-source" {
					t.Fatal("resolver lost explicit source")
				}
				if variant == "resolve-refused" {
					return enginebin.Resolved{}, denied
				}
				return enginebin.Resolved{Path: source, Kind: enginebin.KindWSLPayload}, nil
			}
			runWSLCommandWithInputFn = func(_ context.Context, distro string, verbose bool, desc, input, command string, args ...string) (string, error) {
				installs++
				if distro != "Ubuntu" || !verbose || desc != "install WSL engine" || command != "sh" || !strings.Contains(input, "mktemp") {
					t.Fatal("installer lost owned operation")
				}
				if variant == "install-refused" {
					return "", denied
				}
				if variant == "wrong-destination" {
					return "/foreign/engine\n", nil
				}
				return installed + "\n", nil
			}
			repaired, err := repairExistingWSLEngine(configPath, "explicit-source", true)
			wantValidate, wantResolve, wantInstall := 1, 1, 1
			switch variant {
			case "missing", "malformed", "disabled", "no-distro":
				wantValidate, wantResolve, wantInstall = 0, 0, 0
			case "healthy":
				wantResolve, wantInstall = 0, 0
			case "resolve-refused":
				wantInstall = 0
			}
			if validations != wantValidate || resolutions != wantResolve || installs != wantInstall {
				t.Fatalf("downstream calls = %d/%d/%d, want %d/%d/%d", validations, resolutions, installs, wantValidate, wantResolve, wantInstall)
			}
			wantError := variant == "missing" || variant == "malformed" || variant == "resolve-refused" || variant == "install-refused" || variant == "wrong-destination"
			if (err != nil) != wantError || repaired != (variant == "repaired") {
				t.Fatalf("repair result=%v error=%v", repaired, err)
			}
			if variant == "resolve-refused" || variant == "install-refused" {
				if !errors.Is(err, denied) {
					t.Fatal("repair lost first cause", err)
				}
			}
			if variant != "missing" {
				after, e := os.ReadFile(configPath)
				if e != nil || string(after) != body {
					t.Fatal("repair changed caller-owned config", e)
				}
			}
		})
	}
}
