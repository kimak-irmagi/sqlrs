package prepare

import (
	"database/sql"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	storesqlite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// Reconstruct the deployment unit; no process-local working/projection handle
// is copied. Runtime/access capabilities observe the same retained resources.
func issue171ReopenPrepare(t *testing.T, prior *PrepareService, file string) (*PrepareService, *sql.DB) {
	t.Helper()
	peer, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = peer.Close() })
	q, err := queue.New(peer)
	if err != nil {
		t.Fatal(err)
	}
	st, err := storesqlite.New(peer)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewPrepareService(Options{Identity: prior.identity, Access: prior.access, ManagedAccess: prior.managedAccess, Store: st, Queue: q, Runtime: prior.runtime, StateFS: prior.statefs, ValidateStore: prior.validateStore, DBMS: prior.dbms, StateStoreRoot: prior.stateStoreRoot, Config: prior.config, ContainerLiquibase: prior.containerLiquibase, Now: prior.now})
	if err != nil {
		t.Fatal(err)
	}
	return m, peer
}
