//go:build !windows

package prepare

import (
	"errors"
	"os"
	"syscall"
)

// tryEvictionFileLock uses OS descriptor ownership, released on close/death.
// Requirements: issue171-delivery-plan-2026-12-13.md §4A, A01/CC09/DF08.
func tryEvictionFileLock(file *os.File) (bool, error) {
	err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
		return false, nil
	}
	return err == nil, err
}
