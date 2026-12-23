package statefs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RemovalPreflight may refuse before readiness changes. It must perform no
// writes, including on error; destructive effects belong to RemovePath only.
// Requirements: issue171-delivery-plan-2026-12-13.md §4A, A06/DF06.
type RemovalPreflight interface {
	CheckRemoval(context.Context, string) error
}

// RemovePublishedState revokes publication before destructive backend entry.
// The caller must fence reference admission through this whole operation.
// started=false means pre-start refusal; started=true does not promise rollback
// if the backend partially removes bytes. Never restore readiness on error.
// An absent marker permits authorized repeat deletion, never source adoption.
// Requirements: issue171-delivery-plan-2026-12-13.md §4A, A06/DF06. Ordinary
// runtime/temporary-directory cleanup continues to use RemovePath directly.
func RemovePublishedState(ctx context.Context, fs StateFS, dir string) (started bool, err error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if fs == nil || strings.TrimSpace(dir) == "" || !filepath.IsAbs(dir) ||
		filepath.Clean(dir) == filepath.VolumeName(dir)+string(filepath.Separator) {
		return false, fmt.Errorf("published state removal requires an absolute owned directory")
	}
	info, err := os.Lstat(dir)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	if err == nil && !info.IsDir() {
		return false, fmt.Errorf("published state removal target is not a directory")
	}
	if preflight, ok := fs.(RemovalPreflight); ok {
		if err := preflight.CheckRemoval(ctx, dir); err != nil {
			return false, err
		}
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := os.Remove(PublishedMarkerPath(dir, fs.Kind())); err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("cannot revoke published state readiness: %w", err)
	}
	return true, fs.RemovePath(ctx, dir)
}
