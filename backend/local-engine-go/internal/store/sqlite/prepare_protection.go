package sqlite

import (
	"context"
	"github.com/sqlrs/engine-local/internal/store"
)

// StateProtectedByPrepare shares queue's durable ownership policy before physical
// removal. Independent output and retained source references have distinct lives.
// Requirements: issue171-delivery-plan-2026-12-13.md §4A, A02/A03/CC04.
func (s *Store) StateProtectedByPrepare(ctx context.Context, stateID string) (bool, error) {
	return store.ReadPrepareStateProtection(ctx, s.db, stateID)
}
