package app

import (
	"path/filepath"
	"regexp"
	"strings"

	aliaspkg "github.com/sqlrs/cli/internal/alias"
	"github.com/sqlrs/cli/internal/client"
)

// The CLI sends parameter declarations and raw values. The engine owns
// binding, canonicalization and state identity.
type prepareParam struct {
	name  string
	typ   string
	value string
}

var paramName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func isParamFlag(arg string) bool {
	return arg == "-p" || arg == "--param" || strings.HasPrefix(arg, "-p=") || strings.HasPrefix(arg, "--param=")
}

// readParamFlag consumes one flag and preserves the literal after the first '='.
func readParamFlag(args []string, index int, inlineType bool) (prepareParam, int, error) {
	_, assignment, joined := strings.Cut(args[index], "=")
	if !joined {
		if index+1 == len(args) || strings.HasPrefix(args[index+1], "-") {
			return prepareParam{}, index, ExitErrorf(2, "missing value for %s", args[index])
		}
		index++
		assignment = args[index]
	}
	name, value, ok := strings.Cut(assignment, "=")
	param := prepareParam{name: name, value: value}
	if inlineType {
		typ, name, typed := strings.Cut(param.name, ":")
		if !ok || !typed || typ == "" {
			return prepareParam{}, index, ExitErrorf(2, "expected --param TYPE:NAME=VALUE for direct psql preparation")
		}
		param.name, param.typ = name, typ
	} else if !ok || strings.Contains(name, ":") {
		return prepareParam{}, index, ExitErrorf(2, "expected --param NAME=VALUE using the type declared in the alias")
	}
	if !paramName.MatchString(param.name) || strings.EqualFold(param.name, "ON_ERROR_STOP") {
		return prepareParam{}, index, ExitErrorf(2, "invalid --param name %q", param.name)
	}
	return param, index, nil
}

// appendAliasParams adds common flags alongside the native variables. The
// engine sees both assignments and compares their canonical values.
func appendAliasParams(alias aliaspkg.Definition, vars []string, values []prepareParam) ([]string, error) {
	if len(values) == 0 {
		return vars, nil
	}
	if alias.Kind != "psql" {
		return nil, ExitErrorf(2, "--param is only supported for psql preparation")
	}
	declared := make(map[string]bool, len(alias.Params))
	for _, spec := range alias.Params {
		declared[spec.Name] = true
	}
	args := append([]string(nil), vars...)
	for _, param := range values {
		if !declared[param.name] {
			return nil, ExitErrorf(2, "unknown_parameter: parameter %q is not declared in the alias", param.name)
		}
		args = append(args, "-v", param.name+"="+param.value)
	}
	return args, nil
}

// addInlineParams turns explicitly typed direct flags into wire declarations
// and variable assignments, leaving raw values for the engine to normalize.
func addInlineParams(parsed prepareArgs, kind string) (prepareArgs, error) {
	if len(parsed.Parameters) == 0 {
		return parsed, nil
	}
	if kind != "psql" {
		return prepareArgs{}, ExitErrorf(2, "--param is only supported for psql preparation")
	}
	declared := make(map[string]string, len(parsed.Parameters))
	args := make([]string, 0, 2*len(parsed.Parameters)+len(parsed.PsqlArgs))
	for _, param := range parsed.Parameters {
		if param.typ == "enum" {
			return prepareArgs{}, ExitErrorf(2, "enum parameter %q requires an alias declaring its allowed values", param.name)
		}
		if previous, exists := declared[param.name]; exists {
			if previous != param.typ {
				return prepareArgs{}, ExitErrorf(2, "parameter %q has conflicting types %q and %q", param.name, previous, param.typ)
			}
		} else {
			declared[param.name] = param.typ
			parsed.Params = append(parsed.Params, aliaspkg.Param{Name: param.name, Type: param.typ})
		}
		args = append(args, "-v", param.name+"="+param.value)
	}
	parsed.PsqlArgs = append(args, parsed.PsqlArgs...)
	return parsed, nil
}

// varRef locates one psql variable assignment inside an argument list.
type varRef struct {
	start, end int // args[start:end] spells the assignment
	name       string
	value      string
}

// scanVarArgs finds the psql variable assignments (-v, --set, --variable in all
// spellings) that carry a NAME=VALUE pair. Assignments without a value are not
// reported.
func scanVarArgs(args []string) []varRef {
	var refs []varRef
	add := func(start, end int, assignment string) bool {
		name, value, ok := strings.Cut(assignment, "=")
		if !ok || name == "" {
			return false
		}
		refs = append(refs, varRef{start: start, end: end, name: name, value: value})
		return true
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case (arg == "-v" || arg == "--set" || arg == "--variable") && i+1 < len(args):
			if add(i, i+2, args[i+1]) {
				i++
			}
		case strings.HasPrefix(arg, "--set="):
			add(i, i+1, strings.TrimPrefix(arg, "--set="))
		case strings.HasPrefix(arg, "--variable="):
			add(i, i+1, strings.TrimPrefix(arg, "--variable="))
		case strings.HasPrefix(arg, "-v") && len(arg) > 2:
			add(i, i+1, arg[2:])
		}
	}
	return refs
}

// parseVarOnlyArgs validates the arguments given after `--` to a prepare or plan
// alias (stage names the command for messages):
// only psql variable assignments are allowed, so an alias keeps fixing the
// script and its inputs while its parameters stay adjustable. The assignments
// are returned in the normalized `-v NAME=VALUE` form.
func parseVarOnlyArgs(args []string, stage string) ([]string, error) {
	refs := scanVarArgs(args)
	covered := 0
	out := make([]string, 0, len(refs)*2)
	for _, ref := range refs {
		covered += ref.end - ref.start
		out = append(out, "-v", ref.name+"="+ref.value)
	}
	if len(args) == 0 || covered != len(args) {
		return nil, ExitErrorf(2, "%s aliases do not accept inline tool args except -v name=value after --", stage)
	}
	return out, nil
}

// fileParamNames returns the names of the declared file parameters.
func fileParamNames(params []aliaspkg.Param) map[string]struct{} {
	names := map[string]struct{}{}
	for _, p := range params {
		if p.Type == "file" {
			names[p.Name] = struct{}{}
		}
	}
	return names
}

// mapFileParamValues rewrites the values of file-parameter assignments in args
// with fn, leaving every other argument untouched. Rewritten assignments use the
// normalized `-v NAME=VALUE` spelling.
func mapFileParamValues(args []string, params []aliaspkg.Param, fn func(value string) (string, error)) ([]string, error) {
	files := fileParamNames(params)
	if len(files) == 0 {
		return args, nil
	}
	refs := scanVarArgs(args)
	out := make([]string, 0, len(args))
	pos := 0
	for _, ref := range refs {
		out = append(out, args[pos:ref.start]...)
		pos = ref.end
		if _, isFile := files[ref.name]; !isFile {
			out = append(out, args[ref.start:ref.end]...)
			continue
		}
		mapped, err := fn(ref.value)
		if err != nil {
			return nil, err
		}
		out = append(out, "-v", ref.name+"="+mapped)
	}
	return append(out, args[pos:]...), nil
}

// absolutizeFileParams makes relative file-parameter values absolute against
// baseDir: the directory of the alias file for values written in the alias, the
// invocation directory for values given on the command line.
func absolutizeFileParams(args []string, params []aliaspkg.Param, baseDir string) []string {
	out, _ := mapFileParamValues(args, params, func(value string) (string, error) {
		if value == "" || filepath.IsAbs(value) {
			return value, nil
		}
		return filepath.Join(baseDir, value), nil
	})
	return out
}

// toClientParams converts the alias declaration to its wire form.
func toClientParams(params []aliaspkg.Param) []client.ParamSpec {
	if len(params) == 0 {
		return nil
	}
	out := make([]client.ParamSpec, 0, len(params))
	for _, p := range params {
		out = append(out, client.ParamSpec{
			Name: p.Name, Type: p.Type, Required: p.Required, Default: p.Default,
			Secret: p.Secret, Values: p.Values, Min: p.Min, Max: p.Max,
		})
	}
	return out
}

// aliasPrepareArgs builds the psql arguments of a prepare alias run: the alias
// arguments rebased to the alias file, followed by the variable assignments given
// after `--` on the command line. Relative file-parameter values resolve against
// the alias directory for the alias and against invocationCwd for the command
// line.
func aliasPrepareArgs(alias aliaspkg.Definition, aliasPath string, invocationCwd string, vars []string) []string {
	args := rebasePrepareAliasArgs(alias.Kind, alias.Args, aliasPath)
	if alias.Kind != "psql" {
		return args
	}
	args = absolutizeFileParams(args, alias.Params, filepath.Dir(aliasPath))
	vars = absolutizeFileParams(vars, alias.Params, invocationCwd)
	return append(append([]string{}, args...), vars...)
}

// resolveFileParams checks the file-parameter values of a live-host run and
// prepares them for the engine: each must be an absolute path inside the
// workspace boundary (relative values were made absolute by absolutizeFileParams)
// and is converted for the engine's filesystem view (for example WSL).
func resolveFileParams(args []string, params []aliaspkg.Param, boundaryRoot string, convert func(string) (string, error)) ([]string, error) {
	return mapFileParamValues(args, params, func(value string) (string, error) {
		if !filepath.IsAbs(value) {
			return "", ExitErrorf(2, "file parameter path must be absolute or relative to the alias file or working directory: %q", value)
		}
		clean := filepath.Clean(value)
		rel, err := filepath.Rel(boundaryRoot, clean)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", ExitErrorf(2, "file parameter path is outside the workspace: %s", value)
		}
		if convert == nil {
			return clean, nil
		}
		return convert(clean)
	})
}

// assignsFileParam reports whether args assign a value to a declared file
// parameter.
func assignsFileParam(args []string, params []aliaspkg.Param) bool {
	files := fileParamNames(params)
	for _, ref := range scanVarArgs(args) {
		if _, ok := files[ref.name]; ok {
			return true
		}
	}
	return false
}
