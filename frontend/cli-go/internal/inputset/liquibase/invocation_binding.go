package liquibase

import (
	"strings"

	"github.com/sqlrs/cli/internal/inputset"
)

// SelectionOrigin is diagnostic provenance, separate from effective lookup
// identity (§1 of liquibase-search-path-component-amendment.md).
type SelectionOrigin struct {
	Source      string  // cli, defaults, or runner_default
	RawCLI      *string // nil means absent; a pointer to empty means no override
	DefaultsKey string  // selected nonempty properties alias, if any
}

// ResourceBinding separates a resource name from the selected file coordinate.
// Paths are invocation-local host coordinates, never implicit search authority.
type ResourceBinding struct {
	Operand      string // original relative resource or absolute coordinate
	OperandKind  string // relative_resource or absolute_coordinate
	ResourceName string // unchanged relative name, or eligible-root projection
	Path         string // selected workspace-bound file coordinate
	RootIndex    *int   // selected explicit root; nil for inherited lookup
}

// InvocationBinding is one captured interpretation shared by CLI consumers.
// Its slices and provenance belong to this invocation; no process state is kept.
// Consumers project this model without rereading or reparsing defaults.
type InvocationBinding struct {
	Inputs       inputset.InputSet
	Search       SearchSelection
	Origin       SelectionOrigin
	DefaultsFile string
	Resources    []ResourceBinding
}

// BindInvocationInputs selects defaults once and binds/collects the complete
// supported closure. Errors return no partial binding. Existing callers that
// need only file entries use CollectInvocationInputs; alias creation also needs
// the same effective roots and resource names (§§2–4 of the amendment).
func BindInvocationInputs(args []string, resolver inputset.Resolver, fs inputset.FileSystem) (InvocationBinding, error) {
	declared, roots, main, err := collectDeclared(args, resolver)
	if err != nil {
		return InvocationBinding{}, err
	}
	if fs == nil {
		return InvocationBinding{}, inputset.Errorf("missing_context", "Liquibase input filesystem context is required")
	}
	binding := InvocationBinding{Origin: SelectionOrigin{Source: "runner_default"}}
	for i := 0; i < len(args); i++ {
		flag, value, equals := strings.Cut(args[i], "=")
		if flag == "--searchPath" || flag == "--search-path" {
			if !equals {
				value = args[i+1] // collectDeclared already checked shape
			}
			binding.Origin.RawCLI = &value
			break
		}
		if !equals && (flag == "--defaults-file" || flag == "--changelog-file") && i+1 < len(args) {
			i++
		}
	}
	declared, roots, snapshots, duplicateMode, err := includeDefaultsPaths(declared, roots, main, resolver, fs, &binding)
	if err != nil {
		return InvocationBinding{}, err
	}
	return collectInputSet(declared, roots, resolver, fs, snapshots, duplicateMode, binding)
}
