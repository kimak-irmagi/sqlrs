package deletion_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
	storeSQLite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

type issue171RemainingFence struct {
	opts     deletion.Options
	identity managedidentity.IdentityBinding
	image    string
}

// These are real pre-copy assignments and guarded deletion operations. The
// controlled state bytes support deletion assertions, not a native SQL claim.
// Requirements: issue171 delivery plan section 4A, A05/DF01/DF03/DF04/LC16.
func TestIssue171A05StateDeletionFenceRemaining(t *testing.T) {
	t.Run("two-owners", func(t *testing.T) {
		f := newIssue171RemainingFence(t)
		source := strings.Repeat("a", 64)
		dir := f.state(t, source, "")
		owners := []instanceaccess.Operation{f.assign(t, "issue171-owner-one", source), f.assign(t, "issue171-owner-two", source)}
		manager, err := deletion.NewManager(f.opts)
		mustIssue171Fence(t, err)
		result, found, err := manager.DeleteState(t.Context(), source, deletion.DeleteOptions{Force: true})
		if err != nil || !found || result.Outcome != deletion.OutcomeBlocked {
			t.Fatal("two independent owners not protected", err, result)
		}
		for i, owner := range owners {
			if _, err := os.Stat(owner.Target); !os.IsNotExist(err) {
				t.Fatal("pre-copy fixture unexpectedly materialized", err)
			}
			mustIssue171Fence(t, f.opts.Access.RetireOperation(t.Context(), owner))
			result, found, err = manager.DeleteState(t.Context(), source, deletion.DeleteOptions{Force: true})
			want := deletion.OutcomeBlocked
			if i == 1 {
				want = deletion.OutcomeDeleted
			}
			if err != nil || !found || result.Outcome != want {
				t.Fatal("ending one owner changed another lifetime", i, err, result)
			}
			if i == 0 {
				issue171KeepFenceBytes(t, f.opts.StateFS, dir)
			}
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatal("released state bytes remain", err)
		}
	})
	for _, variant := range []string{"pin-added", "pinned-descendant"} {
		t.Run(variant, func(t *testing.T) {
			f := newIssue171RemainingFence(t)
			parent, child := strings.Repeat("a", 64), strings.Repeat("b", 64)
			dirs := []string{f.state(t, parent, ""), f.state(t, child, parent)}
			beforeParent, _, err := f.opts.Store.GetState(t.Context(), parent)
			mustIssue171Fence(t, err)
			beforeChild, _, err := f.opts.Store.GetState(t.Context(), child)
			mustIssue171Fence(t, err)
			admitted := false
			var original instanceaccess.Operation
			admit := func() { original = f.assign(t, "issue171-child-owner", child); admitted = true }
			if variant == "pinned-descendant" {
				admit()
			} else {
				guard := f.opts.StateDeletionFence
				f.opts.StateDeletionFence = func(ctx context.Context, id string, remove func() error) (bool, error) {
					if id == child && remove != nil && !admitted {
						admit()
					}
					return guard(ctx, id, remove)
				}
			}
			manager, err := deletion.NewManager(f.opts)
			mustIssue171Fence(t, err)
			result, found, err := manager.DeleteState(t.Context(), parent, deletion.DeleteOptions{Recurse: true, Force: true})
			if err != nil || !found || !admitted || result.Outcome != deletion.OutcomeBlocked || result.Root.Blocked != deletion.BlockBlockedDescendant || len(result.Root.Children) != 1 || result.Root.Children[0].ID != child || result.Root.Children[0].Blocked != deletion.BlockActiveTasks {
				t.Fatal("recursive deletion bypassed independently owned descendant", err, result)
			}
			for _, dir := range dirs {
				issue171KeepFenceBytes(t, f.opts.StateFS, dir)
			}
			afterParent, found, err := f.opts.Store.GetState(t.Context(), parent)
			if err != nil || !found || !reflect.DeepEqual(beforeParent, afterParent) {
				t.Fatal("blocked parent metadata changed", err)
			}
			afterChild, found, err := f.opts.Store.GetState(t.Context(), child)
			if err != nil || !found || !reflect.DeepEqual(beforeChild, afterChild) {
				t.Fatal("blocked child metadata changed", err)
			}
			if repeated := f.assign(t, "issue171-child-owner", child); !reflect.DeepEqual(repeated, original) {
				t.Fatal("refused deletion changed exact source owner")
			}
		})
	}
	t.Run("unmanaged-control", func(t *testing.T) {
		root := t.TempDir()
		db, err := sql.Open("sqlite", filepath.Join(root, "standalone.db"))
		mustIssue171Fence(t, err)
		t.Cleanup(func() { _ = db.Close() })
		st, err := storeSQLite.New(db)
		mustIssue171Fence(t, err)
		f := issue171RemainingFence{opts: deletion.Options{Store: st, StateFS: statefs.NewManager(statefs.Options{Backend: "copy", StateStoreRoot: root}), StateStoreRoot: root}, image: "postgres:17"}
		source := strings.Repeat("a", 64)
		dir := f.state(t, source, "")
		manager, err := deletion.NewManager(f.opts)
		mustIssue171Fence(t, err)
		result, found, err := manager.DeleteState(t.Context(), source, deletion.DeleteOptions{})
		if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
			t.Fatal("standalone compatibility lost", err, result)
		}
		if _, found, err := st.GetState(t.Context(), source); err != nil || found {
			t.Fatal("standalone state metadata remains", err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatal("standalone bytes remain", err)
		}
	})
}

func newIssue171RemainingFence(t *testing.T) issue171RemainingFence {
	t.Helper()
	// Resolve the macOS temporary directory alias before opening the managed store.
	root, err := filepath.EvalSymlinks(t.TempDir())
	mustIssue171Fence(t, err)
	db, err := sql.Open("sqlite", filepath.Join(root, "catalog.db"))
	mustIssue171Fence(t, err)
	t.Cleanup(func() { _ = db.Close() })
	format, err := managedstore.Initialize(t.Context(), db, func(context.Context) error { return nil })
	mustIssue171Fence(t, err)
	st, err := storeSQLite.New(db)
	mustIssue171Fence(t, err)
	q, err := queue.New(db)
	mustIssue171Fence(t, err)
	secrets, err := instanceaccess.OpenSecrets(filepath.Join(root, "secrets"))
	mustIssue171Fence(t, err)
	t.Cleanup(func() { _ = secrets.Close() })
	access, err := instanceaccess.NewServiceWithPublicationPins(db, secrets, format.DomainRef, q)
	mustIssue171Fence(t, err)
	identities, err := managedidentity.NewService(st)
	mustIssue171Fence(t, err)
	identity, err := managedidentity.NewOwner(identities, format.DomainRef, strings.Repeat("d", 64))
	mustIssue171Fence(t, err)
	selected, err := identity.ResolveBase(t.Context(), "sha256:"+strings.Repeat("c", 64))
	mustIssue171Fence(t, err)
	fs := statefs.NewManager(statefs.Options{Backend: "copy", StateStoreRoot: root})
	rt := &issue171UnusedRuntime{}
	owner, err := prepare.NewPrepareService(prepare.Options{Identity: identity, Access: access, Store: st, Queue: q, Runtime: rt, DBMS: dbms.NewPostgres(rt), StateFS: fs, StateStoreRoot: root})
	mustIssue171Fence(t, err)
	return issue171RemainingFence{opts: deletion.Options{Store: st, Access: access, Runtime: rt, StateFS: fs, StateStoreRoot: root, StateDeletionFence: owner.GuardStateDeletion}, identity: selected.IdentityBinding, image: "postgres@sha256:" + strings.Repeat("c", 64)}
}

func (f issue171RemainingFence) assign(t *testing.T, ref, source string) instanceaccess.Operation {
	t.Helper()
	op, err := f.opts.Access.Assign(t.Context(), ref, filepath.Join(f.opts.StateStoreRoot, "jobs", "issue171-remaining", ref), source, f.identity)
	mustIssue171Fence(t, err)
	return op
}

func (f issue171RemainingFence) state(t *testing.T, id, parent string) string {
	t.Helper()
	var parentID *string
	if parent != "" {
		parentID = &parent
	}
	mustIssue171Fence(t, f.opts.Store.CreateState(t.Context(), store.StateCreate{StateID: id, StateFingerprint: id, ParentStateID: parentID, ImageID: f.image, PrepareKind: "psql", LineageRef: f.identity.LineageRef, IdentityDigest: f.identity.IdentityDigest, CreatedAt: "2026-12-15T00:00:00Z"}))
	dir, err := f.opts.StateFS.StateDir(f.opts.StateStoreRoot, f.image, id)
	mustIssue171Fence(t, err)
	mustIssue171Fence(t, os.MkdirAll(dir, 0700))
	mustIssue171Fence(t, os.WriteFile(filepath.Join(dir, "keep"), []byte("protected state"), 0600))
	mustIssue171Fence(t, os.WriteFile(statefs.PublishedMarkerPath(dir, f.opts.StateFS.Kind()), []byte("ok"), 0600))
	return dir
}

func issue171KeepFenceBytes(t *testing.T, fs statefs.StateFS, dir string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "keep"))
	if err != nil || string(data) != "protected state" {
		t.Fatal("refused deletion changed independent bytes", err)
	}
	mustIssue171Fence(t, statefs.VerifyPublishedMarker(dir, fs.Kind()))
}
