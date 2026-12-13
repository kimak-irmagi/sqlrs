package app

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sqlrs/cli/internal/enginebin"
	"gopkg.in/yaml.v3"
)

// AM04 rejects malformed user configuration before discovery or publication.
// Requirements: issue174-macos-init-failure-amendment-2026-12-13.md.
func TestIssue174MacOSInitUserConfigurationFailure(t *testing.T) {
	home, executable := issue174MacInitEnvironment(t)
	calls := 0
	withHostResolver(t, func(req enginebin.Request) (enginebin.Resolved, error) {
		calls++
		return issue89DefaultHostResolver(req)
	})
	control := issue174MacUserWorkspace(t)
	args := []string{"local", "--snapshot", "copy", "--engine", executable}
	if err := runInit(io.Discard, control, "", args, false); err != nil || calls != 1 {
		t.Fatalf("valid control failed: %v, discovery=%d", err, calls)
	}
	root := issue174MacUserWorkspace(t)
	userConfig := filepath.Join(home, "Library", "Application Support", "sqlrs", "config", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(userConfig), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userConfig, []byte("orchestrator: [broken\n"), 0600); err != nil {
		t.Fatal(err)
	}
	before, homeBefore := issue174MacTree(t, root), issue174MacTree(t, home)
	calls = 0
	err := runInit(io.Discard, root, "", args, false)
	issue174MacUsageError(t, err)
	if !strings.Contains(err.Error(), "Invalid host engine configuration") || calls != 0 || !reflect.DeepEqual(before, issue174MacTree(t, root)) || !reflect.DeepEqual(homeBefore, issue174MacTree(t, home)) {
		t.Fatalf("configuration failure lost diagnostic or changed files: %v, discovery=%d", err, calls)
	}
}

// AM05 preserves the externally changed namespace when a required re-read fails.
func TestIssue174MacOSInitUpdateConfigurationDisappears(t *testing.T) {
	_, executable := issue174MacInitEnvironment(t)
	root := issue174MacUserWorkspace(t)
	marker := filepath.Join(root, ".sqlrs")
	if err := os.MkdirAll(marker, 0700); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(marker, "config.yaml")
	if err := os.WriteFile(configPath, []byte("x-user: keep\n"), 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	withHostResolver(t, func(req enginebin.Request) (enginebin.Resolved, error) {
		calls++
		return issue89DefaultHostResolver(req)
	})
	args := []string{"local", "--update", "--snapshot", "copy", "--engine", executable}
	if err := runInit(io.Discard, root, "", args, false); err != nil || calls != 1 {
		t.Fatalf("valid update failed: %v, discovery=%d", err, calls)
	}
	config, err := readConfigMap(configPath)
	if err != nil || config["x-user"] != "keep" || nestedMapString(config, "snapshot", "backend") != "copy" {
		t.Fatalf("valid update lost user configuration: %v, %v", config, err)
	}
	var afterExternalRemoval map[string]string
	calls = 0
	withHostResolver(t, func(req enginebin.Request) (enginebin.Resolved, error) {
		calls++
		resolved, err := issue89DefaultHostResolver(req)
		if err != nil {
			return resolved, err
		}
		if err := os.Remove(configPath); err != nil {
			t.Fatal(err)
		}
		afterExternalRemoval = issue174MacTree(t, root)
		return resolved, nil
	})
	err = runInit(io.Discard, root, "", args, false)
	var problem *ExitError
	if !errors.As(err, &problem) || problem.Code != 4 || !strings.Contains(err.Error(), "Cannot read config.yaml") || calls != 1 || afterExternalRemoval == nil || !reflect.DeepEqual(afterExternalRemoval, issue174MacTree(t, root)) {
		t.Fatalf("required re-read failure lost category or changed workspace: %v, discovery=%d", err, calls)
	}
	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Fatalf("missing configuration was silently replaced: %v", err)
	}
}

// AM06 retains a committed remote profile even if the later provider output fails.
func TestIssue174MacOSInitProviderOutputFailure(t *testing.T) {
	issue174MacInitEnvironment(t)
	hostCalls := 0
	withHostResolver(t, func(enginebin.Request) (enginebin.Resolved, error) {
		hostCalls++
		return enginebin.Resolved{}, errors.New("unexpected host discovery")
	})
	var requests atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/v1/connection-info" {
			t.Errorf("unexpected discovery path: %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"installation_id":"am06-installation","endpoints":{"control":%q,"current":%q},"auth_providers":[{"id":"am-provider","display_name":"AM provider","adapter":"oidc"}]}`, server.URL, server.URL)
	}))
	t.Cleanup(server.Close)
	control := issue174MacUserWorkspace(t)
	var output bytes.Buffer
	if err := runInit(&output, control, "", []string{"remote", server.URL}, false); err != nil || !strings.Contains(output.String(), "sqlrs auth login am-provider") {
		t.Fatalf("valid remote control failed: %v, output=%q", err, output.String())
	}
	root := issue174MacUserWorkspace(t)
	configPath := filepath.Join(root, ".sqlrs", "config.yaml")
	outputErr := errors.New("AM06 output unavailable")
	writes := 0
	writer := writerFunc(func([]byte) (int, error) {
		writes++
		if _, err := os.Stat(configPath); err != nil {
			t.Fatalf("output attempted before configuration publication: %v", err)
		}
		return 0, outputErr
	})
	err := runInit(writer, root, "", []string{"remote", server.URL}, false)
	if !errors.Is(err, outputErr) || writes < 2 || hostCalls != 0 || requests.Load() != 2 {
		t.Fatalf("provider output failure lost identity/order: %v, writes=%d, host=%d, requests=%d", err, writes, hostCalls, requests.Load())
	}
	if !reflect.DeepEqual(issue174MacTree(t, control), issue174MacTree(t, root)) {
		t.Fatal("output failure changed the successfully published configuration or user files")
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := yaml.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if nestedMapString(saved, "profiles", "remote", "auth", "mode") != "remoteSession" || nestedMapString(saved, "profiles", "remote", "endpoint") != server.URL || nestedMapString(saved, "profiles", "remote", "installationID") != "am06-installation" || nestedMapString(saved, "profiles", "remote", "installationEndpoint") != server.URL || bytes.Contains(data, []byte("am-provider")) {
		t.Fatalf("published profile lost discovered identity or persisted provider catalogue: %s", data)
	}
}

// The approved cases use isolated user paths and reject unexpected provisioning.
func issue174MacInitEnvironment(t *testing.T) (string, string) {
	t.Helper()
	home := issue173CanonicalTempDir(t)
	t.Setenv("HOME", home)
	t.Setenv("SQLRS_STATE_STORE", filepath.Join(home, "state-store"))
	previous := initLocalBtrfsStoreFn
	initLocalBtrfsStoreFn = func(localBtrfsInitOptions) (localBtrfsInitResult, error) {
		t.Fatal("unexpected Btrfs provisioning")
		return localBtrfsInitResult{}, errors.New("unexpected Btrfs provisioning")
	}
	t.Cleanup(func() { initLocalBtrfsStoreFn = previous })
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return home, executable
}

func issue174MacUserWorkspace(t *testing.T) string {
	t.Helper()
	root := issue173CanonicalTempDir(t)
	if err := os.WriteFile(filepath.Join(root, "keep.txt"), []byte("user data\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return root
}
