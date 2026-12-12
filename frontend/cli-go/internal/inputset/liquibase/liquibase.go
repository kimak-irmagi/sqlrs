// Package liquibase owns the shared Liquibase file-bearing semantics described in
// docs/architecture/inputset-component-structure.md.
package liquibase

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sqlrs/cli/internal/inputset"
	"gopkg.in/yaml.v3"
)

type boolish string

func (b *boolish) UnmarshalYAML(node *yaml.Node) error {
	*b = boolish(node.Value)
	return nil
}

func (b *boolish) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("true")) || bytes.Equal(data, []byte("false")) {
		*b = boolish(string(data))
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	*b = boolish(s)
	return nil
}

func (b boolish) useChangelogDir() bool {
	// An omitted attribute uses roots, as pinned native Liquibase does. See
	// issue173-relative-default-alignment-2026-12-08.md. Keep explicit handling.
	value := strings.TrimSpace(string(b))
	return value != "" && !strings.EqualFold(value, "false")
}

type xmlChangeLog struct {
	XMLName    xml.Name       `xml:"databaseChangeLog"`
	Includes   []includeSpec  `xml:"include"`
	IncludeAll []includeAll   `xml:"includeAll"`
	ChangeSets []xmlChangeSet `xml:"changeSet"`
}

type structuredChangeLog struct {
	DatabaseChangeLog []changeItem `yaml:"databaseChangeLog" json:"databaseChangeLog"`
}

type changeItem struct {
	Include    *includeSpec   `yaml:"include" json:"include"`
	IncludeAll *includeAll    `yaml:"includeAll" json:"includeAll"`
	ChangeSet  *changeSetSpec `yaml:"changeSet" json:"changeSet"`
}

type includeSpec struct {
	File                    string  `xml:"file,attr" yaml:"file" json:"file"`
	RelativeToChangelogFile boolish `xml:"relativeToChangelogFile,attr" yaml:"relativeToChangelogFile" json:"relativeToChangelogFile"`
}

type includeAll struct {
	Path                    string  `xml:"path,attr" yaml:"path" json:"path"`
	RelativeToChangelogFile boolish `xml:"relativeToChangelogFile,attr" yaml:"relativeToChangelogFile" json:"relativeToChangelogFile"`
	ResourceComparator      string  `xml:"resourceComparator,attr" yaml:"resourceComparator" json:"resourceComparator"`
	Filter                  string  `xml:"filter,attr" yaml:"filter" json:"filter"`
}

type xmlChangeSet struct {
	SQLFiles       []localPathRef `xml:"sqlFile"`
	LoadData       []localPathRef `xml:"loadData"`
	LoadUpdateData []localPathRef `xml:"loadUpdateData"`
}

type changeSetSpec struct {
	SQLFile        *localPathRef     `yaml:"sqlFile" json:"sqlFile"`
	LoadData       *localPathRef     `yaml:"loadData" json:"loadData"`
	LoadUpdateData *localPathRef     `yaml:"loadUpdateData" json:"loadUpdateData"`
	Changes        []changeSetChange `yaml:"changes" json:"changes"`
}

type changeSetChange struct {
	SQLFile        *localPathRef `yaml:"sqlFile" json:"sqlFile"`
	LoadData       *localPathRef `yaml:"loadData" json:"loadData"`
	LoadUpdateData *localPathRef `yaml:"loadUpdateData" json:"loadUpdateData"`
}

type localPathRef struct {
	File                    string  `xml:"file,attr" yaml:"file" json:"file"`
	Path                    string  `xml:"path,attr" yaml:"path" json:"path"`
	RelativeToChangelogFile boolish `xml:"relativeToChangelogFile,attr" yaml:"relativeToChangelogFile" json:"relativeToChangelogFile"`
}

func (r localPathRef) rawPath() string {
	if strings.TrimSpace(r.Path) != "" {
		return r.Path
	}
	return r.File
}

type declaredPath struct {
	flag        string
	path        string
	requireFile bool
	// operand retains the resource name separately from its provisional coordinate.
	operand string
}

// NormalizeArgs applies shared Liquibase path-bearing normalization.
func NormalizeArgs(args []string, resolver inputset.Resolver, canonicalSearchPath bool) ([]string, error) {
	if err := validateSearchOptionShape(args); err != nil {
		return nil, err
	}
	normalized := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--changelog-file" || arg == "--defaults-file" || arg == "--searchPath" || arg == "--search-path":
			if i+1 >= len(args) {
				return nil, inputset.Errorf("missing_path_arg", "Missing value for %s", arg)
			}
			flag := normalizeFlag(arg, canonicalSearchPath)
			value, err := rewriteValue(flag, args[i+1], resolver)
			if err != nil {
				return nil, err
			}
			normalized = append(normalized, flag, value)
			i++
		case strings.HasPrefix(arg, "--changelog-file="):
			value, err := rewriteValue("--changelog-file", strings.TrimPrefix(arg, "--changelog-file="), resolver)
			if err != nil {
				return nil, err
			}
			normalized = append(normalized, "--changelog-file="+value)
		case strings.HasPrefix(arg, "--defaults-file="):
			value, err := rewriteValue("--defaults-file", strings.TrimPrefix(arg, "--defaults-file="), resolver)
			if err != nil {
				return nil, err
			}
			normalized = append(normalized, "--defaults-file="+value)
		case strings.HasPrefix(arg, "--searchPath="):
			value, err := rewriteValue("--searchPath", strings.TrimPrefix(arg, "--searchPath="), resolver)
			if err != nil {
				return nil, err
			}
			normalized = append(normalized, "--searchPath="+value)
		case strings.HasPrefix(arg, "--search-path="):
			value, err := rewriteValue("--searchPath", strings.TrimPrefix(arg, "--search-path="), resolver)
			if err != nil {
				return nil, err
			}
			if canonicalSearchPath {
				normalized = append(normalized, "--searchPath="+value)
			} else {
				normalized = append(normalized, "--search-path="+value)
			}
		default:
			normalized = append(normalized, arg)
		}
	}

	return normalized, nil
}

// Collect builds the deterministic Liquibase direct-input and changelog-graph set.
func Collect(args []string, resolver inputset.Resolver, fs inputset.FileSystem) (inputset.InputSet, error) {
	binding, err := BindInvocationInputs(args, resolver, fs)
	if err != nil {
		return inputset.InputSet{}, err
	}
	if len(binding.Resources) == 0 {
		return inputset.InputSet{}, fmt.Errorf("liquibase command has no --changelog-file (required for diff)")
	}
	return binding.Inputs, nil
}

// CollectInvocationInputs builds the deterministic Liquibase input set for a
// concrete invocation and includes the changelog graph when a changelog file is
// declared.
func CollectInvocationInputs(args []string, resolver inputset.Resolver, fs inputset.FileSystem) (inputset.InputSet, error) {
	binding, err := BindInvocationInputs(args, resolver, fs)
	return binding.Inputs, err
}

// includeDefaultsPaths adds the explicit or automatically discovered settings
// file and its file-bearing properties to the invocation closure. The
// supported properties are documented in
// docs/architecture/liquibase-container-component-structure.md.
func includeDefaultsPaths(declared []declaredPath, searchPaths []string, changelogPath string, resolver inputset.Resolver, fs inputset.FileSystem, binding *InvocationBinding) ([]declaredPath, []string, map[string]string, string, error) {
	defaultsPath := ""
	for _, ref := range declared {
		if ref.flag == "--defaults-file" {
			defaultsPath = ref.path
		}
	}
	if defaultsPath == "" {
		candidate := filepath.Join(resolver.BaseDir, "liquibase.properties")
		info, err := fs.Stat(candidate)
		if err == nil {
			if !info.Mode().IsRegular() {
				return nil, nil, nil, "", inputset.Errorf("unsupported_resource", "automatic Liquibase settings must be a regular file: %s", candidate)
			}
			defaultsPath = candidate
			declared = append([]declaredPath{{flag: "--defaults-file", path: candidate, requireFile: true}}, declared...)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, nil, nil, "", err
		}
	}
	snapshots := make(map[string]string)
	properties := defaultsFilePaths{}
	if defaultsPath != "" {
		boundary := &tracker{root: resolver.Root, fs: fs}
		if err := boundary.validateFile(defaultsPath); err != nil {
			return nil, nil, nil, "", err
		}
		content, err := fs.ReadFile(defaultsPath)
		if err != nil {
			return nil, nil, nil, "", fmt.Errorf("read %s: %w", defaultsPath, err)
		}
		properties, err = parseDefaultsFilePaths(content)
		if err != nil {
			return nil, nil, nil, "", err
		}
		snapshots[defaultsPath] = inputset.HashContent(content)
	}
	// nil means inherit; a nonnil empty slice means explicit_none. Defaults
	// may replace only inheritance, never an explicitly configured empty list.
	if searchPaths == nil && properties.searchPath != "" {
		var err error
		searchPaths, err = resolveSearchPathParts(properties.searchPath, resolver)
		if err != nil {
			return nil, nil, nil, "", err
		}
	}
	binding.DefaultsFile = defaultsPath
	binding.Search = SearchSelection{Mode: "inherit"}
	if searchPaths != nil {
		binding.Search.Mode = "explicit_none"
		binding.Search.Roots = append([]string{}, searchPaths...)
		if len(searchPaths) > 0 {
			binding.Search.Mode = "explicit_roots"
		}
	}
	if binding.Origin.RawCLI != nil && *binding.Origin.RawCLI != "" {
		binding.Origin.Source = "cli"
	} else if properties.searchKey != "" {
		binding.Origin.Source = "defaults"
		binding.Origin.DefaultsKey = properties.searchKey
	}
	if searchPaths == nil {
		base, err := resolveSearchCoordinate(".", resolver)
		if err != nil {
			return nil, nil, nil, "", err
		}
		searchPaths = []string{base}
	}
	if changelogPath == "" && properties.changelogFile != "" {
		if err := validateResourceRef(properties.changelogFile); err != nil {
			return nil, nil, nil, "", err
		}
		declared = append(declared, declaredPath{flag: "--changelog-file", operand: properties.changelogFile, requireFile: true})
	}
	return declared, searchPaths, snapshots, properties.duplicateMode, nil
}

func collectInputSet(declared []declaredPath, searchPaths []string, resolver inputset.Resolver, fs inputset.FileSystem, snapshots map[string]string, duplicateMode string, binding InvocationBinding) (InvocationBinding, error) {
	if snapshots == nil {
		snapshots = make(map[string]string)
	}
	tracker := &tracker{
		fs:            fs,
		root:          resolver.Root,
		searchPaths:   searchPaths,
		duplicateMode: duplicateMode,
		selectionMode: binding.Search.Mode,
		seen:          make(map[string]struct{}),
		snapshots:     snapshots,
	}
	var order []string
	for _, ref := range declared {
		if ref.flag == "--changelog-file" {
			resource, err := tracker.bindResource(ref.operand)
			if err != nil {
				return InvocationBinding{}, err
			}
			if err := tracker.collect(resource.Path, &order); err != nil {
				return InvocationBinding{}, err
			}
			binding.Resources = append(binding.Resources, resource)
			continue
		}
		if err := tracker.addLeaf(ref.path, &order); err != nil {
			return InvocationBinding{}, err
		}
	}

	inputs, err := buildInputSetWithSnapshots(order, resolver.Root, fs, tracker.snapshots)
	if err != nil {
		return InvocationBinding{}, err
	}
	binding.Inputs = inputs
	return binding, nil
}

func buildInputSet(order []string, root string, fs inputset.FileSystem) (inputset.InputSet, error) {
	return buildInputSetWithSnapshots(order, root, fs, nil)
}

func buildInputSetWithSnapshots(order []string, root string, fs inputset.FileSystem, snapshots map[string]string) (inputset.InputSet, error) {
	entries := make([]inputset.InputEntry, 0, len(order))
	for _, path := range order {
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		content, err := fs.ReadFile(path)
		if err != nil {
			return inputset.InputSet{}, fmt.Errorf("read %s: %w", path, err)
		}
		contentHash := inputset.HashContent(content)
		if expected, ok := snapshots[path]; ok && contentHash != expected {
			return inputset.InputSet{}, inputset.Errorf("input_changed", "Liquibase input changed during capture: %s", rel)
		}
		var hash string
		if oid, ok := fs.(inputset.BlobOIDer); ok {
			h, err := oid.BlobOID(path)
			if err != nil {
				return inputset.InputSet{}, fmt.Errorf("hash %s: %w", path, err)
			}
			hash = h
		} else {
			hash = contentHash
		}
		entries = append(entries, inputset.InputEntry{
			Path:    rel,
			AbsPath: path,
			Hash:    hash,
		})
	}
	return inputset.InputSet{Entries: entries}, nil
}

// ValidateArgs accumulates alias-check issues for the shared Liquibase path syntax.
func ValidateArgs(args []string, resolver inputset.Resolver, fs inputset.FileSystem) []inputset.UserError {
	issues := make([]inputset.UserError, 0, 2)
	if err := validateSearchOptionShape(args); err != nil {
		return []inputset.UserError{*err}
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--changelog-file" || arg == "--defaults-file":
			if i+1 >= len(args) {
				issues = append(issues, *inputset.Errorf("missing_path_arg", "missing value for %s", arg))
				continue
			}
			if issue, ok := validateDeclaredOperand(arg, args[i+1], resolver, fs); ok {
				issues = append(issues, issue)
			}
			i++
		case arg == "--searchPath" || arg == "--search-path":
			if i+1 >= len(args) {
				issues = append(issues, *inputset.Errorf("missing_path_arg", "missing value for %s", arg))
				continue
			}
			issues = append(issues, validateSearchPath(args[i+1], resolver, fs)...)
			i++
		case strings.HasPrefix(arg, "--changelog-file="):
			if issue, ok := validateDeclaredOperand("--changelog-file", strings.TrimPrefix(arg, "--changelog-file="), resolver, fs); ok {
				issues = append(issues, issue)
			}
		case strings.HasPrefix(arg, "--defaults-file="):
			if issue, ok := validateDeclaredOperand("--defaults-file", strings.TrimPrefix(arg, "--defaults-file="), resolver, fs); ok {
				issues = append(issues, issue)
			}
		case strings.HasPrefix(arg, "--searchPath="):
			issues = append(issues, validateSearchPath(strings.TrimPrefix(arg, "--searchPath="), resolver, fs)...)
		case strings.HasPrefix(arg, "--search-path="):
			issues = append(issues, validateSearchPath(strings.TrimPrefix(arg, "--search-path="), resolver, fs)...)
		}
	}
	if len(issues) == 0 {
		if _, err := CollectInvocationInputs(args, resolver, fs); err != nil {
			var issue *inputset.UserError
			if errors.As(err, &issue) {
				issues = append(issues, *issue)
			} else if errors.Is(err, os.ErrNotExist) {
				issues = append(issues, inputset.UserError{Code: "missing_path", Message: err.Error()})
			} else {
				issues = append(issues, inputset.UserError{Code: "invalid_resource", Message: err.Error()})
			}
		}
	}
	return issues
}

// validateDeclaredOperand validates syntax and explicit defaults coordinates.
// Main resource lookup is deferred until the shared collector has selected its
// roots/defaults; checking it against cwd alone would reject valid aliases.
func validateDeclaredOperand(flag, value string, resolver inputset.Resolver, fs inputset.FileSystem) (inputset.UserError, bool) {
	if strings.TrimSpace(value) == "" {
		return *inputset.Errorf("empty_path", "file path is empty"), true
	}
	if err := validateResourceRef(value); err != nil {
		return inputset.UserError{Code: "unsupported_resource", Message: err.Error()}, true
	}
	if flag == "--changelog-file" {
		return inputset.UserError{}, false
	}
	return validateLocalArg(value, resolver, fs, true)
}

func normalizeFlag(flag string, canonicalSearchPath bool) string {
	if canonicalSearchPath && flag == "--search-path" {
		return "--searchPath"
	}
	return flag
}

func rewriteValue(flag string, value string, resolver inputset.Resolver) (string, error) {
	if flag == "--searchPath" || flag == "--search-path" {
		return rewriteSearchPath(value, resolver)
	}
	if strings.TrimSpace(value) == "" {
		return "", inputset.Errorf("empty_path", "Path is empty")
	}
	if inputset.LooksLikeLiquibaseRemoteRef(value) {
		return value, nil
	}
	resolved, err := resolver.ResolvePath(value)
	if err != nil {
		return "", err
	}
	if flag == "--changelog-file" && !filepath.IsAbs(value) {
		return value, nil
	}
	return resolved, nil
}

func rewriteSearchPath(value string, resolver inputset.Resolver) (string, error) {
	selection := ParseSearchSelection(value)
	switch selection.Mode {
	case "inherit":
		return "", nil
	case "explicit_none":
		return ",", nil
	}
	out := make([]string, 0, len(selection.Roots))
	for _, item := range selection.Roots {
		// Raw URI-preservation helpers do not authorize public collection.
		if inputset.LooksLikeLiquibaseRemoteRef(item) {
			out = append(out, item)
			continue
		}
		path, err := resolveSearchCoordinate(item, resolver)
		if err != nil {
			return "", err
		}
		out = append(out, path)
	}
	return strings.Join(out, ","), nil
}

func collectDeclared(args []string, resolver inputset.Resolver) ([]declaredPath, []string, string, error) {
	if err := validateSearchOptionShape(args); err != nil {
		return nil, nil, "", err
	}
	declared := make([]declaredPath, 0, 2)
	var searchPaths []string
	changelogPath := ""

	appendSearchPaths := func(value string) error {
		parts, err := resolveSearchPathParts(value, resolver)
		if err != nil {
			return err
		}
		searchPaths = parts
		return nil
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--changelog-file" || arg == "--defaults-file":
			if i+1 >= len(args) {
				return nil, nil, "", inputset.Errorf("missing_path_arg", "Missing value for %s", arg)
			}
			value, err := rewriteValue(arg, args[i+1], resolver)
			if err != nil {
				return nil, nil, "", err
			}
			if err := validateResourceRef(value); err != nil {
				return nil, nil, "", err
			}
			declared = append(declared, declaredPath{flag: arg, path: value, operand: value, requireFile: true})
			if arg == "--changelog-file" {
				changelogPath = value
				if !filepath.IsAbs(changelogPath) {
					changelogPath = filepath.Join(resolver.BaseDir, filepath.FromSlash(changelogPath))
				}
			}
			i++
		case arg == "--searchPath" || arg == "--search-path":
			if i+1 >= len(args) {
				return nil, nil, "", inputset.Errorf("missing_path_arg", "Missing value for %s", arg)
			}
			if err := appendSearchPaths(args[i+1]); err != nil {
				return nil, nil, "", err
			}
			i++
		case strings.HasPrefix(arg, "--changelog-file="):
			value, err := rewriteValue("--changelog-file", strings.TrimPrefix(arg, "--changelog-file="), resolver)
			if err != nil {
				return nil, nil, "", err
			}
			if err := validateResourceRef(value); err != nil {
				return nil, nil, "", err
			}
			declared = append(declared, declaredPath{flag: "--changelog-file", path: value, operand: value, requireFile: true})
			changelogPath = value
			if !filepath.IsAbs(changelogPath) {
				changelogPath = filepath.Join(resolver.BaseDir, filepath.FromSlash(changelogPath))
			}
		case strings.HasPrefix(arg, "--defaults-file="):
			value, err := rewriteValue("--defaults-file", strings.TrimPrefix(arg, "--defaults-file="), resolver)
			if err != nil {
				return nil, nil, "", err
			}
			if err := validateResourceRef(value); err != nil {
				return nil, nil, "", err
			}
			declared = append(declared, declaredPath{flag: "--defaults-file", path: value, requireFile: true})
		case strings.HasPrefix(arg, "--searchPath="):
			if err := appendSearchPaths(strings.TrimPrefix(arg, "--searchPath=")); err != nil {
				return nil, nil, "", err
			}
		case strings.HasPrefix(arg, "--search-path="):
			if err := appendSearchPaths(strings.TrimPrefix(arg, "--search-path=")); err != nil {
				return nil, nil, "", err
			}
		}
	}
	return declared, searchPaths, changelogPath, nil
}

func resolveSearchPathParts(value string, resolver inputset.Resolver) ([]string, error) {
	selection := ParseSearchSelection(value)
	if selection.Mode == "inherit" {
		return nil, nil
	}
	out := make([]string, 0, len(selection.Roots))
	for _, item := range selection.Roots {
		if inputset.LooksLikeLiquibaseRemoteRef(item) {
			return nil, inputset.Errorf("unsupported_resource", "external Liquibase search path is unsupported: %s", item)
		}
		path, err := resolveSearchCoordinate(item, resolver)
		if err != nil {
			return nil, err
		}
		out = append(out, path)
	}
	return out, nil
}

type tracker struct {
	fs            inputset.FileSystem
	root          string
	searchPaths   []string
	duplicateMode string
	selectionMode string
	seen          map[string]struct{}
	snapshots     map[string]string
	visitingDirs  map[string]struct{}
}

func (t *tracker) addLeaf(path string, order *[]string) error {
	path = filepath.Clean(path)
	if err := t.validateFile(path); err != nil {
		return err
	}
	if _, ok := t.seen[path]; ok {
		return nil
	}
	t.seen[path] = struct{}{}
	*order = append(*order, path)
	return nil
}

func (t *tracker) collect(path string, order *[]string) error {
	path = filepath.Clean(path)
	if err := t.validateFile(path); err != nil {
		return err
	}
	if _, ok := t.seen[path]; ok {
		return nil
	}
	t.seen[path] = struct{}{}
	*order = append(*order, path)

	content, err := t.fs.ReadFile(path)
	if err != nil {
		return err
	}
	if t.snapshots == nil {
		t.snapshots = make(map[string]string)
	}
	t.snapshots[path] = inputset.HashContent(content)
	refs, err := parseChangelogRefs(path, content)
	if err != nil {
		return err
	}

	changelogDir := filepath.Dir(path)
	for _, ref := range refs.ordered {
		switch {
		case ref.include != nil:
			inc := ref.include
			if err := validateResourceRef(inc.File); err != nil {
				return err
			}
			next, err := t.lookupInclude(changelogDir, inc.File, inc.RelativeToChangelogFile.useChangelogDir())
			if err != nil {
				return err
			}
			if err := t.collect(next, order); err != nil {
				return err
			}
		case ref.includeAll != nil:
			inc := ref.includeAll
			// F06/F11 require the same supported closure for every structured
			// format. A custom Java loader cannot be silently approximated by
			// ordinary directory enumeration (issue173 completion programme).
			if inc.ResourceComparator != "" || inc.Filter != "" {
				return inputset.Errorf("unsupported_resource", "custom Liquibase includeAll loader or ordering is unsupported")
			}
			if err := validateResourceRef(inc.Path); err != nil {
				return err
			}
			dir, err := t.lookupInclude(changelogDir, inc.Path, inc.RelativeToChangelogFile.useChangelogDir())
			if err != nil {
				return err
			}
			if err := t.collectIncludeAll(dir, order); err != nil {
				return err
			}
		case ref.localPath != nil:
			leaf := ref.localPath
			if err := validateResourceRef(leaf.rawPath()); err != nil {
				return err
			}
			next, err := t.lookupInclude(changelogDir, leaf.rawPath(), leaf.RelativeToChangelogFile.useChangelogDir())
			if err != nil {
				return err
			}
			if err := t.addLeaf(next, order); err != nil {
				return err
			}
		}
	}

	return nil
}

// validateFile prevents a path which is absent, non-regular, outside the
// admitted workspace, or an outbound host symlink from entering the manifest.
// The bundle requirements are in docs/architecture/liquibase-container-component-structure.md.
func (t *tracker) validateFile(path string) error {
	if err := t.validateWithinRoot(path); err != nil {
		return err
	}
	info, err := t.fs.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return inputset.Errorf("unsupported_resource", "Liquibase input must be a regular file: %s", path)
	}
	return nil
}

func (t *tracker) validateWithinRoot(path string) error {
	root, err := filepath.Abs(t.root)
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, ok := t.fs.(inputset.OSFileSystem); ok {
		// SP05/SP06: a missing candidate still shares the physical workspace
		// frame. Resolve its existing ancestor before trying the next root.
		root = canonicalSearchBoundary(root)
		abs = canonicalSearchBoundary(abs)
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return inputset.Errorf("outside_workspace", "Liquibase input is outside workspace: %s", path)
	}
	return nil
}

func validateResourceRef(raw string) error {
	value := strings.TrimSpace(raw)
	if value == "" {
		return inputset.Errorf("unsupported_resource", "empty Liquibase resource reference")
	}
	if inputset.LooksLikeLiquibaseRemoteRef(value) || strings.Contains(value, "${") {
		return inputset.Errorf("unsupported_resource", "unsupported Liquibase resource reference: %s", value)
	}
	return nil
}

func (t *tracker) collectIncludeAll(dir string, order *[]string) error {
	if err := t.validateWithinRoot(dir); err != nil {
		return err
	}
	canonicalDir := filepath.Clean(dir)
	if _, ok := t.fs.(inputset.OSFileSystem); ok {
		if resolved, err := filepath.EvalSymlinks(canonicalDir); err == nil {
			canonicalDir = resolved
		}
	}
	if t.visitingDirs == nil {
		t.visitingDirs = make(map[string]struct{})
	}
	if _, active := t.visitingDirs[canonicalDir]; active {
		return inputset.Errorf("circular_include_all", "circular Liquibase includeAll directory: %s", dir)
	}
	t.visitingDirs[canonicalDir] = struct{}{}
	defer delete(t.visitingDirs, canonicalDir)
	entries, err := t.fs.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("includeAll %s: %w", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
			continue
		}
		lower := strings.ToLower(entry.Name())
		if strings.HasSuffix(lower, ".xml") || strings.HasSuffix(lower, ".sql") ||
			strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") ||
			strings.HasSuffix(lower, ".json") {
			names = append(names, entry.Name())
		} else {
			return inputset.Errorf("unsupported_resource", "unclassified Liquibase includeAll entry: %s", filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(dir, name)
		info, err := t.fs.Stat(path)
		if err != nil {
			return err
		}
		if info.IsDir() {
			err = t.collectIncludeAll(path, order)
		} else {
			err = t.collect(path, order)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (t *tracker) resolveIncludePath(changelogDir string, raw string, relativeToChangelog bool) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if inputset.LooksLikeLiquibaseRemoteRef(raw) {
		return ""
	}
	if filepath.IsAbs(raw) {
		return filepath.Clean(raw)
	}
	if relativeToChangelog {
		return filepath.Clean(filepath.Join(changelogDir, filepath.FromSlash(raw)))
	}
	for _, base := range t.searchPaths {
		candidate := filepath.Clean(filepath.Join(base, filepath.FromSlash(raw)))
		if _, err := t.fs.Stat(candidate); err == nil {
			return candidate
		}
	}
	return filepath.Clean(filepath.Join(t.root, filepath.FromSlash(raw)))
}

type changelogRefs struct {
	includes    []includeSpec
	includeAlls []includeAll
	localPaths  []localPathRef
	ordered     []orderedRef
}

type orderedRef struct {
	include    *includeSpec
	includeAll *includeAll
	localPath  *localPathRef
}

func parseChangelogRefs(path string, content []byte) (changelogRefs, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".xml":
		var log xmlChangeLog
		if err := xml.Unmarshal(content, &log); err != nil {
			return changelogRefs{}, fmt.Errorf("parse liquibase changelog %s: %w", path, err)
		}
		ordered, err := parseXMLOrderedRefs(content)
		if err != nil {
			return changelogRefs{}, fmt.Errorf("parse liquibase changelog %s: %w", path, err)
		}
		return changelogRefs{
			includes:    log.Includes,
			includeAlls: log.IncludeAll,
			localPaths:  flattenXMLLocalPathRefs(log.ChangeSets),
			ordered:     ordered,
		}, nil
	case ".yaml", ".yml":
		var log structuredChangeLog
		if err := yaml.Unmarshal(content, &log); err != nil {
			return changelogRefs{}, fmt.Errorf("parse liquibase changelog %s: %w", path, err)
		}
		return changelogRefs{
			includes:    flattenIncludes(log.DatabaseChangeLog),
			includeAlls: flattenIncludeAll(log.DatabaseChangeLog),
			localPaths:  flattenLocalPathRefs(log.DatabaseChangeLog),
			ordered:     orderedStructuredRefs(log.DatabaseChangeLog),
		}, nil
	case ".json":
		var log structuredChangeLog
		if err := json.Unmarshal(content, &log); err != nil {
			return changelogRefs{}, fmt.Errorf("parse liquibase changelog %s: %w", path, err)
		}
		return changelogRefs{
			includes:    flattenIncludes(log.DatabaseChangeLog),
			includeAlls: flattenIncludeAll(log.DatabaseChangeLog),
			localPaths:  flattenLocalPathRefs(log.DatabaseChangeLog),
			ordered:     orderedStructuredRefs(log.DatabaseChangeLog),
		}, nil
	case ".sql":
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(string(content))), "--liquibase formatted sql") {
			return changelogRefs{}, inputset.Errorf("unsupported_changelog", "SQL changelog is not Liquibase formatted SQL: %s", path)
		}
		for _, raw := range strings.Split(string(content), "\n") {
			line := strings.ToLower(strings.TrimSpace(raw))
			if strings.HasPrefix(line, "--include ") || strings.HasPrefix(line, "--includeall ") {
				return changelogRefs{}, inputset.Errorf("unsupported_resource", "formatted SQL includes require unsupported Liquibase Secure features: %s", path)
			}
		}
		return changelogRefs{}, nil
	default:
		return changelogRefs{}, inputset.Errorf("unsupported_changelog", "unsupported Liquibase changelog extension: %s", path)
	}
}

func orderedStructuredRefs(items []changeItem) []orderedRef {
	var result []orderedRef
	for _, item := range items {
		if item.Include != nil {
			result = append(result, orderedRef{include: item.Include})
		}
		if item.IncludeAll != nil {
			result = append(result, orderedRef{includeAll: item.IncludeAll})
		}
		if item.ChangeSet != nil {
			for _, ref := range localPathRefsFromChangeSet(*item.ChangeSet) {
				copy := ref
				result = append(result, orderedRef{localPath: &copy})
			}
		}
	}
	return result
}

func parseXMLOrderedRefs(content []byte) ([]orderedRef, error) {
	decoder := xml.NewDecoder(bytes.NewReader(content))
	var result []orderedRef
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return result, nil
		}
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		attribute := func(name string) string {
			for _, attr := range start.Attr {
				if attr.Name.Local == name {
					return attr.Value
				}
			}
			return ""
		}
		switch start.Name.Local {
		case "include":
			result = append(result, orderedRef{include: &includeSpec{File: attribute("file"), RelativeToChangelogFile: boolish(attribute("relativeToChangelogFile"))}})
		case "includeAll":
			if attribute("resourceComparator") != "" || attribute("filter") != "" {
				return nil, inputset.Errorf("unsupported_resource", "custom Liquibase includeAll loader or ordering is unsupported")
			}
			result = append(result, orderedRef{includeAll: &includeAll{Path: attribute("path"), RelativeToChangelogFile: boolish(attribute("relativeToChangelogFile"))}})
		case "sqlFile", "loadData", "loadUpdateData":
			result = append(result, orderedRef{localPath: &localPathRef{Path: attribute("path"), File: attribute("file"), RelativeToChangelogFile: boolish(attribute("relativeToChangelogFile"))}})
		case "customChange", "customPrecondition":
			return nil, inputset.Errorf("unsupported_resource", "custom Liquibase resource loader is unsupported: %s", start.Name.Local)
		}
	}
}

func parseIncludes(path string, content []byte) ([]includeSpec, []includeAll, error) {
	refs, err := parseChangelogRefs(path, content)
	if err != nil {
		return nil, nil, err
	}
	return refs.includes, refs.includeAlls, nil
}

func flattenIncludes(items []changeItem) []includeSpec {
	out := make([]includeSpec, 0, len(items))
	for _, item := range items {
		if item.Include != nil {
			out = append(out, *item.Include)
		}
	}
	return out
}

func flattenIncludeAll(items []changeItem) []includeAll {
	out := make([]includeAll, 0, len(items))
	for _, item := range items {
		if item.IncludeAll != nil {
			out = append(out, *item.IncludeAll)
		}
	}
	return out
}

func flattenXMLLocalPathRefs(changeSets []xmlChangeSet) []localPathRef {
	out := make([]localPathRef, 0, len(changeSets))
	for _, set := range changeSets {
		out = append(out, set.SQLFiles...)
		out = append(out, set.LoadData...)
		out = append(out, set.LoadUpdateData...)
	}
	return out
}

func flattenLocalPathRefs(items []changeItem) []localPathRef {
	out := make([]localPathRef, 0, len(items))
	for _, item := range items {
		if item.ChangeSet == nil {
			continue
		}
		out = append(out, localPathRefsFromChangeSet(*item.ChangeSet)...)
	}
	return out
}

func localPathRefsFromChangeSet(set changeSetSpec) []localPathRef {
	out := make([]localPathRef, 0, 3+len(set.Changes))
	if set.SQLFile != nil {
		out = append(out, *set.SQLFile)
	}
	if set.LoadData != nil {
		out = append(out, *set.LoadData)
	}
	if set.LoadUpdateData != nil {
		out = append(out, *set.LoadUpdateData)
	}
	for _, change := range set.Changes {
		if change.SQLFile != nil {
			out = append(out, *change.SQLFile)
		}
		if change.LoadData != nil {
			out = append(out, *change.LoadData)
		}
		if change.LoadUpdateData != nil {
			out = append(out, *change.LoadUpdateData)
		}
	}
	return out
}

func validateSearchPath(value string, resolver inputset.Resolver, fs inputset.FileSystem) []inputset.UserError {
	parts := ParseSearchSelection(value).Roots
	issues := make([]inputset.UserError, 0, len(parts))
	for _, part := range parts {
		if inputset.LooksLikeLiquibaseRemoteRef(part) {
			issues = append(issues, *inputset.Errorf("unsupported_resource", "external Liquibase search path is unsupported: %s", part))
			continue
		}
		path, err := resolveSearchCoordinate(part, resolver)
		if err != nil {
			var issue *inputset.UserError
			if errors.As(err, &issue) {
				issues = append(issues, *issue)
			} else {
				issues = append(issues, inputset.UserError{Code: "invalid_path", Message: err.Error()})
			}
			continue
		}
		if info, err := fs.Stat(path); err != nil {
			code := "invalid_resource"
			if errors.Is(err, os.ErrNotExist) {
				code = "missing_path"
			}
			issues = append(issues, *inputset.Errorf(code, "referenced search root unavailable: %s: %v", part, err))
		} else if !info.IsDir() {
			issues = append(issues, *inputset.Errorf("expected_directory", "Liquibase search root must be a directory: %s", part))
		}
	}
	return issues
}

func validateLocalArg(value string, resolver inputset.Resolver, fs inputset.FileSystem, requireFile bool) (inputset.UserError, bool) {
	cleaned := strings.TrimSpace(value)
	if cleaned == "" {
		return *inputset.Errorf("empty_path", "file path is empty"), true
	}
	if inputset.LooksLikeLiquibaseRemoteRef(cleaned) {
		return inputset.UserError{}, false
	}
	resolved, err := resolver.ResolvePath(cleaned)
	if err != nil {
		if issue, ok := err.(*inputset.UserError); ok {
			return *issue, true
		}
		return inputset.UserError{Code: "invalid_path", Message: err.Error()}, true
	}
	info, err := fs.Stat(resolved)
	if err != nil {
		return *inputset.Errorf("missing_path", "referenced path not found: %s", cleaned), true
	}
	if requireFile && info.IsDir() {
		return *inputset.Errorf("expected_file", "referenced path must be a file: %s", cleaned), true
	}
	return inputset.UserError{}, false
}
