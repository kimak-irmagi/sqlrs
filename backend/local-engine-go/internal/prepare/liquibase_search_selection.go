package prepare

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
)

// liquibaseSearchElements implements the independently measured CLI list rule
// from liquibase-search-path-component-amendment.md §2. Exactly empty input
// inherits; nonempty comma-only input selects zero roots. Trim genuine trailing
// empties before Java's ASCII trim, retaining blank interior roots as cwd.
func liquibaseSearchElements(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	for i, part := range parts {
		part = strings.TrimFunc(part, func(r rune) bool { return r <= 0x20 })
		if part == "" {
			part = "."
		}
		parts[i] = part
	}
	return parts
}

// validateLiquibaseSearchOccurrences counts aliases and empty occurrences
// together. Missing operands and duplicates fail before filesystem lookup.
func validateLiquibaseSearchOccurrences(args []string) error {
	seen := false
	for i := 0; i < len(args); i++ {
		name, _, equals := strings.Cut(args[i], "=")
		if !isSearchPathFlag(name) {
			// Skip operands of other known options: an option-looking filename
			// is not a second search-path occurrence.
			if !equals && isLiquibaseFlagWithValue(name) && i+1 < len(args) {
				i++
			}
			continue
		}
		if seen {
			return ValidationError{Code: "invalid_argument", Message: "repeated Liquibase search-path option"}
		}
		seen = true
		if !equals {
			if i+1 >= len(args) {
				return ValidationError{Code: "invalid_argument", Message: "missing value for flag", Details: name}
			}
			i++
		}
	}
	return nil
}

// resolveLiquibaseMainLookup binds the main resource only inside eligible local
// search roots. It preserves the relative resource name, converts an eligible
// absolute coordinate in declared-root order, and never adds cwd as a fallback.
// Source namespace projection remains separate; see amendment §4 and SP05.
func resolveLiquibaseMainLookup(args []string, cwd string) ([]string, string, error) {
	mainIndex, main, mainEquals := -1, "", false
	search := ""
	for i := 0; i < len(args); i++ {
		name, value, equals := strings.Cut(args[i], "=")
		if name != "--changelog-file" && !isSearchPathFlag(name) {
			if !equals && isLiquibaseFlagWithValue(name) && i+1 < len(args) {
				i++
			}
			continue
		}
		index := i
		if !equals {
			if i+1 >= len(args) {
				return nil, "", ValidationError{Code: "invalid_argument", Message: "missing value for flag", Details: name}
			}
			i++
			value = args[i]
		}
		if name == "--changelog-file" {
			mainIndex, main, mainEquals = index, value, equals
		} else {
			search = value
		}
	}
	if mainIndex < 0 {
		return args, "", nil
	}
	if main == "" {
		return nil, "", ValidationError{Code: "invalid_argument", Message: "path is empty"}
	}
	if looksLikeRemoteRef(main) {
		return nil, "", ValidationError{Code: "unsupported_resource", Message: "external Liquibase input references are not supported"}
	}
	roots := liquibaseSearchElements(search)
	if search == "" {
		roots = []string{cwd}
	}
	selected, resource := "", ""
	for _, root := range roots {
		if !filepath.IsAbs(root) {
			root = filepath.Join(cwd, root)
		}
		name := main
		if filepath.IsAbs(main) {
			var err error
			name, err = filepath.Rel(root, main)
			if err != nil {
				continue
			}
		}
		// A relative resource cannot escape its selected root either.
		clean := filepath.Clean(name)
		if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.IsAbs(clean) {
			continue
		}
		candidate := filepath.Join(root, clean)
		info, err := os.Stat(candidate)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, "", ValidationError{Code: "invalid_argument", Message: "cannot read Liquibase resource", Details: candidate}
		}
		if info.IsDir() {
			continue
		}
		// All roots remain visible to the pinned native accessor, which owns
		// duplicate-file policy (including configured non-error policies).
		// This local coordinate locates captured bytes, not permission to
		// suppress other matches or rewrite their unchanged resource name.
		if selected == "" {
			selected, resource = candidate, name
		}
		// Absolute coordinate conversion chooses the first eligible root.
		// The native runner still checks duplicate lookup of the resulting name.
		if filepath.IsAbs(main) {
			break
		}
	}
	if selected == "" {
		return nil, "", ValidationError{Code: "invalid_argument", Message: "path does not exist within Liquibase search roots", Details: main}
	}
	bound := append([]string(nil), args...)
	if mainEquals {
		bound[mainIndex] = "--changelog-file=" + selected
	} else {
		bound[mainIndex+1] = selected
	}
	return bound, filepath.ToSlash(resource), nil
}

// selectLiquibaseDefaultsSearch resolves only admitted project-file sources,
// never host environment or home configuration. Empty CLI input falls through
// to defaults. Selected search and main values are projected once as canonical
// options, without rewriting the original request retained for byte verification.
// See the approved source precedence and byte-decoding rules in amendment §2.
func selectLiquibaseDefaultsSearch(args []string, cwd string) ([]string, error) {
	defaults := filepath.Join(cwd, "liquibase.properties")
	explicitDefaults := false
	cliSearch := ""
	_, hasMain := liquibaseFileOperand(args, "--changelog-file", "--changeLogFile", "--changelogFile")
	for i := 0; i < len(args); i++ {
		name, value, equals := strings.Cut(args[i], "=")
		if !isSearchPathFlag(name) && name != "--defaults-file" {
			if !equals && isLiquibaseFlagWithValue(name) && i+1 < len(args) {
				i++
			}
			continue
		}
		if !equals {
			if i+1 >= len(args) {
				return nil, ValidationError{Code: "invalid_argument", Message: "missing value for flag", Details: name}
			}
			i++
			value = args[i]
		}
		if isSearchPathFlag(name) {
			cliSearch = value
		} else {
			if explicitDefaults || value == "" {
				return nil, ValidationError{Code: "invalid_argument", Message: "invalid repeated or empty defaults flag"}
			}
			if looksLikeRemoteRef(value) {
				return nil, ValidationError{Code: "unsupported_resource", Message: "external Liquibase input references are not supported"}
			}
			explicitDefaults = true
			defaults = value
			if !filepath.IsAbs(defaults) {
				defaults = filepath.Join(cwd, defaults)
			}
		}
	}
	if cliSearch != "" && hasMain {
		return args, nil
	}
	file, err := os.Open(defaults)
	if os.IsNotExist(err) && !explicitDefaults {
		return args, nil
	}
	if err != nil {
		return nil, ValidationError{Code: "invalid_argument", Message: "Liquibase defaults file is unavailable"}
	}
	defer file.Close()
	properties, err := effectiveconfig.ParseFileBearingProperties(file)
	if err != nil {
		return nil, ValidationError{Code: "invalid_argument", Message: "invalid Liquibase defaults file"}
	}
	value := effectiveconfig.SelectedSearchPath(properties)
	main := effectiveconfig.SelectedChangelogFile(properties)
	if (cliSearch != "" || value == "") && (hasMain || main == "") {
		return args, nil
	}
	// Remove an existing exactly-empty occurrence rather than introducing a
	// duplicate, while retaining the original immutable request elsewhere.
	out := make([]string, 0, len(args)+4)
	if cliSearch == "" && value != "" {
		out = append(out, "--search-path", value)
	}
	if !hasMain && main != "" {
		out = append(out, "--changelog-file", main)
	}
	for i := 0; i < len(args); i++ {
		name, _, equals := strings.Cut(args[i], "=")
		if isSearchPathFlag(name) && cliSearch == "" && value != "" {
			if !equals {
				i++
			}
			continue
		}
		out = append(out, args[i])
		if !equals && isLiquibaseFlagWithValue(name) && i+1 < len(args) {
			i++
			out = append(out, args[i])
		}
	}
	return out, nil
}

// canonicalLiquibaseDeclarationArgs removes only file-option spelling
// differences from declaration identity. Execution keeps its original argument
// shape. Search binding/effective identity separately own ordered root semantics
// and portable source coordinates; this is not a substitute for that binding.
func canonicalLiquibaseDeclarationArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		name, value, equals := strings.Cut(args[i], "=")
		if name == "--changelog-file" || name == "--defaults-file" || isSearchPathFlag(name) {
			if !equals && i+1 < len(args) {
				i++
				value = args[i]
			}
			if isSearchPathFlag(name) {
				name = "--search-path"
			}
			out = append(out, name+"="+value)
			continue
		}
		out = append(out, args[i])
		if !equals && isLiquibaseFlagWithValue(name) && i+1 < len(args) {
			i++
			out = append(out, args[i])
		}
	}
	return out
}
