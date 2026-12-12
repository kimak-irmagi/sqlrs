package daemon

import (
	"context"
	"fmt"
	"strings"
)

// recoverWSLMountStart retains attach/start and later findmnt verification,
// including the post-attach unit error used in combined diagnostics (P02).
// See issue173-coverage-boundary-amendment-2026-12-08.md.
func recoverWSLMountStart(ctx context.Context, opts ConnectOptions, unit string, unitErr error) (bool, error) {
	if strings.TrimSpace(opts.WSLVHDXPath) == "" {
		return false, unitErr
	}
	if err := attachVHDXToWSL(ctx, opts.WSLVHDXPath, opts.Verbose); err != nil {
		return false, appendWSLMountLogs(ctx, opts.WSLDistro, unit, err)
	}
	if err := ensureWSLMountUnitActive(ctx, opts.WSLDistro, unit); err != nil {
		unitErr = err
		logVerbose(opts.Verbose, "WSL mount unit not active after attach: %v", err)
	} else {
		unitErr = nil
	}
	return true, unitErr
}

// recoverWSLMountMismatch retries attachment only with a configured VHDX;
// all commands keep the original context and normalized mount coordinates.
func recoverWSLMountMismatch(ctx context.Context, opts ConnectOptions, unit, storeDir, fstype, fs string) error {
	if strings.TrimSpace(opts.WSLVHDXPath) == "" {
		return appendWSLMountLogs(ctx, opts.WSLDistro, unit, fmt.Errorf("WSL store mount is %s, expected %s", fs, fstype))
	}
	var mountUnitErr error
	logVerbose(opts.Verbose, "WSL store mount is %s, retrying attach/start", fs)
	if attachErr := attachVHDXToWSL(ctx, opts.WSLVHDXPath, opts.Verbose); attachErr != nil {
		return appendWSLMountLogs(ctx, opts.WSLDistro, unit, attachErr)
	}
	if err := ensureWSLMountUnitActive(ctx, opts.WSLDistro, unit); err != nil {
		mountUnitErr = err
		logVerbose(opts.Verbose, "WSL mount unit still not active after retry attach: %v", err)
	} else {
		mountUnitErr = nil
	}
	out, err := runWSLCommandInInitNamespace(ctx, opts.WSLDistro, "findmnt", "-n", "-o", "FSTYPE", "-T", storeDir)
	if err != nil {
		if mountUnitErr == nil && shouldIgnoreWSLStoreMountVerificationError(opts, err) {
			logVerbose(opts.Verbose, "ignoring transient WSL store verification retry failure: %v", err)
			return nil
		}
		if mountUnitErr != nil {
			return fmt.Errorf("%v; findmnt retry failed: %w", mountUnitErr, err)
		}
		return err
	}
	fs = strings.TrimSpace(out)
	if fs == "" {
		if mountUnitErr != nil {
			return fmt.Errorf("%v; WSL store mount is not available (empty fstype)", mountUnitErr)
		}
		return fmt.Errorf("WSL store mount is not available (empty fstype)")
	}
	if fs != fstype {
		mismatchErr := fmt.Errorf("WSL store mount is %s, expected %s", fs, fstype)
		if mountUnitErr != nil {
			mismatchErr = fmt.Errorf("%v; %w", mountUnitErr, mismatchErr)
		}
		return appendWSLMountLogs(ctx, opts.WSLDistro, unit, mismatchErr)
	}
	return nil
}
