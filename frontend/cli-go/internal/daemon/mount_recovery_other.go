//go:build !windows

package daemon

import (
	"context"
	"fmt"
)

// recoverWSLMountStart preserves the original no-attach start refusal (P03).
// See issue173-coverage-boundary-amendment-2026-12-08.md.
func recoverWSLMountStart(_ context.Context, _ ConnectOptions, _ string, unitErr error) (bool, error) {
	return false, unitErr
}

// recoverWSLMountMismatch preserves the mismatch and mount-log diagnostics;
// non-Windows clients never attempt host VHDX attachment.
func recoverWSLMountMismatch(ctx context.Context, opts ConnectOptions, unit, _, fstype, fs string) error {
	return appendWSLMountLogs(ctx, opts.WSLDistro, unit, fmt.Errorf("WSL store mount is %s, expected %s", fs, fstype))
}
