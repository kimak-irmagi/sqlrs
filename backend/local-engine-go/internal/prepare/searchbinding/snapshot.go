// Package searchbinding interprets the engine-owned saved search selection.
// It has no filesystem, database, runtime or parent-prepare dependency. See
// docs/architecture/liquibase-search-path-component-amendment.md §§5,7.
package searchbinding

import (
	"encoding/json"
	"errors"
	"path"
	"strings"
)

// Revision versions search interpretation independently of replay authority.
const Revision = 1

// ErrInvalid is intentionally free of saved arguments, paths and secrets.
var ErrInvalid = errors.New("invalid saved Liquibase search binding")

// Snapshot is the admitted, portable container input projection, not proof
// that the corresponding source bytes exist or match their captured hashes.
type Snapshot struct {
	SearchSemanticsRevision int      `json:"search_semantics_revision"`
	SearchBinding           *Binding `json:"search_binding"`
	NormalizedArgs          []string `json:"normalized_args"`
	ContainerWorkDir        string   `json:"container_work_dir"`
	Mounts                  []string `json:"mounts"`
}

// Binding records selected search roots and resource names in source space.
// Empty roots in inherit mode are distinct from explicit_none.
type Binding struct {
	Mode      string     `json:"mode"`
	Roots     []Root     `json:"roots"`
	Resources []Resource `json:"resources"`
}

// Root identifies an admitted source and a source-relative search directory.
type Root struct {
	Source string `json:"source"`
	Path   string `json:"path"`
}

// Resource separates a relative resource operand from an absolute coordinate.
// RootIndex is absent for inheritance, not implicitly the first explicit root.
type Resource struct {
	OperandKind  string `json:"operand_kind"`
	ResourceName string `json:"resource_name"`
	Path         string `json:"path"`
	RootIndex    *int   `json:"root_index,omitempty"`
}

// DecodeRequest validates only the saved search representation and its argument
// consistency. Callers still own source-byte verification and SQL permissions.
// Missing/null/unsupported revisions and malformed JSON fail without effects.
func DecodeRequest(raw []byte) (*Snapshot, error) {
	var request struct {
		Args     []string  `json:"liquibase_args"`
		Snapshot *Snapshot `json:"_sqlrs_container_admission"`
	}
	if err := json.Unmarshal(raw, &request); err != nil || request.Snapshot == nil {
		return nil, ErrInvalid
	}
	if err := request.Snapshot.Validate(request.Args); err != nil {
		return nil, err
	}
	return request.Snapshot, nil
}

// Validate checks the approved structural and projection invariants, using no
// host paths. Actual admission must additionally verify the captured source view.
func (s *Snapshot) Validate(declaredArgs []string) error {
	if s == nil || s.SearchSemanticsRevision != Revision || s.SearchBinding == nil {
		return ErrInvalid
	}
	b := s.SearchBinding
	if b.Roots == nil || len(b.Resources) == 0 || len(s.NormalizedArgs) == 0 {
		return ErrInvalid
	}
	switch b.Mode {
	case "inherit", "explicit_none":
		if len(b.Roots) != 0 {
			return ErrInvalid
		}
	case "explicit_roots":
		if len(b.Roots) == 0 {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	if !strings.HasPrefix(s.ContainerWorkDir, "/sqlrs/view/") || path.Clean(s.ContainerWorkDir) != s.ContainerWorkDir {
		return ErrInvalid
	}
	sources := make(map[string]bool, len(s.Mounts))
	for _, mount := range s.Mounts {
		const prefix = "/sqlrs/view/"
		if !strings.HasPrefix(mount, prefix) {
			return ErrInvalid
		}
		source := strings.TrimPrefix(mount, prefix)
		if !logicalPath(source) || source == "." {
			return ErrInvalid
		}
		sources[strings.Split(source, "/")[0]] = true
	}
	workSource := strings.Split(strings.TrimPrefix(s.ContainerWorkDir, "/sqlrs/view/"), "/")[0]
	workRelative := strings.TrimPrefix(strings.TrimPrefix(s.ContainerWorkDir, "/sqlrs/view/"+workSource), "/")
	if !sources[workSource] {
		return ErrInvalid
	}
	roots := make([]string, len(b.Roots))
	for i, root := range b.Roots {
		if !sources[root.Source] || !logicalPath(root.Path) {
			return ErrInvalid
		}
		roots[i] = path.Join("/sqlrs/view", root.Source, root.Path)
	}
	projectedName, ok, err := flag(s.NormalizedArgs, "--changelog-file", "--changeLogFile", "--changelogFile")
	if err != nil || !ok {
		return ErrInvalid
	}
	declaredName, declaredMain, err := flag(declaredArgs, "--changelog-file", "--changeLogFile", "--changelogFile")
	if err != nil {
		return ErrInvalid
	}
	mainFound := false
	for _, r := range b.Resources {
		if !logicalPath(r.Path) || !logicalPath(path.Clean(r.ResourceName)) || r.ResourceName == "" || r.ResourceName == "." {
			return ErrInvalid
		}
		if b.Mode == "explicit_roots" {
			if r.RootIndex == nil || *r.RootIndex < 0 || *r.RootIndex >= len(b.Roots) {
				return ErrInvalid
			}
			if path.Join(b.Roots[*r.RootIndex].Path, r.ResourceName) != r.Path {
				return ErrInvalid
			}
		} else if r.RootIndex != nil || r.Path != path.Join(workRelative, r.ResourceName) {
			return ErrInvalid
		}
		if r.OperandKind != "relative_resource" && r.OperandKind != "absolute_coordinate" {
			return ErrInvalid
		}
		if r.ResourceName != projectedName {
			continue
		}
		mainFound = true
		// An absent CLI main can be selected from captured defaults (SP02).
		// This pure codec cannot authenticate those bytes; the prepare owner
		// must reselect and compare them before image resolution or planning.
		if !declaredMain {
			continue
		}
		switch r.OperandKind {
		case "relative_resource":
			if strings.ReplaceAll(declaredName, `\`, "/") != r.ResourceName {
				return ErrInvalid
			}
		case "absolute_coordinate":
			// Host coordinates are never opened here; the portable captured path
			// must remain their exact suffix (Windows separators included).
			coordinate := strings.ReplaceAll(declaredName, `\`, "/")
			absolute := strings.HasPrefix(coordinate, "/") || (len(coordinate) > 2 && coordinate[1:3] == ":/")
			if !absolute || !strings.HasSuffix(coordinate, "/"+r.Path) {
				return ErrInvalid
			}
		}
	}
	if !mainFound {
		return ErrInvalid
	}
	search, hasSearch, err := flag(s.NormalizedArgs, "--search-path", "--searchPath")
	if err != nil {
		return err
	}
	// Raw declarations remain immutable recovery inputs, not an unchecked
	// provenance label. Empty aliases still count as occurrences (SP04/SP17).
	if _, _, err := flag(declaredArgs, "--search-path", "--searchPath"); err != nil {
		return err
	}
	switch b.Mode {
	case "inherit":
		if hasSearch {
			return ErrInvalid
		}
	case "explicit_none":
		if !hasSearch || search != "," {
			return ErrInvalid
		}
	case "explicit_roots":
		if !hasSearch || search != strings.Join(roots, ",") {
			return ErrInvalid
		}
	}
	return nil
}

// logicalPath accepts normalized relative source coordinates, including '.'
// for a search root, but never traversal or platform-specific absolute paths.
func logicalPath(value string) bool {
	return value != "" && !strings.ContainsAny(value, "\\\x00:") && !strings.HasPrefix(value, "/") && value != ".." && !strings.HasPrefix(value, "../") && path.Clean(value) == value
}

// flag recognizes both canonical/legacy spellings and rejects duplicate aliases
// or missing operands without interpreting significant whitespace as absence.
func flag(args []string, names ...string) (string, bool, error) {
	value, found := "", false
	for i := 0; i < len(args); i++ {
		for _, name := range names {
			if args[i] == name {
				if found || i+1 >= len(args) {
					return "", false, ErrInvalid
				}
				i++
				value, found = args[i], true
				break
			}
			if strings.HasPrefix(args[i], name+"=") {
				if found {
					return "", false, ErrInvalid
				}
				value, found = strings.TrimPrefix(args[i], name+"="), true
				break
			}
		}
	}
	return value, found, nil
}
