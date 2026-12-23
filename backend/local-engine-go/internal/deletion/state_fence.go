package deletion

import (
	"context"
	"errors"

	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// stateDeletionBlock preserves the exact late blocker after a stale tree
// projection. It is internal: HTTP still returns the existing blocked reasons.
type stateDeletionBlock struct{ stateID, reason string }

func (b *stateDeletionBlock) Error() string { return "state deletion blocked: " + b.reason }

// guardStateDeletion cannot infer no pins from missing managed wiring. Legacy
// isolated unmanaged callers keep their existing behavior; production managed
// construction injects prepare's callback. Instance-only retirement does not
// need a state-removal capability. See issue171-delivery-plan-2026-12-13.md §4A.
func (m *Manager) guardStateDeletion(ctx context.Context, stateID string, remove func() error) (bool, error) {
	if m.stateDeletionFence != nil {
		return m.stateDeletionFence(ctx, stateID, remove)
	}
	if m.access != nil {
		return false, storeError("managed state deletion fence is required")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if held, err := store.PrepareProtectsState(ctx, m.store, stateID); held || err != nil {
		return held, err
	}
	if remove != nil {
		return false, remove()
	}
	return false, nil
}

// deleteStateLeaf reacquires authority, reloads the exact state and checks
// children/instances INSIDE prepare's exclusion. The earlier tree/dry-run is
// not a permit. Native instance retirement was completed outside this callback.
// A byte/metadata failure can be partial; no cross-filesystem transaction is
// promised (A06/DF06 in issue171-delivery-plan-2026-12-13.md).
func (m *Manager) deleteStateLeaf(ctx context.Context, node DeleteNode) error {
	blocked, err := m.guardStateDeletion(ctx, node.ID, func() error {
		entry, found, err := m.store.GetState(ctx, node.ID)
		if err != nil {
			return err
		}
		if !found {
			if m.access == nil && m.stateDeletionFence == nil {
				// Preserve standalone orphan cleanup. Public DeleteState already
				// resolved its root; managed deletion never derives byte authority
				// from a stale projected node after its metadata has disappeared.
				if err := m.removeStateDir(node.ImageID, node.ID); err != nil {
					return err
				}
				return m.store.DeleteState(ctx, node.ID)
			}
			return nil
		}
		refs, err := m.hasDescendants(ctx, node.ID)
		if err != nil {
			return err
		}
		if refs {
			return &stateDeletionBlock{stateID: node.ID, reason: BlockHasDescendants}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if m.statefs == nil || m.stateStoreRoot == "" {
			if m.access != nil || m.stateDeletionFence != nil {
				return storeError("state removal filesystem is unavailable")
			}
			// Isolated metadata-only callers own no managed snapshot bytes.
			// Managed construction never receives this compatibility shortcut.
			return m.store.DeleteState(ctx, node.ID)
		}
		path, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, node.ID)
		if err != nil {
			return err
		}
		if _, err := statefs.RemovePublishedState(ctx, m.statefs, path); err != nil {
			return err
		}
		return m.store.DeleteState(ctx, node.ID)
	})
	if err != nil {
		return err
	}
	if blocked {
		return &stateDeletionBlock{stateID: node.ID, reason: BlockActiveTasks}
	}
	return nil
}

func applyStateDeletionBlock(result *DeleteResult, err error) bool {
	var block *stateDeletionBlock
	if !errors.As(err, &block) {
		return false
	}
	result.Outcome = OutcomeBlocked
	var mark func(*DeleteNode) bool
	mark = func(node *DeleteNode) bool {
		if node.Kind == "state" && node.ID == block.stateID {
			node.Blocked = block.reason
			return true
		}
		for i := range node.Children {
			if mark(&node.Children[i]) {
				node.Blocked = BlockBlockedDescendant
				return true
			}
		}
		return false
	}
	mark(&result.Root)
	return true
}
