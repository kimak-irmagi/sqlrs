package prepare

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/statefs"
)

// SL01–SL04 follow issue171-state-build-lock-proposal-2026-12-17.md.
// The child signals only from inside the protected callback; killing it cannot
// execute a Go defer and therefore tests kernel ownership rather than tokens.
func TestIssue171SL01StateBuildProcessOwnership(t *testing.T) {
	for _, mode := range []string{"orderly", "killed"} {
		t.Run(mode, func(t *testing.T) {
			state := filepath.Join(t.TempDir(), "states", "state-a")
			owner := issue171StartBuildOwner(t, state)
			path := stateBuildLockPath(state, "copy")
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			old := time.Now().Add(-48 * time.Hour)
			if err := os.Chtimes(path, old, old); err != nil {
				t.Fatal(err)
			}
			issue171BuildContenderRefuses(t, state)
			if mode == "orderly" {
				owner.release(t)
			} else {
				if err := owner.cmd.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-owner.done:
					if err == nil {
						t.Fatal("killed child exited normally")
					}
				case <-time.After(10 * time.Second):
					t.Fatal("child did not exit")
				}
				if _, err := os.Stat(state + ".orderly"); !os.IsNotExist(err) {
					t.Fatal("killed child executed cleanup", err)
				}
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			calls := 0
			if err := withStateBuildLock(ctx, state, path, "copy", func() error { calls++; return nil }); err != nil || calls != 1 {
				t.Fatal("dead owner prevents reentry", err, calls)
			}
			current, err := os.Stat(path)
			if err != nil || !os.SameFile(info, current) {
				t.Fatal("descriptor identity was removed/replaced", err)
			}
		})
	}
}

func TestIssue171SL02MarkerCannotGrantOwnership(t *testing.T) {
	state := filepath.Join(t.TempDir(), "states", "state-a")
	owner := issue171StartBuildOwner(t, state)
	path := stateBuildLockPath(state, "copy")
	original, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(state, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stateBuildMarkerPath(state, "copy"), []byte("marker without metadata"), 0600); err != nil {
		t.Fatal(err)
	}
	issue171BuildContenderRefuses(t, state)
	current, err := os.Stat(path)
	if err != nil || !os.SameFile(original, current) {
		t.Fatal("marker displaced live holder", err)
	}
	owner.release(t)
	problem := errors.New("actual metadata missing")
	calls := 0
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	err = withStateBuildLock(ctx, state, path, "copy", func() error { calls++; return problem })
	if !errors.Is(err, problem) || calls != 1 {
		t.Fatal("marker bypassed protected metadata check", err, calls)
	}
}

func TestIssue171SL03ExternalIndependentBuildFiles(t *testing.T) {
	for _, kind := range []string{"copy", "btrfs"} {
		t.Run(kind, func(t *testing.T) {
			state := filepath.Join(t.TempDir(), "states", "state-a")
			path := stateBuildLockPath(state, kind)
			want := filepath.Join(filepath.Dir(state), stateBuildLockDirName, "state-a.lock")
			if path != want {
				t.Fatalf("lock enters removable snapshot: %s want %s", path, want)
			}
			if err := os.MkdirAll(state, 0700); err != nil {
				t.Fatal(err)
			}
			payload := []byte("actual snapshot data")
			if err := os.WriteFile(filepath.Join(state, "data"), payload, 0600); err != nil {
				t.Fatal(err)
			}
			err := withStateBuildLock(t.Context(), state, path, kind, func() error {
				original, err := os.Stat(path)
				if err != nil {
					return err
				}
				if kind == "copy" {
					fs := statefs.NewManager(statefs.Options{Backend: "copy"})
					dest := state + "-snapshot"
					if err := fs.Snapshot(t.Context(), state, dest); err != nil {
						return err
					}
					data, err := os.ReadFile(filepath.Join(dest, "data"))
					if err != nil || string(data) != string(payload) {
						return fmt.Errorf("real copy lost snapshot bytes: %v", err)
					}
					if _, err := os.Lstat(filepath.Join(dest, stateBuildLockName)); !os.IsNotExist(err) {
						return fmt.Errorf("snapshot contains build descriptor: %v", err)
					}
					if err := fs.RemovePath(t.Context(), dest); err != nil {
						return err
					}
				}
				// Removing owned snapshot bytes cannot remove the descriptor.
				if err := os.RemoveAll(state); err != nil {
					return err
				}
				current, err := os.Stat(path)
				if err != nil {
					return err
				}
				if !os.SameFile(original, current) {
					return errors.New("snapshot removal replaced lock")
				}
				other := filepath.Join(filepath.Dir(state), "state-b")
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()
				return withStateBuildLock(ctx, other, stateBuildLockPath(other, kind), kind, func() error { return nil })
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestIssue171SL04BuildLockFailures(t *testing.T) {
	t.Run("symlink", func(t *testing.T) {
		root := t.TempDir()
		path, foreign := issue171BuildForeignLink(t, root)
		const payload = "foreign lock bytes"
		if err := os.WriteFile(foreign, []byte(payload), 0600); err != nil {
			t.Fatal(err)
		}
		calls := 0
		if err := withStateBuildLock(t.Context(), root, path, "copy", func() error { calls++; return nil }); err == nil || calls != 0 {
			t.Fatal("symlink granted ownership", err, calls)
		}
		if data, err := os.ReadFile(foreign); err != nil || string(data) != payload {
			t.Fatal("foreign bytes changed", err)
		}
		if info, err := os.Lstat(path); err != nil || info.Mode()&(os.ModeSymlink|os.ModeIrregular) == 0 {
			t.Fatal("link replaced", err)
		}
		if err := withStateBuildLock(t.Context(), root, foreign, "copy", func() error { return nil }); err != nil {
			t.Fatal("positive regular-file control", err)
		}
	})
	t.Run("cancelled-waiter", func(t *testing.T) {
		state := filepath.Join(t.TempDir(), "state")
		owner := issue171StartBuildOwner(t, state)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		waiting := &issue171ObservedWaitContext{Context: ctx, waiting: make(chan struct{})}
		done := make(chan error, 1)
		go func() {
			done <- withStateBuildLock(waiting, state, stateBuildLockPath(state, "copy"), "copy", func() error { return errors.New("cancelled contender entered") })
		}()
		select {
		case <-waiting.waiting:
		case <-time.After(5 * time.Second):
			t.Fatal("contender never waited")
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("cancelled waiter did not exit")
		}
		issue171BuildContenderRefuses(t, state)
		owner.release(t)
	})
	t.Run("pre-cancel", func(t *testing.T) {
		state := filepath.Join(t.TempDir(), "absent", "state")
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		calls := 0
		err := withStateBuildLock(ctx, state, stateBuildLockPath(state, "copy"), "copy", func() error { calls++; return nil })
		if !errors.Is(err, context.Canceled) || calls != 0 {
			t.Fatal(err, calls)
		}
		if _, err := os.Stat(filepath.Dir(state)); !os.IsNotExist(err) {
			t.Fatal("pre-cancel created files", err)
		}
	})
	for _, mode := range []string{"error", "panic", "permission", "directory"} {
		t.Run(mode, func(t *testing.T) {
			state := filepath.Join(t.TempDir(), "state")
			path := stateBuildLockPath(state, "copy")
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if mode == "directory" {
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
				if err := withStateBuildLock(t.Context(), state, path, "copy", func() error { t.Error("entered directory"); return nil }); err == nil {
					t.Fatal("directory accepted")
				}
				return
			}
			const payload = "foreign persistent bytes"
			if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
				t.Fatal(err)
			}
			original, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			problem := errors.New("callback error")
			if mode == "permission" {
				release, cause := issue171DenyEvictionOpen(t, path)
				err := withStateBuildLock(ctx, state, path, "copy", func() error { t.Error("entered denied file"); return nil })
				if !errors.Is(err, cause) {
					t.Fatal("lost native denial", err, cause)
				}
				release()
			} else if mode == "panic" {
				func() {
					defer func() {
						if recover() != problem {
							t.Error("panic not propagated")
						}
					}()
					_ = withStateBuildLock(ctx, state, path, "copy", func() error { panic(problem) })
				}()
			} else if err := withStateBuildLock(ctx, state, path, "copy", func() error { return problem }); !errors.Is(err, problem) {
				t.Fatal("lost callback error", err)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != payload {
				t.Fatal("foreign bytes changed", err)
			}
			current, err := os.Stat(path)
			if err != nil || !os.SameFile(original, current) {
				t.Fatal("file replaced", err)
			}
			calls := 0
			if err := withStateBuildLock(ctx, state, path, "copy", func() error { calls++; return nil }); err != nil || calls != 1 {
				t.Fatal("callback exit retained ownership", err, calls)
			}
		})
	}
}

func issue171BuildContenderRefuses(t *testing.T, state string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	calls := 0
	err := withStateBuildLock(ctx, state, stateBuildLockPath(state, "copy"), "copy", func() error { calls++; return nil })
	if !errors.Is(err, context.DeadlineExceeded) || calls != 0 {
		t.Fatal("contender stole live ownership", err, calls)
	}
}

func issue171StartBuildOwner(t *testing.T, state string) *issue171LockOwner {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestIssue171StateBuildOwnerHelper$", "--", "issue171-state-build", state)
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	owner := &issue171LockOwner{cmd: cmd, input: input, done: make(chan error, 1)}
	go func() { owner.done <- cmd.Wait(); close(owner.done) }()
	t.Cleanup(func() {
		_ = input.Close()
		_ = cmd.Process.Kill()
		select {
		case <-owner.done:
		case <-time.After(10 * time.Second):
			t.Error("build child cleanup timed out")
		}
	})
	ready := make(chan bool, 1)
	go func() {
		scanner := bufio.NewScanner(output)
		ready <- scanner.Scan() && scanner.Text() == "ISSUE171_BUILD_HELD"
	}()
	select {
	case ok := <-ready:
		if !ok {
			t.Fatal("child never acquired build lock")
		}
	case <-time.After(15 * time.Second):
		t.Fatal("child did not enter build callback")
	}
	return owner
}

func TestIssue171StateBuildOwnerHelper(t *testing.T) {
	if len(os.Args) < 3 || os.Args[len(os.Args)-2] != "issue171-state-build" {
		return
	}
	state := os.Args[len(os.Args)-1]
	err := withStateBuildLock(t.Context(), state, stateBuildLockPath(state, "copy"), "copy", func() error {
		fmt.Println("ISSUE171_BUILD_HELD")
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() || scanner.Text() != "release" {
			return io.ErrUnexpectedEOF
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state+".orderly", []byte("orderly"), 0600); err != nil {
		t.Fatal(err)
	}
}
