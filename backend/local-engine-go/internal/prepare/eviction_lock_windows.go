//go:build windows

package prepare

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// tryEvictionFileLock never blocks in the kernel; contention returns to the
// context-aware common loop. Closing the descriptor or process releases it.
// Requirements: issue171-delivery-plan-2026-12-13.md §4A, A01/CC09/DF08.
func tryEvictionFileLock(file *os.File) (bool, error) {
	err := windows.LockFileEx(windows.Handle(file.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0, 1, 0, &windows.Overlapped{})
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return false, nil
	}
	return err == nil, err
}
