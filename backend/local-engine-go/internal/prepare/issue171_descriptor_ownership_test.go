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
	"sync"
	"testing"
	"time"
)

// A01/CC09/DF08 exercises actual cross-process ownership, not a stale-file
// simulation. See issue171-test-program-2026-12-13.md and delivery plan §4A.
func TestIssue171A01DescriptorOwnership(t *testing.T) {
	t.Run("uncontended-persistent-file", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, evictLockFileName)
		const payload = "persistent descriptor identity\n"
		if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-24 * time.Hour)
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		original, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			problem := errors.New("protected callback result")
			calls := 0
			err := withEvictLock(ctx, root, func() error { calls++; return problem })
			cancel()
			if !errors.Is(err, problem) || calls != 1 {
				t.Fatalf("callback result lost: %v calls=%d", err, calls)
			}
			current, err := os.Stat(path)
			if err != nil || !os.SameFile(original, current) {
				t.Fatalf("persistent descriptor file replaced: %v", err)
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != payload {
				t.Fatalf("unrelated file bytes changed: %q %v", data, err)
			}
		}
	})
	t.Run("live-old-holder", func(t *testing.T) {
		root := t.TempDir()
		owner := issue171StartLockOwner(t, root)
		path := filepath.Join(root, evictLockFileName)
		old := time.Now().Add(-24 * time.Hour)
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		original, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		calls := 0
		err = withEvictLock(ctx, root, func() error { calls++; return nil })
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) || calls != 0 {
			t.Fatalf("old live owner displaced: %v calls=%d", err, calls)
		}
		current, err := os.Stat(path)
		if err != nil || !os.SameFile(original, current) {
			t.Fatalf("contender replaced owner file: %v", err)
		}
		owner.release(t)
		issue171AcquireReleasedLock(t, root)
	})
	t.Run("cancelled-waiter", func(t *testing.T) {
		root := t.TempDir()
		owner := issue171StartLockOwner(t, root)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		waiting := &issue171ObservedWaitContext{Context: ctx, waiting: make(chan struct{})}
		done := make(chan error, 1)
		go func() {
			done <- withEvictLock(waiting, root, func() error { return errors.New("cancelled waiter entered") })
		}()
		select {
		case <-waiting.waiting: // Done is consulted by the contended wait, after its failed acquisition.
		case <-time.After(5 * time.Second):
			t.Fatal("contender did not reach cancellable lock wait")
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatal("waiter did not preserve cancellation", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("cancelled waiter did not exit")
		}
		probe, stop := context.WithTimeout(t.Context(), 150*time.Millisecond)
		err := withEvictLock(probe, root, func() error { return errors.New("waiter released another owner") })
		stop()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("cancelled waiter affected owner", err)
		}
		owner.release(t)
	})
	for _, mode := range []string{"killed-holder", "orderly-holder"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			owner := issue171StartLockOwner(t, root)
			if mode == "orderly-holder" {
				owner.release(t)
			} else {
				if err := owner.cmd.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-owner.done:
					if err == nil {
						t.Fatal("killed child reported orderly exit")
					}
				case <-time.After(10 * time.Second):
					t.Fatal("killed owner did not exit")
				}
				if _, err := os.Stat(filepath.Join(root, "orderly")); !os.IsNotExist(err) {
					t.Fatal("child cleanup ran before kill", err)
				}
			}
			if _, err := os.Stat(filepath.Join(root, evictLockFileName)); err != nil {
				t.Fatal("release removed descriptor identity", err)
			}
			issue171AcquireReleasedLock(t, root)
		})
	}
	t.Run("path-directory-refusal", func(t *testing.T) {
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, evictLockFileName), 0700); err != nil {
			t.Fatal(err)
		}
		called := false
		if err := withEvictLock(t.Context(), root, func() error { called = true; return nil }); err == nil || called {
			t.Fatal("directory granted ownership", err, called)
		}
	})
	t.Run("acquire-permission-refusal", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, evictLockFileName)
		const payload = "keep original lock bytes"
		if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
			t.Fatal(err)
		}
		release, cause := issue171DenyEvictionOpen(t, path)
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		called := false
		if err := withEvictLock(ctx, root, func() error { called = true; return nil }); !errors.Is(err, cause) || called {
			t.Fatal("native refusal lost cause or entered callback", err, cause, called)
		}
		release()
		if data, err := os.ReadFile(path); err != nil || string(data) != payload {
			t.Fatal("open refusal changed unrelated bytes", err)
		}
		issue171AcquireReleasedLock(t, root)
	})
}

// Observing Done avoids using a sleep as proof that the contender reached its
// context-aware contention path. It changes no production dependency.
type issue171ObservedWaitContext struct {
	context.Context
	once    sync.Once
	waiting chan struct{}
}

func (c *issue171ObservedWaitContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

func issue171AcquireReleasedLock(t *testing.T, root string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	calls := 0
	if err := withEvictLock(ctx, root, func() error { calls++; return nil }); err != nil || calls != 1 {
		t.Fatal("released descriptor remained busy", err, calls)
	}
}

type issue171LockOwner struct {
	cmd   *exec.Cmd
	input io.WriteCloser
	done  chan error
}

// The parent waits for a message emitted inside the child's protected callback.
// Process cleanup is exact and never touches another fixture's resources.
func issue171StartLockOwner(t *testing.T, root string) *issue171LockOwner {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestIssue171LockOwnerHelper$", "--", "issue171-lock-owner", root)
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
			t.Error("lock child cleanup timed out")
		}
	})
	ready := make(chan bool, 1)
	go func() {
		scanner := bufio.NewScanner(output)
		for scanner.Scan() {
			if scanner.Text() == "ISSUE171_LOCK_HELD" {
				ready <- true
				return
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		if !ok {
			t.Fatal("child failed before protected entry")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("child did not reach protected entry")
	}
	return owner
}

func (o *issue171LockOwner) release(t *testing.T) {
	t.Helper()
	if _, err := io.WriteString(o.input, "release\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-o.done:
		if err != nil {
			t.Fatal("orderly child failed", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("owner failed to release descriptor")
	}
}

// Helper entry only; its default no-op is not an acceptance variant.
func TestIssue171LockOwnerHelper(t *testing.T) {
	if len(os.Args) < 3 || os.Args[len(os.Args)-2] != "issue171-lock-owner" {
		return
	}
	root := os.Args[len(os.Args)-1]
	err := withEvictLock(t.Context(), root, func() error {
		fmt.Println("ISSUE171_LOCK_HELD")
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() || scanner.Text() != "release" {
			return errors.New("parent closed without release")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "orderly"), []byte("orderly exit"), 0600); err != nil {
		t.Fatal(err)
	}
}
