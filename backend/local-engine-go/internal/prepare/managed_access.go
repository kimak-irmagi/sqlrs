package prepare

import (
	"context"

	"github.com/sqlrs/engine-local/internal/dbms"
)

// ManagedAccess owns the native credential boundary consumed by prepare.
// Connections and passwords are ephemeral; implementations must not persist or
// expose them in diagnostics. A returned proof is bound to one exact runtime,
// not reusable publication authority. See issue173-completion-program-2026-12-07.md.
type ManagedAccess interface {
	Verify(context.Context, dbms.ManagedConnection) (dbms.ManagedAccessProof, error)
	EnsurePassword(context.Context, dbms.ManagedConnection, string) error
}

// nativeManagedAccess preserves the existing PostgreSQL authentication and
// activation contracts. Ordinary construction always selects this adapter.
// Consumer doubles do not replace its separate native acceptance evidence.
type nativeManagedAccess struct{}

func (nativeManagedAccess) Verify(ctx context.Context, connection dbms.ManagedConnection) (dbms.ManagedAccessProof, error) {
	return dbms.VerifyManagedAccess(ctx, connection)
}

func (nativeManagedAccess) EnsurePassword(ctx context.Context, connection dbms.ManagedConnection, password string) error {
	return dbms.EnsureManagedPassword(ctx, connection, password)
}
