//go:build linux

package snapshot

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

// S01/S01: real owned child commands qualify the executor adapter only, not a
// native overlay mount. Cancellation waits for a native FIFO barrier, no sleeps.
func TestS01OwnedExecRunner(t *testing.T) {
	r := execRunner{}
	if e := r.Run(t.Context(), "sh", []string{"-c", "exit 0"}); e != nil {
		t.Fatal(e)
	}
	var exit *exec.ExitError
	if e := r.Run(t.Context(), "sh", []string{"-c", "exit 7"}); !errors.As(e, &exit) || exit.ExitCode() != 7 {
		t.Fatal("silent child failure changed", e)
	}
	fifo := filepath.Join(t.TempDir(), "ready")
	if e := syscall.Mkfifo(fifo, 0600); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- r.Run(ctx, "sh", []string{"-c", `printf ready > "$1"; exec sleep 30`, "owned-runner", fifo})
	}()
	f, e := os.Open(fifo)
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(f)
	_ = f.Close()
	if e != nil || string(b) != "ready" {
		t.Fatal("owned child did not reach cancellation boundary", e)
	}
	cancel()
	if e := <-done; e == nil {
		t.Fatal("cancelled child became success")
	}
}
