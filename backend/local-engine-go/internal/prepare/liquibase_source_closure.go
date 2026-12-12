package prepare

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/searchbinding"
)

// liquibaseSourceClosure is an invocation-local read plan, never an admission,
// lease or cleanup authority. Requirements: issue173-engine-source-capture-
// proposal-2026-12-06.md. Logical ancestors grant no host enumeration permission.
type liquibaseSourceClosure struct {
	ctx                context.Context
	host               func(string) (string, error)
	originalCoordinate func(string) (string, error)
	allowed            []string
	defaults           string
	roots              []string
	files              map[string]inputbundle.SelectedFile
	directories        map[string]bool
	observations       map[string]os.FileInfo
	listings           map[string][]string
	visited            map[string]bool
	activeDirs         map[string]bool
	duplicateError     bool
	duplicateFailure   bool
}

// collectLiquibaseSourceClosure uses the frozen prepared binding. Defaults bytes
// are captured, but cannot select new roots between preparation and admission.
// A nonempty materialized path selects captured bytes only, never host sources.
func collectLiquibaseSourceClosure(ctx context.Context, p preparedRequest, materialized string) (*liquibaseSourceClosure, error) {
	b := p.liquibaseSearchBinding
	if b == nil {
		return nil, searchbinding.ErrInvalid
	}
	logical := func(container string) (string, error) {
		const prefix = "/sqlrs/view/"
		if !strings.HasPrefix(container, prefix) {
			return "", searchbinding.ErrInvalid
		}
		v := strings.TrimPrefix(container, prefix)
		if v == "" || path.Clean(v) != v || strings.Contains(v, "\\") || strings.HasPrefix(v, "../") {
			return "", searchbinding.ErrInvalid
		}
		return v, nil
	}
	work, err := logical(p.liquibaseContainerWorkDir)
	if err != nil {
		return nil, err
	}
	c := &liquibaseSourceClosure{ctx: ctx, allowed: []string{work}, files: map[string]inputbundle.SelectedFile{}, directories: map[string]bool{}, observations: map[string]os.FileInfo{}, listings: map[string][]string{}, visited: map[string]bool{}, activeDirs: map[string]bool{}, duplicateError: true}
	c.host = func(name string) (string, error) {
		if materialized != "" {
			return filepath.Join(materialized, filepath.FromSlash(name)), nil
		}
		for _, mount := range p.liquibaseMounts {
			base, err := logical(mount.ContainerPath)
			if err != nil {
				return "", err
			}
			if name == base || strings.HasPrefix(name, base+"/") {
				return filepath.Join(mount.HostPath, filepath.FromSlash(strings.TrimPrefix(strings.TrimPrefix(name, base), "/"))), nil
			}
		}
		return "", fmt.Errorf("unmapped Liquibase source")
	}
	for _, root := range b.Roots {
		c.roots = append(c.roots, path.Join(root.Source, root.Path))
		c.allowed = append(c.allowed, path.Join(root.Source, root.Path))
	}
	if b.Mode == "inherit" {
		c.roots = []string{work}
	}
	defaults, explicit, err := projectDefaultsPath(p.normalizedArgs, p.liquibaseContainerWorkDir)
	if err != nil {
		return nil, err
	}
	if defaults != "" {
		c.defaults, err = logical(defaults)
		if err != nil {
			return nil, err
		}
	}
	for _, dir := range append([]string{work}, c.roots...) {
		info, err := c.observe(dir)
		if err != nil || info == nil || !info.IsDir() {
			return nil, fmt.Errorf("required Liquibase view directory unavailable: %w", err)
		}
		c.addDirectory(dir)
	}
	properties := map[string]string{}
	if c.defaults != "" {
		info, err := c.observe(c.defaults)
		if err != nil {
			return nil, err
		}
		if info != nil {
			data, err := c.read(c.defaults)
			if err != nil {
				return nil, err
			}
			props, err := effectiveconfig.ParseFileBearingProperties(bytes.NewReader(data))
			if err != nil {
				return nil, err
			}
			properties = props
			for _, key := range []string{"liquibase.duplicateFileMode", "duplicateFileMode"} {
				if v := strings.TrimSpace(props[key]); v != "" {
					c.duplicateError = strings.EqualFold(v, "ERROR")
					break
				}
			}
		} else if explicit {
			return nil, fmt.Errorf("explicit Liquibase defaults unavailable")
		}
	}
	// Embedded absolute coordinates are projected lexically. Restored callers
	// derive the same map from captured settings already verified by bind; this
	// does not change c.roots or open an original client path.
	if materialized != "" {
		coordinates, err := liquibaseCapturedSourceCoordinates(p, properties)
		if err != nil {
			return nil, err
		}
		c.originalCoordinate = func(raw string) (string, error) {
			source, relative, err := coordinates.coordinate(raw)
			return path.Join(source, relative), err
		}
	} else {
		c.originalCoordinate = func(raw string) (string, error) {
			for _, mount := range p.liquibaseMounts {
				relative, err := filepath.Rel(mount.HostPath, raw)
				if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
					base, err := logical(mount.ContainerPath)
					return path.Join(base, filepath.ToSlash(relative)), err
				}
			}
			return "", fmt.Errorf("absolute Liquibase reference outside admitted source coordinates")
		}
	}
	for _, resource := range b.Resources {
		matches, err := c.lookup("", resource.ResourceName, false)
		if err != nil {
			return nil, err
		}
		source := strings.Split(work, "/")[0]
		if resource.RootIndex != nil {
			if *resource.RootIndex < 0 || *resource.RootIndex >= len(b.Roots) {
				return nil, searchbinding.ErrInvalid
			}
			source = b.Roots[*resource.RootIndex].Source
		}
		if matches[0] != path.Join(source, resource.Path) {
			return nil, searchbinding.ErrInvalid
		}
		if err := c.captureMatches(matches, true); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *liquibaseSourceClosure) addDirectory(dir string) {
	for dir != "." && dir != "" && dir != "/" {
		c.directories[dir] = true
		dir = path.Dir(dir)
	}
}

// source checks containment and all physical path components before any read.
// A missing lookup candidate still checks its existing ancestors for symlinks.
func (c *liquibaseSourceClosure) source(name string) (string, error) {
	if err := c.ctx.Err(); err != nil {
		return "", err
	}
	if name == "" || path.Clean(name) != name || path.IsAbs(name) || strings.ContainsAny(name, "\\:\x00") || strings.HasPrefix(name, "../") {
		return "", searchbinding.ErrInvalid
	}
	allowed := name == c.defaults
	for _, root := range c.allowed {
		allowed = allowed || name == root || strings.HasPrefix(name, root+"/")
	}
	if !allowed {
		return "", fmt.Errorf("Liquibase reference escapes admitted roots")
	}
	host, err := c.host(name)
	if err != nil {
		return "", err
	}
	for current := host; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("Liquibase source contains symlink")
		}
		if filepath.Dir(current) == current {
			break
		}
	}
	return host, nil
}

func (c *liquibaseSourceClosure) observe(name string) (os.FileInfo, error) {
	host, err := c.source(name)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(host)
	if os.IsNotExist(err) {
		info = nil
		err = nil
	}
	if err != nil {
		return nil, err
	}
	if old, found := c.observations[name]; found {
		if !sameLiquibaseSource(old, info) {
			return nil, fmt.Errorf("Liquibase lookup changed during capture")
		}
	} else {
		c.observations[name] = info
	}
	return info, nil
}

func sameLiquibaseSource(a, b os.FileInfo) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return os.SameFile(a, b) && a.Mode() == b.Mode() && (a.IsDir() || a.Size() == b.Size() && a.ModTime().Equal(b.ModTime()))
}

func liquibaseSourceHash(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func (c *liquibaseSourceClosure) read(name string) ([]byte, error) {
	info, err := c.observe(name)
	if err != nil {
		return nil, err
	}
	if info == nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("Liquibase source is not a regular file")
	}
	host, err := c.source(name)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(host)
	if err != nil {
		return nil, err
	}
	digest := liquibaseSourceHash(data)
	if previous, found := c.files[name]; found && previous.ExpectedDigest != digest {
		return nil, fmt.Errorf("Liquibase source changed during collection")
	}
	if _, err := c.observe(name); err != nil {
		return nil, err
	}
	c.files[name] = inputbundle.SelectedFile{File: inputbundle.File{Path: name, Source: host}, ExpectedDigest: digest}
	c.addDirectory(path.Dir(name))
	return data, nil
}

// lookup retains all native duplicate candidates and observes misses as well as
// hits. Explicit roots never acquire cwd as an additional lookup fallback.
func (c *liquibaseSourceClosure) lookup(parent, raw string, relative bool) ([]string, error) {
	if raw == "" || looksLikeRemoteRef(raw) || strings.Contains(raw, "${") {
		return nil, fmt.Errorf("unsupported Liquibase resource reference")
	}
	if filepath.IsAbs(raw) || path.IsAbs(raw) {
		var coordinate string
		if strings.HasPrefix(raw, "/sqlrs/view/") {
			coordinate = strings.TrimPrefix(raw, "/sqlrs/view/")
		} else {
			var err error
			coordinate, err = c.originalCoordinate(raw)
			if err != nil {
				return nil, err
			}
		}
		bound := false
		for _, root := range c.roots {
			if coordinate == root || strings.HasPrefix(coordinate, root+"/") {
				raw = strings.TrimPrefix(strings.TrimPrefix(coordinate, root), "/")
				if raw == "" {
					raw = "."
				}
				bound = true
				break
			}
		}
		if !bound {
			return nil, fmt.Errorf("absolute Liquibase reference outside selected roots")
		}
		relative = false
	}
	raw = strings.ReplaceAll(raw, "\\", "/")
	bases := c.roots
	if relative {
		bases = []string{parent}
	}
	var matches []string
	seen := map[string]bool{}
	for _, base := range bases {
		name := path.Join(base, raw)
		if !relative && name != base && !strings.HasPrefix(name, base+"/") {
			return nil, fmt.Errorf("Liquibase lookup escapes selected root")
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		info, err := c.observe(name)
		if err != nil {
			return nil, err
		}
		if info != nil {
			matches = append(matches, name)
		}
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("Liquibase resource not found in selected roots")
	}
	return matches, nil
}

func (c *liquibaseSourceClosure) captureMatches(matches []string, changelog bool) error {
	// Once ERROR has an actual duplicate, native lookup owns the failure.
	// Retain every matching file, but do not replace that required outcome by
	// parsing unrelated later graph branches (including includeAll entries).
	if c.duplicateError && len(matches) > 1 {
		c.duplicateFailure = true
	}

	for i, name := range matches {
		// Native ERROR owns ambiguous resource failure. Do not parse a duplicate
		// as a substitute failure, or discard the other matching resource bytes.
		parse := changelog && !c.duplicateFailure && (len(matches) == 1 || i == 0)
		if parse {
			if err := c.collect(name); err != nil {
				return err
			}
		} else {
			if _, err := c.read(name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *liquibaseSourceClosure) collect(name string) error {
	if c.visited[name] {
		return nil
	}
	c.visited[name] = true
	data, err := c.read(name)
	if err != nil {
		return err
	}
	refs, err := parseLiquibaseSourceRefs(name, data)
	if err != nil {
		return err
	}
	for _, ref := range refs {
		if c.duplicateFailure {
			return nil
		}
		matches, err := c.lookup(path.Dir(name), ref.name, ref.relative)
		if err != nil {
			return err
		}
		if ref.directory {
			// includeAll enumerates relevant directories, rather than copying roots.
			if err := c.collectDirectories(matches); err != nil {
				return err
			}
		} else if err := c.captureMatches(matches, ref.changelog); err != nil {
			return err
		}
	}
	return nil
}

func (c *liquibaseSourceClosure) list(dir string) ([]string, error) {
	info, err := c.observe(dir)
	if err != nil {
		return nil, err
	}
	if info == nil || !info.IsDir() {
		return nil, fmt.Errorf("Liquibase includeAll is not a directory")
	}
	host, err := c.source(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(host)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("Liquibase includeAll contains symlink")
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

// collectDirectories merges ordered includeAll roots by relative resource name.
// This preserves native duplicate policy instead of independently parsing a
// duplicate that the native accessor must reject or ignore.
func (c *liquibaseSourceClosure) collectDirectories(dirs []string) error {
	children := map[string][]string{}
	for _, dir := range dirs {
		if c.activeDirs[dir] {
			return fmt.Errorf("circular Liquibase includeAll")
		}
		c.activeDirs[dir] = true
		defer delete(c.activeDirs, dir)
		names, err := c.list(dir)
		if err != nil {
			return err
		}
		c.listings[dir] = names
		c.addDirectory(dir)
		for _, name := range names {
			children[name] = append(children[name], path.Join(dir, name))
		}
	}
	names := make([]string, 0, len(children))
	for name := range children {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if c.duplicateFailure {
			return nil
		}
		matches := children[name]
		directory := false
		for i, logical := range matches {
			info, err := c.observe(logical)
			if err != nil {
				return err
			}
			if info == nil {
				return fmt.Errorf("Liquibase includeAll entry disappeared")
			}
			if i == 0 {
				directory = info.IsDir()
			} else if directory != info.IsDir() {
				return fmt.Errorf("Liquibase includeAll file/directory collision")
			}
		}
		if directory {
			if err := c.collectDirectories(matches); err != nil {
				return err
			}
		} else if err := c.captureMatches(matches, true); err != nil {
			return err
		}
	}
	return nil
}

func (c *liquibaseSourceClosure) selected() ([]inputbundle.SelectedFile, []string) {
	files := make([]inputbundle.SelectedFile, 0, len(c.files))
	dirs := make([]string, 0, len(c.directories))
	for _, file := range c.files {
		files = append(files, file)
	}
	for dir := range c.directories {
		dirs = append(dirs, dir)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	sort.Strings(dirs)
	return files, dirs
}

// recheck refuses changed candidates, selected bytes and includeAll listings
// after CAS publication and before the existing atomic queue admission.
func (c *liquibaseSourceClosure) recheck() error {
	for name := range c.observations {
		if _, err := c.observe(name); err != nil {
			return err
		}
	}
	for name, expected := range c.files {
		data, err := c.read(name)
		if err != nil || liquibaseSourceHash(data) != expected.ExpectedDigest {
			return fmt.Errorf("Liquibase selected source changed: %w", err)
		}
	}
	for dir, before := range c.listings {
		after, err := c.list(dir)
		if err != nil || !reflect.DeepEqual(before, after) {
			return fmt.Errorf("Liquibase includeAll listing changed: %w", err)
		}
	}
	return c.ctx.Err()
}

// verifyCapturedLiquibaseSourceClosure recomputes from the owned CAS copy only.
// No host source read, new durable owner or image effect is permitted here.
func verifyCapturedLiquibaseSourceClosure(ctx context.Context, p preparedRequest, root string, manifest inputbundle.Manifest) error {
	c, err := collectLiquibaseSourceClosure(ctx, p, root)
	if err != nil {
		return err
	}
	files, dirs := c.selected()
	if len(files) != len(manifest.Files) || !reflect.DeepEqual(dirs, manifest.Directories) {
		return fmt.Errorf("captured Liquibase closure differs from manifest")
	}
	actual := map[string]inputbundle.Entry{}
	for _, entry := range manifest.Files {
		actual[entry.Path] = entry
	}
	for _, file := range files {
		entry, found := actual[file.Path]
		if !found || entry.Digest != file.ExpectedDigest {
			return fmt.Errorf("captured Liquibase file differs from manifest")
		}
	}
	return c.recheck()
}

// liquibaseCapturedSourceCoordinates reconstructs only lexical source anchors.
// Frozen lookup roots still come from the saved binding; captured settings have
// already been checked by verifyCapturedLiquibaseSearch before bind calls this.
func liquibaseCapturedSourceCoordinates(p preparedRequest, properties map[string]string) (liquibaseViewSources, error) {
	value, _ := liquibaseFileOperand(p.request.LiquibaseArgs, "--search-path", "--searchPath")
	if value == "" {
		value = effectiveconfig.SelectedSearchPath(properties)
	}
	var roots, extra []string
	for _, token := range liquibaseSearchElements(value) {
		if looksLikeRemoteRef(token) {
			return nil, searchbinding.ErrInvalid
		}
		if !filepath.IsAbs(token) {
			token = filepath.Join(p.request.WorkDir, token)
		}
		roots = append(roots, filepath.Clean(token))
	}
	if defaults, found := liquibaseFileOperand(p.request.LiquibaseArgs, "--defaults-file"); found {
		if !filepath.IsAbs(defaults) {
			defaults = filepath.Join(p.request.WorkDir, defaults)
		}
		extra = append(extra, filepath.Dir(defaults))
	}
	return newLiquibaseViewSources(p.request.WorkDir, roots, extra)
}
