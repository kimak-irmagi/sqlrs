package queue

import (
	"context"

	"github.com/sqlrs/engine-local/internal/store"
)

// IsStatePinnedForPrepare reads the same durable owners used by deletion-facing
// SQLite views. The caller must fence reference admission through actual removal;
// a successful read alone is not a lasting delete ticket.
// Requirements: issue171-delivery-plan-2026-12-13.md §4A, A02/A03/CC04.
func (s *SQLiteStore) IsStatePinnedForPrepare(ctx context.Context, stateID string) (bool, error) {
	if s == nil || s.db == nil {
		return false, ErrCommonAttempt
	}
	return store.ReadPrepareStateProtection(ctx, s.db, stateID)
}
