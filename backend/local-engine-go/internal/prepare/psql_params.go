package prepare

import (
	"strings"

	"github.com/sqlrs/engine-local/internal/params"
)

// psqlSpecialVars lists the psql variables that control psql itself. They are
// never declared as parameters; when supplied they are accepted as implicit
// string parameters (for example AUTOCOMMIT changes whether
// a script commits). ON_ERROR_STOP is excluded: sqlrs enforces it to 1.
var psqlSpecialVars = map[string]struct{}{
	"AUTOCOMMIT": {}, "COMP_KEYWORD_CASE": {}, "DBNAME": {}, "ECHO": {}, "ECHO_HIDDEN": {},
	"ENCODING": {}, "ERROR": {}, "FETCH_COUNT": {}, "HIDE_TABLEAM": {}, "HIDE_TOAST_COMPRESSION": {},
	"HISTCONTROL": {}, "HISTFILE": {}, "HISTSIZE": {}, "HOST": {}, "IGNOREEOF": {},
	"LASTOID": {}, "LAST_ERROR_MESSAGE": {}, "LAST_ERROR_SQLSTATE": {}, "ON_ERROR_ROLLBACK": {},
	"PORT": {}, "PROMPT1": {}, "PROMPT2": {}, "PROMPT3": {}, "QUIET": {}, "ROW_COUNT": {},
	"SERVER_VERSION_NAME": {}, "SERVER_VERSION_NUM": {}, "SHELL_ERROR": {}, "SHELL_EXIT_CODE": {},
	"SHOW_ALL_RESULTS": {}, "SHOW_CONTEXT": {}, "SINGLELINE": {}, "SINGLESTEP": {}, "SQLSTATE": {},
	"USER": {}, "VERBOSITY": {}, "VERSION": {}, "VERSION_NAME": {}, "VERSION_NUM": {},
}

// isPsqlSpecialVar reports whether name is a psql special variable that may be
// supplied but not declared.
func isPsqlSpecialVar(name string) bool {
	_, ok := psqlSpecialVars[name]
	return ok
}

// psqlParams is the result of binding parameters for a psql request.
type psqlParams struct {
	// args are the psql arguments to execute: all variable assignments in
	// canonical form first (psql applies -v globally), then the other arguments.
	args []string
	// digest is ParamsDigest, "" when the identity has no parameter section.
	digest string
	// values are the bindings used for the digest and cache explanation.
	values []params.Value
	// fileVars names the variables whose value is a host file path that must be
	// mapped to the container path.
	fileVars map[string]struct{}
	// filePaths are the host paths of file parameters (mounted with the scripts).
	filePaths []string
}

// splitPsqlVars separates psql variable assignments (-v, --set, --variable in
// all their spellings) from the other arguments. ON_ERROR_STOP assignments and
// assignments without '=' are not parameters and stay in rest untouched; a
// variable flag without a value also stays in rest so the regular psql argument
// validation reports it. Splitting stops at "--".
func splitPsqlVars(args []string) (vars []params.Supplied, rest []string) {
	take := func(assignment string) bool {
		name, value, hasValue := strings.Cut(assignment, "=")
		if !hasValue || name == "" || strings.EqualFold(strings.TrimSpace(name), "ON_ERROR_STOP") {
			return false
		}
		vars = append(vars, params.Supplied{Name: name, Raw: value, Source: params.SourceCLI})
		return true
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			return vars, append(rest, args[i:]...)
		case (arg == "-v" || arg == "--set" || arg == "--variable") && i+1 < len(args):
			if take(args[i+1]) {
				i++
				continue
			}
		case strings.HasPrefix(arg, "--set="):
			if take(strings.TrimPrefix(arg, "--set=")) {
				continue
			}
		case strings.HasPrefix(arg, "--variable="):
			if take(strings.TrimPrefix(arg, "--variable=")) {
				continue
			}
		case strings.HasPrefix(arg, "-v") && len(arg) > 2:
			if take(arg[2:]) {
				continue
			}
		}
		rest = append(rest, arg)
	}
	return vars, rest
}

// bindPsqlParams binds the declaration of the request to the psql variable
// assignments and rewrites the arguments so that the script receives the
// canonical values (invariant I1 of the model). Requests without a declaration
// and without variable assignments are returned unchanged, which keeps their
// StateIds stable (backward compatibility B1). Binding errors are reported
// before any container is started.
func bindPsqlParams(args []string, specs []params.Spec, allowUndeclared bool) (psqlParams, error) {
	vars, rest := splitPsqlVars(args)
	if len(specs) == 0 && len(vars) == 0 {
		return psqlParams{args: args}, nil
	}
	bound, diags := params.Bind(specs, vars, params.BindOptions{
		Files:           params.DirFiles{},
		Reserved:        isPsqlSpecialVar,
		AllowUndeclared: allowUndeclared,
	})
	if len(diags) > 0 {
		return psqlParams{}, ValidationError{
			Code:    "invalid_argument",
			Message: "cannot bind parameters",
			Details: diags.Error(),
		}
	}
	out := psqlParams{digest: bound.Digest(), values: bound.Values, fileVars: map[string]struct{}{}}
	rewritten := make([]string, 0, 2*len(bound.Values)+len(rest))
	for _, v := range bound.Values {
		rewritten = append(rewritten, "-v", v.Name+"="+v.Arg)
		if v.Type == params.TypeFile {
			out.fileVars[v.Name] = struct{}{}
			out.filePaths = append(out.filePaths, v.Arg)
		}
	}
	out.args = append(rewritten, rest...)
	return out, nil
}

// mapFileVarArgs rewrites the host path of file-parameter variables in psql
// arguments to the matching container path under the script mount. Other
// arguments are returned unchanged.
func mapFileVarArgs(args []string, mount *scriptMount, fileVars map[string]struct{}) ([]string, error) {
	if len(fileVars) == 0 {
		return args, nil
	}
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-v" && i+1 < len(args) {
			name, value, _ := strings.Cut(args[i+1], "=")
			if _, isFile := fileVars[name]; isFile {
				mapped, err := mapScriptPath(value, mount)
				if err != nil {
					return nil, err
				}
				out = append(out, arg, name+"="+mapped)
				i++
				continue
			}
		}
		out = append(out, arg)
	}
	return out, nil
}
