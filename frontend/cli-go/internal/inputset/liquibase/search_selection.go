package liquibase

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sqlrs/cli/internal/inputset"
)

// SearchSelection distinguishes unconfigured lookup from a configured empty
// list. The modes and split order are specified in
// docs/architecture/liquibase-search-path-component-amendment.md, sections 1вЂ“2.
type SearchSelection struct {
	Mode  string
	Roots []string
}

// asciiTrim follows Java String.trim; Unicode spaces remain resource-name bytes.
func asciiTrim(value string) string {
	return strings.TrimFunc(value, func(r rune) bool { return r <= 0x20 })
}

// ParseSearchSelection removes genuinely empty trailing parts before trimming.
// Exactly empty supplies no override, while a comma-only list selects no roots.
// It returns fresh invocation-local roots; callers project them without parsing
// lists again. Defaults-provider normalization must precede this raw CLI parser.
func ParseSearchSelection(value string) SearchSelection {
	if value == "" {
		return SearchSelection{Mode: "inherit"}
	}
	parts := strings.Split(value, ",")
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	if len(parts) == 0 {
		return SearchSelection{Mode: "explicit_none", Roots: []string{}}
	}
	for i := range parts {
		parts[i] = asciiTrim(parts[i])
		if parts[i] == "" {
			parts[i] = "."
		}
	}
	return SearchSelection{Mode: "explicit_roots", Roots: parts}
}

// validateSearchOptionShape rejects duplicate aliases before any binding effect.
// An existing empty split operand is valid; another option is not its operand.
func validateSearchOptionShape(args []string) *inputset.UserError {
	seen := false
	for i := 0; i < len(args); i++ {
		flag, _, equals := strings.Cut(args[i], "=")
		if flag != "--searchPath" && flag != "--search-path" {
			if !equals && (flag == "--changelog-file" || flag == "--defaults-file") && i+1 < len(args) {
				i++
			}
			continue
		}
		if seen {
			return inputset.Errorf("duplicate_search_path", "duplicate Liquibase search-path option")
		}
		seen = true
		if !equals {
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "--") {
				return inputset.Errorf("missing_path_arg", "Missing value for %s", flag)
			}
			i++
		}
	}
	return nil
}

// resolveSearchCoordinate uses the existing workspace boundary and converter
// while retaining significant Unicode whitespace in a selected search root.
// Boundary resolution must not consult a project-controlled child entry.
func resolveSearchCoordinate(value string, resolver inputset.Resolver) (string, error) {
	if strings.TrimSpace(value) == value {
		return resolver.ResolvePath(value)
	}
	path := value
	if !filepath.IsAbs(path) {
		path = filepath.Join(resolver.BaseDir, filepath.FromSlash(path))
	}
	path = filepath.Clean(path)
	canonical := canonicalSearchBoundary(path)
	if !inputset.IsWithin(inputset.CanonicalizeBoundaryPath(resolver.Root), canonical) {
		return "", inputset.Errorf("path_outside_workspace", "file path must be within workspace root: %s", path)
	}
	if resolver.Convert != nil {
		return resolver.Convert(path)
	}
	return path, nil
}

// lookupResource applies the selected roots and duplicate policy without a cwd
// fallback. Non-absence errors abort lookup; absolute coordinates must bind to
// the same file selected through the first eligible root's resource name (В§4).
func (t *tracker) lookupResource(operand string) (string, error) {
	binding, err := t.bindResource(operand)
	return binding.Path, err
}

// bindResource retains the exact root choice alongside the selected resource.
func (t *tracker) bindResource(operand string) (ResourceBinding, error) {
	if err := validateResourceRef(operand); err != nil {
		return ResourceBinding{}, err
	}
	name := filepath.FromSlash(operand)
	abs := ""
	if filepath.IsAbs(name) {
		abs = filepath.Clean(name)
		eligible := false
		for _, root := range t.searchPaths {
			if withinSearchRoot(root, abs) {
				name, _ = filepath.Rel(root, abs)
				eligible = true
				break
			}
		}
		if !eligible {
			return ResourceBinding{}, inputset.Errorf("resource_not_found", "Liquibase resource is outside selected roots: %s", operand)
		}
	}
	var selected string
	selectedIndex := -1
	seen := make(map[string]bool)
	for index, root := range t.searchPaths {
		candidate := filepath.Clean(filepath.Join(root, name))
		if !withinSearchRoot(root, candidate) {
			return ResourceBinding{}, inputset.Errorf("outside_search_root", "Liquibase resource escapes its search root: %s", operand)
		}
		if err := t.validateWithinRoot(candidate); err != nil {
			return ResourceBinding{}, err
		}
		info, err := t.fs.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return ResourceBinding{}, err
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return ResourceBinding{}, inputset.Errorf("unsupported_resource", "unsupported Liquibase input: %s", candidate)
		}
		// Canonical coordinates distinguish aliases of one physical file from
		// genuinely distinct matching resources. Virtual filesystems keep names.
		key := candidate
		if _, ok := t.fs.(inputset.OSFileSystem); ok {
			if resolved, err := filepath.EvalSymlinks(candidate); err == nil {
				key = resolved
			}
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		if selected != "" && t.duplicateMode != "WARN" {
			return ResourceBinding{}, inputset.Errorf("ambiguous_resource", "multiple Liquibase resources match %s", operand)
		}
		if selected == "" {
			selected = candidate
			selectedIndex = index
		}
	}
	if selected == "" {
		return ResourceBinding{}, fmt.Errorf("Liquibase resource not found: %s: %w", operand, os.ErrNotExist)
	}
	if abs != "" && !sameSearchFile(abs, selected) {
		return ResourceBinding{}, inputset.Errorf("resource_substitution", "search roots select a different Liquibase file: %s", operand)
	}
	kind := "relative_resource"
	if abs != "" {
		kind = "absolute_coordinate"
	}
	var rootIndex *int
	if t.selectionMode == "explicit_roots" {
		rootIndex = &selectedIndex
	}
	return ResourceBinding{Operand: operand, OperandKind: kind, ResourceName: filepath.ToSlash(name), Path: selected, RootIndex: rootIndex}, nil
}

// withinSearchRoot checks canonical containment without trimming resource names.
func withinSearchRoot(root, path string) bool {
	return inputset.IsWithin(canonicalSearchBoundary(root), canonicalSearchBoundary(path))
}

// canonicalSearchBoundary resolves existing paths directly and missing tails
// through their existing ancestor. Split retains a separator after the parent,
// preserving meaningful whitespace through the shared normalizer without
// consulting a project-controlled child entry (SP05/SP06/F11).
func canonicalSearchBoundary(value string) string {
	value = filepath.Clean(value)
	if resolved, err := filepath.EvalSymlinks(value); err == nil {
		return resolved
	}
	parent, leaf := filepath.Split(value)
	return filepath.Join(inputset.CanonicalizeBoundaryPath(parent), leaf)
}

func sameSearchFile(left, right string) bool {
	return withinSearchRoot(left, right) && withinSearchRoot(right, left)
}

// lookupInclude keeps explicit changelog-relative edges at their own base;
// other edges use exactly the selected resource roots and duplicate policy.
func (t *tracker) lookupInclude(changelogDir, raw string, relative bool) (string, error) {
	if err := validateResourceRef(raw); err != nil {
		return "", err
	}
	if relative && !filepath.IsAbs(raw) {
		return filepath.Clean(filepath.Join(changelogDir, filepath.FromSlash(raw))), nil
	}
	return t.lookupResource(raw)
}
