package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/prepare"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// A08 passes through the actual run(), managed initialization and real service
// factories. Only the final factory return stops server startup after observing
// the real manager. Assign is a genuine pre-copy source owner; this test does
// not claim native SQL, cache-publication or successful container allocation.
// Requirements: issue171 delivery plan section 4A, DF07.
func TestIssue171A08ManagedDeletionWiring(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SQLRS_STATE_STORE", root)
	t.Setenv("SQLRS_STATE_DB", filepath.Join(root, "state.db"))
	previousPrepare, previousDeletion := newPrepareServiceFn, newDeletionManagerFn
	t.Cleanup(func() { newPrepareServiceFn = previousPrepare; newDeletionManagerFn = previousDeletion })
	var prepared prepare.Options
	newPrepareServiceFn = func(opts prepare.Options) (*prepare.PrepareService, error) {
		prepared = opts
		return previousPrepare(opts)
	}
	source := strings.Repeat("a", 64)
	image := "postgres@sha256:" + strings.Repeat("c", 64)
	stop := errors.New("issue171 wiring observation complete")
	var original instanceaccess.Operation
	calls := 0
	newDeletionManagerFn = func(opts deletion.Options) (*deletion.Manager, error) {
		calls++
		if opts.Access == nil || opts.Store == nil || opts.StateDeletionFence == nil {
			t.Fatal("real managed construction omitted deletion authority")
		}
		identity, err := prepared.Identity.ResolveBase(t.Context(), "sha256:"+strings.Repeat("c", 64))
		if err != nil {
			t.Fatal(err)
		}
		if calls == 1 {
			if err := opts.Store.CreateState(t.Context(), store.StateCreate{StateID: source, StateFingerprint: source, ImageID: image, PrepareKind: "psql", LineageRef: identity.LineageRef, IdentityDigest: identity.IdentityDigest, CreatedAt: "2026-12-15T00:00:00Z"}); err != nil {
				t.Fatal(err)
			}
		}
		op, err := opts.Access.Assign(t.Context(), "issue171-startup-source-owner", filepath.Join(root, "jobs", "issue171-wiring", "owned-copy"), source, identity.IdentityBinding)
		if err != nil || op.Stage != "assigned" {
			t.Fatal("real pending-copy owner unavailable", err)
		}
		if calls == 1 {
			original = op
		} else if !reflect.DeepEqual(op, original) {
			t.Fatal("reopen changed durable source owner")
		}
		entered := false
		blocked, err := opts.StateDeletionFence(t.Context(), source, func() error { entered = true; return nil })
		if err != nil || !blocked || entered {
			t.Fatal("injected capability did not retain the real source owner", blocked, entered, err)
		}
		dir, err := opts.StateFS.StateDir(root, image, source)
		if err != nil {
			t.Fatal(err)
		}
		payload := filepath.Join(dir, "source-payload")
		if calls == 1 {
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(payload, []byte("preserve source bytes"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(statefs.PublishedMarkerPath(dir, opts.StateFS.Kind()), []byte("ok"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		manager, err := previousDeletion(opts)
		if err != nil {
			t.Fatal(err)
		}
		result, found, err := manager.DeleteState(t.Context(), source, deletion.DeleteOptions{Recurse: true, Force: true})
		if err != nil || !found || result.Outcome != deletion.OutcomeBlocked || result.Root.Blocked != deletion.BlockActiveTasks {
			t.Fatal("engine deletion bypassed actual source owner", err, result)
		}
		missing := opts
		missing.StateDeletionFence = nil
		// Use a second, genuinely unowned state. Otherwise the independent
		// source pin correctly refuses before the missing capability is reached.
		unowned := strings.Repeat("b", 64)
		unownedDir, err := opts.StateFS.StateDir(root, image, unowned)
		if err != nil {
			t.Fatal(err)
		}
		if calls == 1 {
			if err := opts.Store.CreateState(t.Context(), store.StateCreate{StateID: unowned, StateFingerprint: unowned, ImageID: image, PrepareKind: "psql", LineageRef: identity.LineageRef, IdentityDigest: identity.IdentityDigest, CreatedAt: "2026-12-15T00:00:00Z"}); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(unownedDir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(statefs.PublishedMarkerPath(unownedDir, opts.StateFS.Kind()), []byte("ok"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		unsafeManager, err := previousDeletion(missing)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := unsafeManager.DeleteState(t.Context(), unowned, deletion.DeleteOptions{Force: true}); err == nil {
			t.Fatal("missing managed callback granted removal")
		}
		if err := statefs.VerifyPublishedMarker(unownedDir, opts.StateFS.Kind()); err != nil {
			t.Fatal("missing capability changed unowned state readiness", err)
		}
		data, err := os.ReadFile(payload)
		if err != nil || string(data) != "preserve source bytes" {
			t.Fatal("construction/refusal changed source bytes", err)
		}
		if err := statefs.VerifyPublishedMarker(dir, opts.StateFS.Kind()); err != nil {
			t.Fatal(err)
		}
		return nil, stop
	}
	for reopen := 0; reopen < 3; reopen++ {
		statePath := filepath.Join(root, "engine.json")
		code, err := run([]string{"--listen=127.0.0.1:0", "--write-engine-json=" + statePath})
		if code != 1 || err == nil || !strings.Contains(err.Error(), stop.Error()) || calls != reopen+1 {
			t.Fatal("did not reach real deletion construction", code, err, calls)
		}
		if _, err := os.Stat(statePath); !os.IsNotExist(err) {
			t.Fatal("stopped startup retained advertised endpoint", err)
		}
	}
}
