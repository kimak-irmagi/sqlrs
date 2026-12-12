package prepare

import (
	"os"
	"path/filepath"
)

// prepareContainerLiquibaseInputs binds the approved search selection and
// projects one coherent source view before immutable admission. The logical cwd
// remains independent of selected roots; see the search-path amendment §4.
func prepareContainerLiquibaseInputs(req Request) (preparedRequest, error) {
	cwd := req.WorkDir
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			return preparedRequest{}, err
		}
	}
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return preparedRequest{}, err
	}
	p, err := prepareLiquibaseArgs(req.LiquibaseArgs, abs, false, true)
	if err != nil {
		return preparedRequest{}, err
	}
	// Keep the lexical base for checking saved declarations against captured
	// defaults. Recovery must never obtain it from the process cwd.
	req.WorkDir = abs
	return preparedRequest{
		request: req, normalizedArgs: p.normalizedArgs, argsNormalized: p.argsNormalized,
		liquibaseMounts: p.mounts, liquibaseWorkDir: abs,
		liquibaseContainerWorkDir: p.containerWorkDir, liquibaseSearchBinding: p.searchBinding,
	}, nil
}
