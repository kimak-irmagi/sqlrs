package prepare

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	"github.com/sqlrs/engine-local/internal/instanceaccess"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// D01 in issue174-coverage-program-2026-11-18.md: explicit consumer evidence
// is distinct from the native adapter's PostgreSQL authentication proof.
type issue174AccessObserver struct {
	verify func(context.Context, dbms.ManagedConnection) (dbms.ManagedAccessProof, error)
	ensure func(context.Context, dbms.ManagedConnection, string) error
}

func (a *issue174AccessObserver) Verify(ctx context.Context, c dbms.ManagedConnection) (dbms.ManagedAccessProof, error) {
	return a.verify(ctx, c)
}

func (a *issue174AccessObserver) EnsurePassword(ctx context.Context, c dbms.ManagedConnection, password string) error {
	return a.ensure(ctx, c, password)
}

func TestIssue174ManagedAccessConstruction(t *testing.T) {
	base := newManager(t, &fakeStore{})
	if _, ok := base.managedAccess.(nativeManagedAccess); !ok {
		t.Fatal("ordinary construction did not select native access")
	}
	observer := &issue174AccessObserver{}
	opts := Options{Store: base.store, Queue: base.queue, Runtime: base.runtime, StateFS: base.statefs,
		DBMS: base.dbms, StateStoreRoot: base.stateStoreRoot, ManagedAccess: observer}
	m, err := NewPrepareService(opts)
	if err != nil || m.managedAccess != observer {
		t.Fatal("explicit dependency not retained", err)
	}
	// Options are a construction value; later caller mutation cannot replace
	// the service's owned dependency.
	opts.ManagedAccess = nil
	if m.managedAccess != observer {
		t.Fatal("caller changed the service dependency after construction")
	}
}

func TestIssue174ManagedAccessVerification(t *testing.T) {
	for _, variant := range []string{"valid", "refused", "wrong-binding", "cancelled", "missing-secret"} {
		t.Run(variant, func(t *testing.T) {
			m, p, _, _, _ := managedExecutionFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if variant != "missing-secret" {
				if _, _, err := m.access.Bootstrap(ctx, p.managed.IdentityBinding, true); err != nil {
					t.Fatal(err)
				}
			}
			op, err := m.access.Assign(ctx, "d01-operation", filepath.Join(m.stateStoreRoot, "jobs", "d01", "operation"), p.managed.Key, p.managed.IdentityBinding)
			if err != nil {
				t.Fatal(err)
			}
			rt := &jobRuntime{operation: op, instance: engineRuntime.Instance{ID: "d01-runtime", Host: "127.0.0.1", Port: 5432}}
			rt.instance.Binding.IdentityBinding = p.managed.IdentityBinding
			rt.instance.Binding.RuntimeRef = rt.instance.ID
			rt.instance.Binding.PhysicalIdentity = op.PhysicalIdentity
			if err := m.access.Attach(ctx, op, rt.instance.Binding); err != nil {
				t.Fatal(err)
			}
			var want dbms.ManagedConnection
			if variant != "missing-secret" {
				want, err = m.managedConnection(ctx, rt)
				if err != nil {
					t.Fatal(err)
				}
			}
			denied := errors.New("private native boundary refusal")
			calls := 0
			m.managedAccess = &issue174AccessObserver{verify: func(child context.Context, got dbms.ManagedConnection) (dbms.ManagedAccessProof, error) {
				calls++
				if child != ctx || got != want || len(got.Password) != 64 {
					t.Fatal("native consumer lost exact context/ephemeral connection")
				}
				proof := dbms.ManagedAccessProof{Binding: got.Binding}
				switch variant {
				case "refused":
					return proof, denied
				case "wrong-binding":
					proof.Binding.RuntimeRef = "foreign"
				case "cancelled":
					cancel()
					return proof, ctx.Err()
				}
				return proof, nil
			}}
			err = m.verifyManagedRuntime(ctx, rt)
			if variant == "missing-secret" {
				if err == nil || calls != 0 {
					t.Fatal("missing bootstrap reached the native boundary", err, calls)
				}
				return
			}
			if calls != 1 {
				t.Fatal("native verification retried", calls)
			}
			switch variant {
			case "valid":
				if err != nil {
					t.Fatal(err)
				}
			case "refused":
				if !errors.Is(err, denied) {
					t.Fatal("original cause lost", err)
				}
			case "wrong-binding":
				if !errors.Is(err, instanceaccess.ErrConflict) {
					t.Fatal("foreign proof accepted", err)
				}
			case "cancelled":
				if !errors.Is(err, context.Canceled) {
					t.Fatal("cancellation lost", err)
				}
			}
		})
	}
}

// Native forwarding is checked without opening a network connection: invalid
// inputs and cancelled contexts must preserve the real implementation's errors.
// Successful SCRAM/password changes belong to the managedintegration suite.
func TestIssue174ManagedAccessNativeDefault(t *testing.T) {
	adapter := nativeManagedAccess{}
	for _, cancelled := range []bool{false, true} {
		ctx, cancel := context.WithCancel(t.Context())
		if cancelled {
			cancel()
		}
		want := dbms.ErrManagedAccessUnavailable
		if cancelled {
			want = context.Canceled
		}
		proof, err := adapter.Verify(ctx, dbms.ManagedConnection{})
		if !errors.Is(err, want) || proof != (dbms.ManagedAccessProof{}) {
			t.Fatal("native default changed verification contract", err)
		}
		if err := adapter.EnsurePassword(ctx, dbms.ManagedConnection{}, strings.Repeat("f", 64)); !errors.Is(err, want) {
			t.Fatal("native default changed activation contract", err)
		}
		cancel()
	}
}
