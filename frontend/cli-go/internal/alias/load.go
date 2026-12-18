package alias

import (
	"fmt"
	"sort"
	"strings"

	"github.com/sqlrs/cli/internal/cli/runkind"
	"github.com/sqlrs/cli/internal/inputset"
	"gopkg.in/yaml.v3"
)

// LoadTarget loads and validates one execution-facing alias definition using
// the canonical alias-package schema rules.
func LoadTarget(target Target) (Definition, error) {
	return LoadTargetWithFS(target, inputset.OSFileSystem{})
}

// LoadTargetWithFS loads and validates one execution-facing alias definition
// against the supplied filesystem so ref-backed execution can reuse the same
// loader as live-host execution and inspection.
func LoadTargetWithFS(target Target, fs inputset.FileSystem) (Definition, error) {
	class := normalizeClass(target.Class)
	if class == "" {
		return Definition{}, fmt.Errorf("alias class is required")
	}
	switch class {
	case ClassPrepare:
		return loadPrepareAliasWithFS(target.Path, fs)
	case ClassRun:
		return loadRunAliasWithFS(target.Path, fs)
	default:
		return Definition{}, fmt.Errorf("alias class is required")
	}
}

func loadPrepareAlias(path string) (Definition, error) {
	return loadPrepareAliasWithFS(path, inputset.OSFileSystem{})
}

func loadPrepareAliasWithFS(path string, fs inputset.FileSystem) (Definition, error) {
	def, err := loadDefinition(path, ClassPrepare, fs)
	if err != nil {
		return Definition{}, err
	}
	def.Class = ClassPrepare
	switch def.Kind {
	case "":
		return Definition{}, userErrorf("prepare alias kind is required")
	case "psql", "lb":
	default:
		return Definition{}, userErrorf("unknown prepare alias kind: %s", def.Kind)
	}
	if len(def.Args) == 0 {
		return Definition{}, userErrorf("prepare alias args are required")
	}
	if len(def.Params) > 0 && def.Kind != "psql" {
		return Definition{}, userErrorf("params are only supported for psql prepare aliases")
	}
	return def, nil
}

func loadRunAlias(path string) (Definition, error) {
	return loadRunAliasWithFS(path, inputset.OSFileSystem{})
}

func loadRunAliasWithFS(path string, fs inputset.FileSystem) (Definition, error) {
	def, err := loadDefinition(path, ClassRun, fs)
	if err != nil {
		return Definition{}, err
	}
	def.Class = ClassRun
	switch def.Kind {
	case "":
		return Definition{}, userErrorf("run alias kind is required")
	default:
		if !runkind.IsKnown(def.Kind) {
			return Definition{}, userErrorf("unknown run alias kind: %s", def.Kind)
		}
	}
	if strings.TrimSpace(def.Image) != "" {
		return Definition{}, userErrorf("run alias does not support image")
	}
	if len(def.Params) > 0 {
		return Definition{}, userErrorf("run alias does not support params")
	}
	if len(def.Args) == 0 {
		return Definition{}, userErrorf("run alias args are required")
	}
	return def, nil
}

func loadDefinition(path string, class Class, fs inputset.FileSystem) (Definition, error) {
	data, err := fs.ReadFile(path)
	if err != nil {
		return Definition{}, err
	}
	var payload struct {
		Kind   string               `yaml:"kind"`
		Image  string               `yaml:"image"`
		Args   []string             `yaml:"args"`
		Params map[string]paramYAML `yaml:"params"`
	}
	if err := yaml.Unmarshal(data, &payload); err != nil {
		switch normalizeClass(class) {
		case ClassPrepare:
			return Definition{}, userErrorf("read prepare alias: %v", err)
		case ClassRun:
			return Definition{}, userErrorf("read run alias: %v", err)
		default:
			return Definition{}, err
		}
	}
	return Definition{
		Kind:   strings.ToLower(strings.TrimSpace(payload.Kind)),
		Image:  strings.TrimSpace(payload.Image),
		Args:   payload.Args,
		Params: paramsFromYAML(payload.Params),
	}, nil
}

// paramYAML is the YAML form of one declared parameter. Scalars that may be
// written as numbers (default, min, max) are kept as nodes so the literal text
// survives, for example `default: 0.20`.
type paramYAML struct {
	Type     string    `yaml:"type"`
	Required bool      `yaml:"required"`
	Default  yaml.Node `yaml:"default"`
	Impact   string    `yaml:"impact"`
	Secret   bool      `yaml:"secret"`
	Values   []string  `yaml:"values"`
	Min      yaml.Node `yaml:"min"`
	Max      yaml.Node `yaml:"max"`
}

// paramsFromYAML turns the `params:` mapping into a list sorted by name, so the
// declaration order never depends on map iteration.
func paramsFromYAML(in map[string]paramYAML) []Param {
	if len(in) == 0 {
		return nil
	}
	names := make([]string, 0, len(in))
	for name := range in {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]Param, 0, len(names))
	for _, name := range names {
		p := in[name]
		out = append(out, Param{
			Name:     name,
			Type:     strings.ToLower(strings.TrimSpace(p.Type)),
			Required: p.Required,
			Default:  scalarText(p.Default),
			Impact:   strings.ToLower(strings.TrimSpace(p.Impact)),
			Secret:   p.Secret,
			Values:   p.Values,
			Min:      scalarText(p.Min),
			Max:      scalarText(p.Max),
		})
	}
	return out
}

func scalarText(node yaml.Node) *string {
	if node.Kind != yaml.ScalarNode {
		return nil
	}
	text := node.Value
	return &text
}
