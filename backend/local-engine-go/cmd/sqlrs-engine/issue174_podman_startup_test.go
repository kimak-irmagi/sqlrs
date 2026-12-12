package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/store/sqlite"
)

// S01/M01: repeat the approved initialized-store factory refusal with existing
// Podman connection metadata. Its explicit <none> identity must not become an
// SSH key. SQLite initialization and owned-handle cleanup remain real; the
// existing command/TestMain observers do not qualify native container absence.
func TestIssue174InitializedPodmanStoreFactoryRefusal(t *testing.T) {
	root := t.TempDir()
	dbPath, state := filepath.Join(root, "state.db"), filepath.Join(root, "engine.json")
	const uri = "ssh://core@127.0.0.1:52830/run/user/501/podman/podman.sock"
	t.Setenv("SQLRS_STATE_STORE", root)
	t.Setenv("SQLRS_STATE_DB", dbPath)
	t.Setenv("SQLRS_CONTAINER_RUNTIME", "podman")
	t.Setenv("SQLRS_ISSUE174_PODMAN_METADATA_CHILD", "1")
	t.Setenv("CONTAINER_HOST", "")
	t.Setenv("CONTAINER_SSHKEY", "")
	previousStore, previousLook, previousCommand := newStoreFn, execLookPathFn, execCommandContextFn
	t.Cleanup(func() {
		newStoreFn, execLookPathFn, execCommandContextFn = previousStore, previousLook, previousCommand
	})
	binary := filepath.Join(root, "podman")
	execLookPathFn = func(name string) (string, error) {
		if name != "podman" {
			t.Fatal("startup resolved a different runtime", name)
		}
		return binary, nil
	}
	commands := 0
	execCommandContextFn = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		commands++
		if name != binary || len(args) < 3 || !reflect.DeepEqual(args[:3], []string{"system", "connection", "list"}) {
			t.Fatal("startup requested a different metadata capability", name, args)
		}
		return exec.CommandContext(ctx, os.Args[0], "-test.run=^TestIssue174PodmanMetadataChild$")
	}
	var owned *sql.DB
	calls := 0
	newStoreFn = func(db *sql.DB) (*sqlite.Store, error) {
		calls++
		owned = db
		var formats int
		if err := db.QueryRow(`SELECT count(*) FROM managed_store_format WHERE slot=1`).Scan(&formats); err != nil || formats != 1 {
			t.Fatal("store factory preceded real initialization", formats, err)
		}
		if os.Getenv("CONTAINER_HOST") != uri || os.Getenv("CONTAINER_SSHKEY") != "" {
			t.Fatal("explicit absent Podman identity became an SSH credential")
		}
		return nil, errors.New("issue174 initialized store refused")
	}
	code, err := run([]string{"--listen=127.0.0.1:0", "--write-engine-json=" + state})
	if code != 1 || err == nil || err.Error() != "open state db: issue174 initialized store refused" || calls != 1 || commands != 1 {
		t.Fatal("startup did not stop at the intended initialized factory", code, err, calls, commands)
	}
	if _, err := os.Lstat(state); !os.IsNotExist(err) {
		t.Fatal("refused startup advertised an endpoint", err)
	}
	if owned == nil || owned.PingContext(t.Context()) == nil {
		t.Fatal("startup retained its owned database handle")
	}
}

// A raw Go child avoids shell interpretation of the literal <none> metadata.
// The parent runtime resolver supplies the inherited environment itself.
func TestIssue174PodmanMetadataChild(t *testing.T) {
	if os.Getenv("SQLRS_ISSUE174_PODMAN_METADATA_CHILD") != "1" {
		return
	}
	if _, err := fmt.Fprint(os.Stdout, "ssh://core@127.0.0.1:52830/run/user/501/podman/podman.sock\t<none>\n"); err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}
