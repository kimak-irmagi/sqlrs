package app

import (
	aliaspkg "github.com/sqlrs/cli/internal/alias"
	"github.com/sqlrs/cli/internal/inputset"
	"github.com/sqlrs/cli/internal/refctx"
)

// loadPrepareAlias loads the definition and applies invocation parameters.
// On success the caller owns the ref context until the prepare stage is done.
// On failure this function releases it according to the --ref-keep-worktree setting.
// The cleanup contract is defined in docs/architecture/ref-flow.md.
func loadPrepareAlias(workspaceRoot, cwd, aliasRef, gitRef, refMode string, keepWorktree bool, vars []string, parameters []prepareParam) (alias aliaspkg.Definition, aliasPath string, ref *refctx.Context, err error) {
	opts := aliaspkg.ResolveOptions{
		WorkspaceRoot: workspaceRoot,
		CWD:           cwd,
		Ref:           aliasRef,
		Class:         aliaspkg.ClassPrepare,
	}
	var fs inputset.FileSystem = inputset.OSFileSystem{}
	if gitRef != "" {
		ctx, resolveErr := refctx.Resolve(workspaceRoot, cwd, gitRef, refMode, keepWorktree)
		if resolveErr != nil {
			return aliaspkg.Definition{}, "", nil, resolveErr
		}
		defer func() {
			if err != nil {
				err = combineBindingCleanupError(err, ctx.Cleanup())
			}
		}()
		ref = &ctx
		opts.WorkspaceRoot = ctx.WorkspaceRoot
		opts.CWD = ctx.BaseDir
		fs = ctx.FileSystem
	}

	target, err := aliaspkg.ResolveTargetWithFS(opts, fs)
	if err != nil {
		return aliaspkg.Definition{}, "", nil, wrapAliasResolveError(aliaspkg.ClassPrepare, err)
	}
	alias, err = aliaspkg.LoadTargetWithFS(target, fs)
	if err != nil {
		return aliaspkg.Definition{}, "", nil, wrapAliasLoadError(err)
	}
	vars, err = appendAliasParams(alias, vars, parameters)
	if err != nil {
		return aliaspkg.Definition{}, "", nil, err
	}
	alias.Args = aliasPrepareArgs(alias, target.Path, cwd, vars)
	return alias, target.Path, ref, nil
}
