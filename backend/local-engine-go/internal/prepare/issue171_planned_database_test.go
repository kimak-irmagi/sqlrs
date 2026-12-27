package prepare

import (
	"context"
	"errors"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// B06 only needs absence. The ordinary workflow fixture does not index DBs
// by planned name, so it can prove absence only with an empty inventory.
func (r *issue174WorkflowRuntime) InspectNamedDatabaseContainer(ctx context.Context, name string) (engineRuntime.ContainerInspection, bool, error) {
	if name == "" || len(r.databases) != 0 {
		return engineRuntime.ContainerInspection{}, false, errors.New("cannot establish planned database absence")
	}
	return engineRuntime.ContainerInspection{}, false, ctx.Err()
}
