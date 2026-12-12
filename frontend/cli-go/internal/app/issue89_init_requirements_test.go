// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/enginebin"
	"gopkg.in/yaml.v3"
)

// Capture real defaults during package initialization, before TestMain replaces
// discovery for broad application fixtures. These are not new product hooks.
var issue89DefaultHostResolver = resolveHostEngineFn
var issue89DefaultWSLResolver = resolveWSLPayloadFn

// CI02/03: exercise the real default delegation as well as fault doubles. An
// explicit missing engine cannot be rescued by an unrelated bundled candidate.
func TestIssue89InitDefaultResolversRetainValidation(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	req := enginebin.Request{Kind: enginebin.KindHost, TargetOS: runtime.GOOS, TargetArch: runtime.GOARCH, ExplicitPath: executable}
	resolved, err := issue89DefaultHostResolver(req)
	if err != nil || resolved.Origin != enginebin.OriginExplicit || resolved.Kind != enginebin.KindHost {
		t.Fatal("real host resolver lost explicit native validation", resolved, err)
	}
	req.ExplicitPath = filepath.Join(t.TempDir(), "missing-host-engine")
	if _, err := issue89DefaultHostResolver(req); err == nil {
		t.Fatal("real host resolver silently fell back from missing explicit engine")
	}
	source := filepath.Join(t.TempDir(), "linux-engine")
	writeTestELF(t, source)
	resolved, err = issue89DefaultWSLResolver(source)
	if err != nil || resolved.Kind != enginebin.KindWSLPayload || resolved.Origin != enginebin.OriginExplicit {
		t.Fatal("real WSL resolver lost explicit ELF validation", resolved, err)
	}
	if _, err := issue89DefaultWSLResolver(filepath.Join(t.TempDir(), "missing-linux-engine")); err == nil {
		t.Fatal("real WSL resolver restored obsolete missing-file tolerance")
	}
}

// CI01: invalid public init arguments must be refused before creating a
// workspace. Requirements: sqlrs-init.md and the approved #89 CLI follow-up.
func TestIssue89InitInvalidArgumentsLeaveWorkspaceUntouched(t *testing.T) {
	for _, args := range [][]string{
		{"remote", "https://example.invalid", "--url", "https://other.invalid"},
		{"remote", "--url", "https://example.invalid", "one", "two"},
		{"local", "extra"}, {"unknown"}, {"local", "--store-size", "invalid"},
		{"remote"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			root := t.TempDir()
			var output bytes.Buffer
			err := runInit(&output, root, "", args, false)
			var problem *ExitError
			if !errors.As(err, &problem) || problem.Code != 64 {
				t.Fatalf("invalid arguments must retain usage exit category: %v", err)
			}
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 0 {
				t.Fatalf("argument refusal changed workspace: %v %v", entries, err)
			}
		})
	}
}

// CI02: failed discovery during an explicit update preserves even damaged
// prior configuration; it cannot partially repair or overwrite user bytes.
func TestIssue89InitFailedUpdatePreservesConfiguration(t *testing.T) {
	for _, contents := range []string{"client:\n  output: human\nx-user: keep\n", "client: [broken\n"} {
		t.Run(contents, func(t *testing.T) {
			root := t.TempDir()
			marker := filepath.Join(root, ".sqlrs")
			if err := os.MkdirAll(marker, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(marker, "config.yaml")
			if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			withHostResolver(t, func(enginebin.Request) (enginebin.Resolved, error) {
				return enginebin.Resolved{}, errors.New("selected engine unavailable")
			})
			var output bytes.Buffer
			err := runInit(&output, root, "", []string{"local", "--update", "--snapshot", "copy"}, false)
			var problem *ExitError
			if !errors.As(err, &problem) || problem.Code != 64 || !strings.Contains(err.Error(), "Invalid host engine") {
				t.Fatalf("expected engine resolution refusal: %v", err)
			}
			if saved, err := os.ReadFile(path); err != nil || string(saved) != contents {
				t.Fatalf("failed update changed prior bytes: %q %v", saved, err)
			}
		})
	}
	t.Run("configuration-is-directory", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, ".sqlrs", "config.yaml")
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		var output bytes.Buffer
		if err := runInit(&output, root, "", []string{"local", "--update", "--snapshot", "copy"}, false); err == nil {
			t.Fatal("unreadable configuration was silently replaced")
		}
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			t.Fatal("configuration directory was changed", err)
		}
	})
}

// CI03 exercises the live init-to-repair route, not the deleted header helpers.
// Existing WSL command/resolver boundaries are doubled; no real WSL is modified.
func TestIssue89InitWSLRepairKeepsExactConfiguredOwner(t *testing.T) {
	for _, variant := range []string{"healthy", "resolver-error", "payload-missing", "install-error", "wrong-path", "repaired"} {
		t.Run(variant, func(t *testing.T) {
			withWindowsMode(t)
			withVerifiedWSLDriverFixture(t)
			root := t.TempDir()
			path := filepath.Join(root, ".sqlrs", "config.yaml")
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			const installed = "/home/user/.local/lib/sqlrs/sqlrs-engine"
			contents := []byte("engine:\n  wsl:\n    mode: required\n    distro: Ubuntu\n    enginePath: " + installed + "\nx-user: keep\n")
			if err := os.WriteFile(path, contents, 0600); err != nil {
				t.Fatal(err)
			}
			oldValidate, oldResolve, oldInstall := validateInstalledWSLEngineFn, resolveWSLPayloadFn, runWSLCommandWithInputFn
			t.Cleanup(func() {
				validateInstalledWSLEngineFn, resolveWSLPayloadFn, runWSLCommandWithInputFn = oldValidate, oldResolve, oldInstall
			})
			validateInstalledWSLEngineFn = func(_ context.Context, distro, destination string, _ bool) error {
				if distro != "Ubuntu" || destination != installed {
					t.Fatal("inspection crossed configured owner")
				}
				if variant == "healthy" {
					return nil
				}
				return errors.New("installed engine invalid")
			}
			source := filepath.Join(t.TempDir(), "payload")
			if variant != "payload-missing" {
				if err := os.WriteFile(source, []byte("fixture engine payload"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			resolveWSLPayloadFn = func(string) (enginebin.Resolved, error) {
				if variant == "healthy" {
					t.Fatal("healthy installed engine unexpectedly rebound")
				}
				if variant == "resolver-error" {
					return enginebin.Resolved{}, errors.New("replacement unavailable")
				}
				return enginebin.Resolved{Path: source, Kind: enginebin.KindWSLPayload}, nil
			}
			installCalls := 0
			runWSLCommandWithInputFn = func(_ context.Context, distro string, _ bool, _ string, script string, _ string, _ ...string) (string, error) {
				installCalls++
				if distro != "Ubuntu" || !strings.Contains(script, "__SQLRS_JDBC_PAYLOAD__") {
					t.Fatal("repair lost its exact distro or bundled driver")
				}
				if variant == "install-error" {
					return "", errors.New("installation refused")
				}
				if variant == "wrong-path" {
					return "/another/engine\n", nil
				}
				return installed + "\n", nil
			}
			var output bytes.Buffer
			err := runInit(&output, root, "", []string{"local"}, false)
			if variant == "healthy" || variant == "repaired" {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				var problem *ExitError
				if !errors.As(err, &problem) || problem.Code != 1 || !strings.Contains(err.Error(), "WSL engine repair failed") {
					t.Fatalf("repair failure escaped its documented category: %v", err)
				}
			}
			wantInstall := variant == "install-error" || variant == "wrong-path" || variant == "repaired"
			if (installCalls == 1) != wantInstall || installCalls > 1 {
				t.Fatalf("unexpected install attempts: %d", installCalls)
			}
			if bytes, err := os.ReadFile(path); err != nil || !reflect.DeepEqual(bytes, contents) {
				t.Fatal("repair rewrote user configuration", err)
			}
		})
	}
}

// CI04: supported config values round-trip without losing unrelated fields;
// the public configuration is newline terminated and paths retain ownership.
func TestIssue89InitConfigRoundTripPreservesUserFields(t *testing.T) {
	root := t.TempDir()
	base := map[string]any{"x-user": map[string]any{"name": "kept", "enabled": true}, "client": map[string]any{"output": "json"}}
	data, err := buildWorkspaceConfig(initOptions{Mode: "local", Snapshot: "copy", EnginePath: "../bin/engine", StorePath: filepath.Join(root, "store")}, nil, base)
	if err != nil || len(data) == 0 || data[len(data)-1] != '\n' {
		t.Fatal("invalid config output", err)
	}
	var decoded map[string]any
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded["x-user"], base["x-user"]) || nestedString(decoded, "client", "output") != "json" || nestedString(decoded, "orchestrator", "daemonPath") != "../bin/engine" {
		t.Fatal("config round-trip lost preserved values", decoded)
	}
}
