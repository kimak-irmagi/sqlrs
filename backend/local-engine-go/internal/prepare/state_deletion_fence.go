package prepare

import (
	"context"
	"fmt"
	"strings"
)

// GuardStateDeletion shares the admission/eviction descriptor with explicit
// deletion. Nil removal is a read-only observation, never a lasting permit.
// A removal callback must do bounded local reference checks and removal only;
// runtime retirement and other application-lock waits belong outside this gate.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func (m *PrepareService) GuardStateDeletion(ctx context.Context, stateID string, remove func() error) (blocked bool, err error) {
	if m == nil || strings.TrimSpace(m.stateStoreRoot) == "" || strings.TrimSpace(stateID) == "" {
		return false, fmt.Errorf("prepare state deletion authority is unavailable")
	}
	reader, ok := m.queue.(interface {
		IsStatePinnedForPrepare(context.Context, string) (bool, error)
	})
	if !ok {
		return false, fmt.Errorf("prepare state protection reader is unavailable")
	}
	err = withEvictLock(ctx, m.stateStoreRoot, func() error {
		var readErr error
		blocked, readErr = reader.IsStatePinnedForPrepare(ctx, stateID)
		if readErr != nil || blocked {
			return readErr
		}
		if remove == nil {
			return nil
		}
		return remove()
	})
	return blocked, err
}
