package deletion_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/store"
)

// DA01–DA03 in issue171-a-coverage-2026-12-22.md. Intercept reads at
// the selected boundary while preserving the real SQLite and file writers.
type issue171DeletionReads struct {
	store.Store
	owner   store.PrepareStateProtection
	final   bool
	cut     string
	refusal error
	cancel  context.CancelFunc
}

func (s *issue171DeletionReads) StateProtectedByPrepare(ctx context.Context, id string) (bool, error) {
	if id == s.cut {
		return false, s.refusal
	}
	return s.owner.StateProtectedByPrepare(ctx, id)
}

func (s *issue171DeletionReads) GetState(ctx context.Context, id string) (store.StateEntry, bool, error) {
	if s.final && s.cut == "state-read" {
		return store.StateEntry{}, false, s.refusal
	}
	return s.Store.GetState(ctx, id)
}

func (s *issue171DeletionReads) ListStates(ctx context.Context, filter store.StateFilters) ([]store.StateEntry, error) {
	if s.final && s.cut == "descendant-read" {
		return nil, s.refusal
	}
	rows, err := s.Store.ListStates(ctx, filter)
	if err == nil && (s.cut == "standalone-cancel" || s.final && s.cut == "final-cancel") {
		s.cancel()
	}
	return rows, err
}

func TestIssue171DA01DA02FinalRemoval(t *testing.T) {
	for _, cut := range []string{"standalone-cancel", "state-read", "descendant-read", "final-cancel", "missing-row", "missing-filesystem", "free"} {
		t.Run(cut, func(t *testing.T) {
			f := newIssue171RemainingFence(t)
			id := strings.Repeat("a", 64)
			dir := f.state(t, id, "")
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			opts := f.opts
			s := &issue171DeletionReads{Store: opts.Store, owner: opts.Store.(store.PrepareStateProtection), cut: cut, refusal: errors.New("state catalog read failed"), cancel: cancel}
			opts.Store = s
			if cut == "standalone-cancel" {
				opts.Access = nil
				opts.StateDeletionFence = nil
			} else {
				opts.StateDeletionFence = func(ctx context.Context, key string, remove func() error) (bool, error) {
					if remove == nil {
						return f.opts.StateDeletionFence(ctx, key, nil)
					}
					return f.opts.StateDeletionFence(ctx, key, func() error {
						s.final = true
						if cut == "missing-row" {
							if err := s.Store.DeleteState(ctx, key); err != nil {
								return err
							}
						}
						return remove()
					})
				}
			}
			if cut == "missing-filesystem" {
				opts.StateFS = nil
			}
			m, err := deletion.NewManager(opts)
			mustIssue171Fence(t, err)
			result, found, err := m.DeleteState(ctx, id, deletion.DeleteOptions{Force: true})
			if !found || (cut != "standalone-cancel" && !s.final) {
				t.Fatal("did not reach removal boundary", err, result)
			}
			switch cut {
			case "standalone-cancel", "final-cancel":
				if !errors.Is(err, context.Canceled) {
					t.Fatal("lost cancellation", err)
				}
			case "state-read", "descendant-read":
				if !errors.Is(err, s.refusal) {
					t.Fatal("lost read error", err)
				}
			case "missing-filesystem":
				if err == nil || !strings.Contains(err.Error(), "filesystem is unavailable") {
					t.Fatal("missing filesystem permitted removal", err)
				}
			default:
				if err != nil || result.Outcome != deletion.OutcomeDeleted {
					t.Fatal("unexpected removal result", err, result)
				}
			}
			_, exists, err := s.Store.GetState(t.Context(), id)
			if err != nil || exists != (cut != "missing-row" && cut != "free") {
				t.Fatal("unexpected catalog state", exists, err)
			}
			if cut == "free" {
				if _, err := os.Stat(dir); !os.IsNotExist(err) {
					t.Fatal("free state directory remains", err)
				}
			} else {
				issue171KeepFenceBytes(t, f.opts.StateFS, dir)
			}
		})
	}
}

// DA03: traversal must stop before any removal on an unreadable owner.
func TestIssue171DA03OwnerRead(t *testing.T) {
	for _, where := range []string{"root", "child"} {
		t.Run(where, func(t *testing.T) {
			f := newIssue171RemainingFence(t)
			root, child := strings.Repeat("a", 64), strings.Repeat("b", 64)
			dirs := map[string]string{root: f.state(t, root, "")}
			if where == "child" {
				dirs[child] = f.state(t, child, root)
			}
			s := &issue171DeletionReads{Store: f.opts.Store, owner: f.opts.Store.(store.PrepareStateProtection), cut: root, refusal: errors.New("ownership unavailable")}
			if where == "child" {
				s.cut = child
			}
			f.opts.Store = s
			m, err := deletion.NewManager(f.opts)
			mustIssue171Fence(t, err)
			opts := deletion.DeleteOptions{Recurse: true, Force: true}
			if _, found, err := m.DeleteState(t.Context(), root, opts); !found || !errors.Is(err, s.refusal) {
				t.Fatal("owner error lost", found, err)
			}
			for id, dir := range dirs {
				issue171KeepFenceBytes(t, f.opts.StateFS, dir)
				if _, ok, err := s.GetState(t.Context(), id); !ok || err != nil {
					t.Fatal("missing metadata", id, err)
				}
			}
			s.cut = ""
			result, found, err := m.DeleteState(t.Context(), root, opts)
			if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
				t.Fatal("control failed", result, err)
			}
			for id, dir := range dirs {
				if _, ok, err := s.GetState(t.Context(), id); ok || err != nil {
					t.Fatal("metadata remains", id, err)
				}
				if _, err := os.Stat(dir); !os.IsNotExist(err) {
					t.Fatal("directory remains", err)
				}
			}
		})
	}
}
