package prepare

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sqlrs/engine-local/internal/prepare/searchbinding"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// liquibaseViewSource is an invocation-local coordinate map. Its host anchor
// is never a mount unless it was already an admitted input root, and never
// enters saved JSON or fingerprints. See search-path amendment §§1,4.
type liquibaseViewSource struct {
	name   string
	anchor string
}

// projectLiquibaseSearchView gives overlapping roots one coherent logical tree
// rather than discovery-order pathN names. Separate filesystem volumes form
// separate sources, ordered by effective root declaration, not flag spelling.
// Only the existing input roots are retained; a common ancestor is never added
// as a new host mount or lookup root.
func projectLiquibaseSearchView(result *liquibasePrepared, original, bound []string) error {
	var extra []string
	for _, mount := range result.mounts {
		extra = append(extra, mount.HostPath)
	}
	sources, err := newLiquibaseViewSources(result.workDir, result.searchPaths, extra)
	if err != nil {
		return err
	}
	coordinate := sources.coordinate
	container := func(host string) (string, error) {
		source, rel, err := coordinate(host)
		return path.Join("/sqlrs/view", source, rel), err
	}
	return projectLiquibaseMappedView(result, original, bound, coordinate, container)
}

// liquibaseViewSources is reused when verifying saved selection against
// captured defaults. Recomputing coordinates performs no host-file lookup.
type liquibaseViewSources map[string]*liquibaseViewSource

func newLiquibaseViewSources(cwd string, roots, extra []string) (liquibaseViewSources, error) {
	volume := func(p string) string { return strings.ToLower(filepath.VolumeName(p)) }
	// The initial project source cannot fail; later additions may reject incompatible frames (UC15).
	sources := map[string]*liquibaseViewSource{
		volume(cwd): {name: "project", anchor: filepath.Clean(cwd)},
	}
	add := func(p string) error {
		key := volume(p)
		if source := sources[key]; source != nil {
			for {
				rel, err := filepath.Rel(source.anchor, p)
				if err != nil {
					return err
				}
				if rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					break
				}
				parent := filepath.Dir(source.anchor)
				if parent == source.anchor {
					return fmt.Errorf("incompatible Liquibase source coordinates")
				}
				source.anchor = parent
			}
			return nil
		}
		name := fmt.Sprintf("external%d", len(sources))
		sources[key] = &liquibaseViewSource{name: name, anchor: filepath.Clean(p)}
		return nil
	}
	// searchPaths preserve effective declared order, including repeats.
	for _, root := range roots {
		if err := add(root); err != nil {
			return nil, err
		}
	}
	for _, dir := range extra {
		if err := add(dir); err != nil {
			return nil, err
		}
	}
	return liquibaseViewSources(sources), nil
}

// coordinate maps an already bound host coordinate to portable source space.
func (sources liquibaseViewSources) coordinate(host string) (string, string, error) {
	source := sources[strings.ToLower(filepath.VolumeName(host))]
	if source == nil {
		return "", "", fmt.Errorf("missing Liquibase source coordinates")
	}
	rel, err := filepath.Rel(source.anchor, host)
	if err != nil {
		return "", "", err
	}
	return source.name, filepath.ToSlash(rel), nil
}

// projectLiquibaseMappedView applies one coordinate map to arguments, mount
// coverage and resource bindings without adding a physical ancestor mount.
func projectLiquibaseMappedView(result *liquibasePrepared, original, bound []string, coordinate func(string) (string, string, error), container func(string) (string, error)) error {
	oldMounts := append([]engineRuntime.Mount(nil), result.mounts...)
	project := func(value string) (string, error) {
		for _, mount := range oldMounts {
			if value != mount.ContainerPath && !strings.HasPrefix(value, mount.ContainerPath+"/") {
				continue
			}
			rel := strings.TrimPrefix(strings.TrimPrefix(value, mount.ContainerPath), "/")
			return container(filepath.Join(mount.HostPath, filepath.FromSlash(rel)))
		}
		return "", fmt.Errorf("unbound Liquibase source projection")
	}
	args := append([]string(nil), result.normalizedArgs...)
	for i := 0; i < len(args); i++ {
		name, value, equals := strings.Cut(args[i], "=")
		if name != "--defaults-file" && !isSearchPathFlag(name) {
			if !equals && isLiquibaseFlagWithValue(name) && i+1 < len(args) {
				i++
			}
			continue
		}
		index := i
		if !equals {
			i++
			value = args[i]
		}
		if value != "," {
			values := []string{value}
			if isSearchPathFlag(name) {
				values = strings.Split(value, ",")
			}
			for j, v := range values {
				mapped, err := project(v)
				if err != nil {
					return err
				}
				values[j] = mapped
			}
			value = strings.Join(values, ",")
		}
		if equals {
			args[index] = name + "=" + value
		} else {
			args[i] = value
		}
	}
	work, err := project(result.containerWorkDir)
	if err != nil {
		return err
	}
	// Remove only redundant nested mounts; their bytes remain available from
	// the exact same admitted ancestor. Do not create a broad ancestor mount.
	var mounts []engineRuntime.Mount
	for i, mount := range oldMounts {
		covered := false
		for j, other := range oldMounts {
			if i == j {
				continue
			}
			rel, err := filepath.Rel(other.HostPath, mount.HostPath)
			if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && (rel != "." || j < i) {
				covered = true
				break
			}
		}
		if covered {
			continue
		}
		mapped, err := container(mount.HostPath)
		if err != nil {
			return err
		}
		mounts = append(mounts, engineRuntime.Mount{HostPath: mount.HostPath, ContainerPath: mapped, ReadOnly: true})
	}
	sort.Slice(mounts, func(i, j int) bool { return mounts[i].ContainerPath < mounts[j].ContainerPath })
	binding := &searchbinding.Binding{Mode: "inherit", Roots: []searchbinding.Root{}, Resources: []searchbinding.Resource{}}
	search, _ := liquibaseFileOperand(bound, "--search-path", "--searchPath")
	if search != "" {
		binding.Mode = "explicit_none"
		if len(result.searchPaths) > 0 {
			binding.Mode = "explicit_roots"
		}
		for _, root := range result.searchPaths {
			source, rel, err := coordinate(root)
			if err != nil {
				return err
			}
			binding.Roots = append(binding.Roots, searchbinding.Root{Source: source, Path: rel})
		}
	}
	if main, found := liquibaseFileOperand(bound, "--changelog-file"); found {
		name, _ := liquibaseFileOperand(args, "--changelog-file")
		_, rel, err := coordinate(main)
		if err != nil {
			return err
		}
		raw, _ := liquibaseFileOperand(original, "--changelog-file")
		resource := searchbinding.Resource{OperandKind: "relative_resource", ResourceName: name, Path: rel}
		if filepath.IsAbs(raw) {
			resource.OperandKind = "absolute_coordinate"
		}
		if binding.Mode == "explicit_roots" {
			for i, root := range result.searchPaths {
				if filepath.Clean(filepath.Join(root, filepath.FromSlash(name))) == filepath.Clean(main) {
					index := i
					resource.RootIndex = &index
					break
				}
			}
			if resource.RootIndex == nil {
				return fmt.Errorf("main resource has no selected Liquibase root")
			}
		}
		binding.Resources = append(binding.Resources, resource)
	}
	result.normalizedArgs = args
	result.argsNormalized = strings.Join(result.normalizedArgs, " ")
	result.mounts, result.containerWorkDir, result.searchBinding = mounts, work, binding
	return nil
}

// liquibaseFileOperand reads a validated file option without consulting a
// filesystem or losing significant whitespace/empty operand distinctions.
func liquibaseFileOperand(args []string, names ...string) (string, bool) {
	for i := 0; i < len(args); i++ {
		name, value, equals := strings.Cut(args[i], "=")
		for _, candidate := range names {
			if name == candidate {
				if !equals {
					if i+1 >= len(args) {
						return "", false
					}
					value = args[i+1]
				}
				return value, true
			}
		}
		if !equals && isLiquibaseFlagWithValue(name) && i+1 < len(args) {
			i++
		}
	}
	return "", false
}
