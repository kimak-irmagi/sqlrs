package prepare

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// withPersistentFileLock owns exclusion until fn returns, panics, or the process
// exits. Never truncate or unlink the file: another process may hold its inode.
// Requirements: issue171-state-build-lock-proposal-2026-12-17.md. Callers choose
// distinct paths and maintain state-build -> eviction -> SQLite lock order.
func withPersistentFileLock(ctx context.Context, path string, fn func() error) error {
	if fn == nil {
		return fmt.Errorf("lock callback is required")
	}
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("lock path is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("lock path must be a regular file")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	handle, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer handle.Close()
	info, err := handle.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("lock descriptor must be a regular file")
	}
	// Recheck after opening and after the kernel grants ownership. A descriptor
	// for an unlinked/replaced file cannot protect users opening the current path.
	checkIdentity := func() error {
		current, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !current.Mode().IsRegular() || !os.SameFile(info, current) {
			return fmt.Errorf("lock path no longer identifies its descriptor")
		}
		return nil
	}
	if err := checkIdentity(); err != nil {
		return err
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		acquired, err := tryEvictionFileLock(handle)
		if err != nil {
			return err
		}
		if acquired {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := checkIdentity(); err != nil {
				return err
			}
			return fn()
		}
		timer := time.NewTimer(50 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
