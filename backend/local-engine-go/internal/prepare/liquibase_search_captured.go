package prepare

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
	"github.com/sqlrs/engine-local/internal/prepare/searchbinding"
)

// verifyCapturedLiquibaseSearch derives effective selection afresh from admitted
// defaults and the saved declaration. Host coordinates are only lexical inputs:
// this verifier never reopens a client directory or consults current cwd. A
// mismatch refuses binding before runner resolution/planning (SP11/SP17).
func verifyCapturedLiquibaseSearch(properties map[string]string, prepared preparedRequest) error {
	binding := prepared.liquibaseSearchBinding
	if binding == nil || !filepath.IsAbs(prepared.request.WorkDir) {
		return searchbinding.ErrInvalid
	}
	value, _ := liquibaseFileOperand(prepared.request.LiquibaseArgs, "--search-path", "--searchPath")
	if value == "" {
		value = effectiveconfig.SelectedSearchPath(properties)
	}
	mode := "inherit"
	var roots []string
	if value != "" {
		mode = "explicit_none"
		for _, token := range liquibaseSearchElements(value) {
			if looksLikeRemoteRef(token) {
				return searchbinding.ErrInvalid
			}
			if !filepath.IsAbs(token) {
				token = filepath.Join(prepared.request.WorkDir, token)
			}
			roots = append(roots, filepath.Clean(token))
		}
		if len(roots) > 0 {
			mode = "explicit_roots"
		}
	}
	if binding.Mode != mode || len(binding.Roots) != len(roots) {
		return searchbinding.ErrInvalid
	}
	var extra []string
	if defaults, explicit := liquibaseFileOperand(prepared.request.LiquibaseArgs, "--defaults-file"); explicit {
		if defaults == "" || looksLikeRemoteRef(defaults) {
			return searchbinding.ErrInvalid
		}
		if !filepath.IsAbs(defaults) {
			defaults = filepath.Join(prepared.request.WorkDir, defaults)
		}
		extra = append(extra, filepath.Dir(defaults))
	}
	sources, err := newLiquibaseViewSources(prepared.request.WorkDir, roots, extra)
	if err != nil {
		return err
	}
	workSource, workPath, err := sources.coordinate(prepared.request.WorkDir)
	if err != nil || path.Join("/sqlrs/view", workSource, workPath) != prepared.liquibaseContainerWorkDir {
		return searchbinding.ErrInvalid
	}
	for i, root := range roots {
		source, rel, err := sources.coordinate(root)
		if err != nil || binding.Roots[i] != (searchbinding.Root{Source: source, Path: rel}) {
			return searchbinding.ErrInvalid
		}
	}
	main, found := liquibaseFileOperand(prepared.request.LiquibaseArgs, "--changelog-file", "--changeLogFile", "--changelogFile")
	if !found {
		main = effectiveconfig.SelectedChangelogFile(properties)
	}
	if main == "" || looksLikeRemoteRef(main) {
		return searchbinding.ErrInvalid
	}
	projected, _ := liquibaseFileOperand(prepared.normalizedArgs, "--changelog-file", "--changeLogFile", "--changelogFile")
	if !filepath.IsAbs(main) {
		for _, resource := range binding.Resources {
			if resource.ResourceName == projected && (resource.OperandKind != "relative_resource" || resource.ResourceName != strings.ReplaceAll(main, `\`, "/")) {
				return searchbinding.ErrInvalid
			}
		}
	} else {
		source, rel, err := sources.coordinate(main)
		if err != nil {
			return searchbinding.ErrInvalid
		}
		for _, resource := range binding.Resources {
			if resource.ResourceName != projected {
				continue
			}
			if resource.OperandKind != "absolute_coordinate" || resource.Path != rel {
				return searchbinding.ErrInvalid
			}
			if resource.RootIndex != nil {
				if *resource.RootIndex < 0 || *resource.RootIndex >= len(binding.Roots) || binding.Roots[*resource.RootIndex].Source != source {
					return searchbinding.ErrInvalid
				}
			} else if source != workSource {
				return searchbinding.ErrInvalid
			}
		}
	}
	return nil
}
