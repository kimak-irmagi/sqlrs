package prepare

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// liquibaseSourceRef describes only the supported file-bearing graph edges;
// it does not interpret changesets, SQL, checksums or execution eligibility.
// Requirements: issue173-engine-source-capture-proposal-2026-12-06.md.
type liquibaseSourceRef struct {
	name      string
	relative  bool
	directory bool
	changelog bool
}

func parseLiquibaseSourceRefs(name string, data []byte) ([]liquibaseSourceRef, error) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".sql":
		// Native Liquibase owns validity of a leaf SQL changelog, including a
		// nonformatted file. Collection does not replace that eventual native error.
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(string(data))), "--liquibase formatted sql") {
			return nil, nil
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.ToLower(strings.TrimSpace(line))
			if strings.HasPrefix(line, "--include ") || strings.HasPrefix(line, "--includeall ") {
				return nil, fmt.Errorf("formatted SQL includes require unsupported Liquibase Secure features")
			}
		}
		return nil, nil
	case ".xml":
		decoder := xml.NewDecoder(bytes.NewReader(data))
		var refs []liquibaseSourceRef
		seenRoot := false
		for {
			token, err := decoder.Token()
			if err == io.EOF {
				if !seenRoot {
					return nil, fmt.Errorf("missing Liquibase changelog root")
				}
				return refs, nil
			}
			if err != nil {
				return nil, err
			}
			start, ok := token.(xml.StartElement)
			if !ok {
				continue
			}
			if !seenRoot {
				if start.Name.Local != "databaseChangeLog" {
					return nil, fmt.Errorf("invalid Liquibase changelog root")
				}
				seenRoot = true
			}
			attrs := map[string]string{}
			for _, attr := range start.Attr {
				attrs[attr.Name.Local] = attr.Value
			}
			ref, found, err := newLiquibaseSourceRef(start.Name.Local, attrs)
			if err != nil {
				return nil, err
			}
			if found {
				refs = append(refs, ref)
			}
		}
	case ".json", ".yaml", ".yml":
		if strings.EqualFold(filepath.Ext(name), ".json") {
			// Match JSON last-key semantics while retaining the original captured
			// bytes for the native parser, logical names and checksums.
			var document any
			if err := json.Unmarshal(data, &document); err != nil {
				return nil, err
			}
			data, _ = json.Marshal(document) // json.Unmarshal produces JSON-safe values.
		}
		// YAML's ordered syntax tree also preserves JSON mapping/sequence order.
		// The decoder consumes one document; trailing documents are never ignored.
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		var document yaml.Node
		if err := decoder.Decode(&document); err != nil {
			return nil, err
		}
		var extra yaml.Node
		if err := decoder.Decode(&extra); err != io.EOF {
			return nil, fmt.Errorf("multiple Liquibase changelog documents")
		}
		if len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
			return nil, fmt.Errorf("invalid structured Liquibase changelog")
		}
		root := document.Content[0]
		foundRoot := false
		for i := 0; i < len(root.Content); i += 2 {
			if root.Content[i].Value == "databaseChangeLog" {
				foundRoot = true
			}
		}
		if !foundRoot {
			return nil, fmt.Errorf("missing structured Liquibase changelog root")
		}
		var refs []liquibaseSourceRef
		active := map[*yaml.Node]bool{}
		var walk func(*yaml.Node) error
		walk = func(node *yaml.Node) error {
			if active[node] {
				return fmt.Errorf("circular Liquibase structured resource")
			}
			active[node] = true
			defer delete(active, node)
			if node.Kind == yaml.AliasNode {
				return walk(node.Alias)
			}
			if node.Kind == yaml.MappingNode {
				for i := 0; i < len(node.Content); i += 2 {
					key, value := node.Content[i].Value, node.Content[i+1]
					aliases := map[*yaml.Node]bool{}
					for value.Kind == yaml.AliasNode {
						if aliases[value] {
							return fmt.Errorf("circular Liquibase structured resource")
						}
						aliases[value] = true
						value = value.Alias
					}
					attrs := map[string]string{}
					switch key {
					case "include", "includeAll", "sqlFile", "loadData", "loadUpdateData":
						// Use the same typed YAML decoding semantics as the client:
						// aliases and merge keys resolve, while unrelated nested
						// metadata (e.g. data columns) does not become a path field.
						var fields struct {
							File       string `yaml:"file"`
							Path       string `yaml:"path"`
							Relative   string `yaml:"relativeToChangelogFile"`
							Comparator string `yaml:"resourceComparator"`
							Filter     string `yaml:"filter"`
						}
						if err := value.Decode(&fields); err != nil {
							return err
						}
						attrs = map[string]string{"file": fields.File, "path": fields.Path, "relativeToChangelogFile": fields.Relative, "resourceComparator": fields.Comparator, "filter": fields.Filter}
					}

					ref, found, err := newLiquibaseSourceRef(key, attrs)
					if err != nil {
						return err
					}
					if found {
						refs = append(refs, ref)
					} else if err := walk(value); err != nil {
						return err
					}
				}
			} else {
				for _, child := range node.Content {
					if err := walk(child); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if err := walk(root); err != nil {
			return nil, err
		}
		return refs, nil
	default:
		return nil, fmt.Errorf("unsupported Liquibase changelog extension")
	}
}

// newLiquibaseSourceRef uses roots for an omitted relative attribute, matching
// issue173-relative-default-alignment-2026-12-08.md and pinned native Liquibase;
// ordinary metadata and logicalFilePath remain untouched in the captured bytes.
func newLiquibaseSourceRef(kind string, attrs map[string]string) (liquibaseSourceRef, bool, error) {
	value := strings.TrimSpace(attrs["relativeToChangelogFile"])
	ref := liquibaseSourceRef{relative: value != "" && !strings.EqualFold(value, "false")}
	switch kind {
	case "include":
		ref.name = attrs["file"]
		ref.changelog = true
	case "includeAll":
		if attrs["resourceComparator"] != "" || attrs["filter"] != "" {
			return ref, false, fmt.Errorf("custom Liquibase includeAll loader or ordering is unsupported")
		}
		ref.name = attrs["path"]
		ref.directory = true
		ref.changelog = true
	case "sqlFile", "loadData", "loadUpdateData":
		ref.name = attrs["path"]
		if ref.name == "" {
			ref.name = attrs["file"]
		}
	case "customChange", "customPrecondition":
		return ref, false, fmt.Errorf("custom Liquibase resource loader is unsupported")
	default:
		return ref, false, nil
	}
	if strings.TrimSpace(ref.name) == "" || looksLikeRemoteRef(ref.name) || strings.Contains(ref.name, "${") {
		return ref, false, fmt.Errorf("unsupported Liquibase resource reference")
	}
	return ref, true, nil
}
