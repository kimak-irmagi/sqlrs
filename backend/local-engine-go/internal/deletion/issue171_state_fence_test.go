package deletion_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/deletion"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/managedstore"
	"github.com/sqlrs/engine-local/internal/prepare"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
	storeSQLite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// A05 uses a real coordinated catalog, service and prepare-owned descriptor
// callback. Runtime is unused: these state-only histories contain no instance
// retirement. No native-resource success is claimed.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func TestIssue171A05StateDeletionFence(t *testing.T) {
	for _, variant := range []string{"leaf", "force", "recursive", "dry-run", "child-added", "instance-added", "missing-managed-fence", "read-error", "cancelled-waiter", "instance-retirement-outside-fence"} {
		t.Run(variant, func(t *testing.T) {
			ctx := t.Context()
			// Resolve the macOS temporary directory alias before opening the managed store.
			root, err := filepath.EvalSymlinks(t.TempDir())
			mustIssue171Fence(t, err)
			db, err := sql.Open("sqlite", filepath.Join(root, "catalog.db"))
			mustIssue171Fence(t, err)
			t.Cleanup(func() { db.Close() })
			format, err := managedstore.Initialize(ctx, db, func(context.Context) error { return nil })
			mustIssue171Fence(t, err)
			st, err := storeSQLite.New(db)
			mustIssue171Fence(t, err)
			queueDB, err := sql.Open("sqlite", filepath.Join(root, "catalog.db"))
			mustIssue171Fence(t, err)
			t.Cleanup(func() { queueDB.Close() })
			q, err := queue.New(queueDB)
			mustIssue171Fence(t, err)
			secrets, err := instanceaccess.OpenSecrets(filepath.Join(root, "secrets"))
			mustIssue171Fence(t, err)
			t.Cleanup(func() { secrets.Close() })
			access, err := instanceaccess.NewServiceWithPublicationPins(db, secrets, format.DomainRef, q)
			mustIssue171Fence(t, err)
			identities, err := managedidentity.NewService(st)
			mustIssue171Fence(t, err)
			identityOwner, err := managedidentity.NewOwner(identities, format.DomainRef, strings.Repeat("d", 64))
			mustIssue171Fence(t, err)
			selected, err := identityOwner.ResolveBase(ctx, "sha256:"+strings.Repeat("c", 64))
			mustIssue171Fence(t, err)
			fs := statefs.NewManager(statefs.Options{Backend: "copy", StateStoreRoot: root})
			rt := &issue171UnusedRuntime{}
			service, err := prepare.NewPrepareService(prepare.Options{Identity: identityOwner, Store: st, Queue: q, Access: access, Runtime: rt, StateFS: fs, DBMS: dbms.NewPostgres(rt), StateStoreRoot: root})
			mustIssue171Fence(t, err)
			owner, ok := any(service).(interface {
				GuardStateDeletion(context.Context, string, func() error) (bool, error)
			})
			if !ok {
				t.Fatal("approved prepare-owned deletion fence is absent")
			}
			id := strings.Repeat("a", 64)
			image := "postgres@sha256:" + strings.Repeat("c", 64)
			mustIssue171Fence(t, st.CreateState(ctx, store.StateCreate{StateID: id, StateFingerprint: id, ImageID: image, PrepareKind: "psql", LineageRef: selected.LineageRef, IdentityDigest: selected.IdentityDigest, CreatedAt: "2026-12-14T00:00:00Z"}))
			dir, err := fs.StateDir(root, image, id)
			mustIssue171Fence(t, err)
			mustIssue171Fence(t, os.MkdirAll(dir, 0700))
			mustIssue171Fence(t, os.WriteFile(statefs.PublishedMarkerPath(dir, fs.Kind()), []byte("ok"), 0600))
			payload := filepath.Join(dir, "keep")
			mustIssue171Fence(t, os.WriteFile(payload, []byte("published payload"), 0600))
			opts := deletion.Options{Store: st, Access: access, StateFS: fs, StateStoreRoot: root}
			finalCalls := 0
			var waitingCtx *issue171FenceWaitContext
			if variant != "missing-managed-fence" {
				callback := func(ctx context.Context, state string, remove func() error) (bool, error) {
					if state != id {
						t.Fatal("wrong fenced state", state)
					}
					if remove != nil {
						finalCalls++
						if variant == "read-error" {
							mustIssue171Fence(t, queueDB.Close())
						}
						// Actual competing publication commits after projection and before the
						// deletion descriptor is acquired. Final in-fence reference reads win.
						if variant == "child-added" {
							child := strings.Repeat("b", 64)
							mustIssue171Fence(t, st.CreateState(ctx, store.StateCreate{StateID: child, StateFingerprint: child, ParentStateID: &id, ImageID: image, PrepareKind: "psql", LineageRef: selected.LineageRef, IdentityDigest: selected.IdentityDigest, CreatedAt: "2026-12-14T00:00:00Z"}))
						}
						if variant == "instance-added" {
							mustIssue171Fence(t, st.CreateInstance(ctx, store.InstanceCreate{InstanceID: "late-instance", StateID: id, ImageID: image, CreatedAt: "2026-12-14T00:00:00Z"}))
						}
					}
					if waitingCtx != nil {
						waitingCtx.armed.Store(true)
					}
					return owner.GuardStateDeletion(ctx, state, remove)
				}
				field := reflect.ValueOf(&opts).Elem().FieldByName("StateDeletionFence")
				if !field.IsValid() || field.Type() != reflect.TypeOf(callback) {
					t.Fatal("deletion manager cannot receive the exact fence capability")
				}
				field.Set(reflect.ValueOf(callback))
			}
			stopped := 0
			if variant == "instance-retirement-outside-fence" {
				binding := managedidentity.RuntimeBinding{IdentityBinding: selected.IdentityBinding, RuntimeRef: strings.Repeat("e", 64), PhysicalIdentity: "fence-physical"}
				mustIssue171Fence(t, st.CreateInstance(ctx, store.InstanceCreate{InstanceID: "ordinary-instance", StateID: id, ImageID: image, CreatedAt: "2026-12-14T00:00:00Z", RuntimeID: &binding.RuntimeRef}))
				mustIssue171Fence(t, access.Activate(ctx, "ordinary-instance", binding, func(instanceaccess.Secret) error { return nil }, func() error { return nil }))
				rt.stop = func(ctx context.Context, b managedidentity.RuntimeBinding) error {
					stopped++
					if b != binding {
						t.Fatal("retirement changed runtime ownership")
					}
					blocked, err := owner.GuardStateDeletion(ctx, id, nil)
					if err != nil || blocked {
						t.Fatal("retirement could not independently acquire eviction descriptor", blocked, err)
					}
					return nil
				}
				opts.Runtime = rt
			}
			manager, err := deletion.NewManager(opts)
			mustIssue171Fence(t, err)
			var release chan struct{}
			var holderDone chan error
			var waiter *issue171FenceWaitContext
			var cancel context.CancelFunc
			if variant == "cancelled-waiter" {
				release = make(chan struct{})
				entered := make(chan struct{})
				holderDone = make(chan error, 1)
				go func() {
					_, err := owner.GuardStateDeletion(ctx, id, func() error { close(entered); <-release; return nil })
					holderDone <- err
				}()
				<-entered
				waitCtx, cancelWait := context.WithCancel(ctx)
				cancel = cancelWait
				waiter = &issue171FenceWaitContext{Context: waitCtx, reached: make(chan struct{})}
				waitingCtx = waiter
				go func() { <-waiter.reached; cancelWait() }()
				ctx = waiter
			}
			result, found, err := manager.DeleteState(ctx, id, deletion.DeleteOptions{Recurse: variant == "recursive" || variant == "instance-retirement-outside-fence", Force: variant == "force", DryRun: variant == "dry-run"})
			if release != nil {
				close(release)
				mustIssue171Fence(t, <-holderDone)
				cancel()
			}
			if variant == "instance-retirement-outside-fence" && stopped != 1 {
				t.Fatal("runtime retirement was not observed", stopped)
			}
			if !found {
				t.Fatal("real state not found")
			}
			blocked := variant == "child-added" || variant == "instance-added"
			remains := blocked || variant == "dry-run" || variant == "missing-managed-fence" || variant == "read-error" || variant == "cancelled-waiter"
			if variant == "cancelled-waiter" {
				if !errors.Is(err, context.Canceled) {
					t.Fatal("cancelled waiter authorized removal", err)
				}
			} else if variant == "missing-managed-fence" || variant == "read-error" {
				if err == nil {
					t.Fatal("missing managed fence silently authorized removal")
				}
			} else {
				mustIssue171Fence(t, err)
				expected := deletion.OutcomeDeleted
				if blocked {
					expected = deletion.OutcomeBlocked
				}
				if variant == "dry-run" {
					expected = deletion.OutcomeWouldDelete
				}
				if result.Outcome != expected {
					t.Fatal("wrong deletion result", result)
				}
				if blocked && result.Root.Blocked != deletion.BlockHasDescendants {
					t.Fatal("late reference lost public blocked reason", result)
				}
			}
			if variant == "dry-run" && finalCalls != 0 {
				t.Fatal("dry run received destructive callback")
			}
			if variant != "dry-run" && variant != "missing-managed-fence" && variant != "cancelled-waiter" && finalCalls != 1 {
				t.Fatal("final reference check not fenced", finalCalls)
			}
			peer, err := sql.Open("sqlite", filepath.Join(root, "catalog.db"))
			mustIssue171Fence(t, err)
			defer peer.Close()
			var count int
			mustIssue171Fence(t, peer.QueryRowContext(t.Context(), "SELECT count(*) FROM states WHERE state_id=?", id).Scan(&count))
			if (count == 1) != remains {
				t.Fatal("peer metadata differs", count, remains)
			}
			if remains {
				data, err := os.ReadFile(payload)
				if err != nil || string(data) != "published payload" {
					t.Fatal("refusal/dry run changed bytes", err)
				}
				mustIssue171Fence(t, statefs.VerifyPublishedMarker(dir, fs.Kind()))
			} else if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Fatal("deleted bytes remain", err)
			}
		})
	}
}

type issue171UnusedRuntime struct {
	engineRuntime.Runtime
	stop func(context.Context, managedidentity.RuntimeBinding) error
}

func (r *issue171UnusedRuntime) StopManaged(ctx context.Context, b managedidentity.RuntimeBinding) error {
	return r.stop(ctx, b)
}

// Done records actual cancellable lock contention, with no sleep-based readiness.
type issue171FenceWaitContext struct {
	context.Context
	reached chan struct{}
	once    sync.Once
	armed   atomic.Bool
}

func (c *issue171FenceWaitContext) Done() <-chan struct{} {
	if c.armed.Load() {
		c.once.Do(func() { close(c.reached) })
	}
	return c.Context.Done()
}

func mustIssue171Fence(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
