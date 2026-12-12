package liquibase

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
)

// The identical engine fixture is independently consumed there; expectations
// are fixed by docs/architecture/liquibase-search-path-tests.md, SP01/SP04.
//
//go:embed testdata/search-path-conformance-v1.json
var searchPathConformanceJSON []byte

type searchPathConformanceCase struct {
	Name    string   `json:"name"`
	Present bool     `json:"present"`
	Value   string   `json:"value"`
	Mode    string   `json:"mode"`
	Roots   []string `json:"roots"`
}

// searchPathContractCases reads literal oracle data, never product-normalized
// arguments. Reference versions identify the experiment, not an image whitelist.
func searchPathContractCases(t *testing.T) []searchPathConformanceCase {
	t.Helper()
	var vectors struct {
		Revision int                         `json:"revision"`
		Versions []string                    `json:"reference_versions"`
		Cases    []searchPathConformanceCase `json:"cases"`
	}
	decoder := json.NewDecoder(bytes.NewReader(searchPathConformanceJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&vectors); err != nil {
		t.Fatal(err)
	}
	if vectors.Revision != 1 || len(vectors.Cases) != 17 || strings.Join(vectors.Versions, ",") != "5.0.3,5.0.4" {
		t.Fatalf("unexpected fixed conformance metadata: %+v", vectors)
	}
	return vectors.Cases
}

// searchPathContractValue observes one normalized operand without repeating
// the product's split/trim/precedence implementation.
func searchPathContractValue(t *testing.T, args []string) (string, bool) {
	t.Helper()
	var values []string
	for i := 0; i < len(args); i++ {
		flag, value, equals := strings.Cut(args[i], "=")
		if flag != "--searchPath" && flag != "--search-path" {
			continue
		}
		if !equals {
			i++
			if i >= len(args) {
				t.Fatalf("normalized search flag lost its operand: %q", args)
			}
			value = args[i]
		}
		values = append(values, value)
	}
	if len(values) > 1 {
		t.Fatalf("duplicate normalized search options: %q", args)
	}
	if len(values) == 0 {
		return "", false
	}
	return values[0], true
}

func TestLiquibaseSearchPathConformance(t *testing.T) {
	root := t.TempDir()
	cwd := filepath.Join(root, "invocation")
	if err := os.MkdirAll(cwd, 0o700); err != nil {
		t.Fatal(err)
	}
	resolver := inputset.NewWorkspaceResolver(root, cwd, nil)
	for _, tc := range searchPathContractCases(t) {
		forms := []string{"omitted"}
		if tc.Present {
			forms = []string{"kebab_split", "kebab_equals", "camel_split", "camel_equals"}
		}
		for _, form := range forms {
			t.Run(tc.Name+"/"+form, func(t *testing.T) {
				args := []string{"update"}
				flag := "--search-path"
				if strings.HasPrefix(form, "camel") {
					flag = "--searchPath"
				}
				if tc.Present {
					if strings.HasSuffix(form, "equals") {
						args = append(args, flag+"="+tc.Value)
					} else {
						args = append(args, flag, tc.Value)
					}
				}
				got, err := NormalizeArgs(args, resolver, true)
				if err != nil {
					t.Fatalf("valid %s search selection refused: %v", tc.Mode, err)
				}
				value, found := searchPathContractValue(t, got)
				switch tc.Mode {
				case "inherit":
					if found && value != "" {
						t.Fatalf("inherit turned into explicit override %q", value)
					}
				case "explicit_none":
					if !found || value != "," {
						t.Fatalf("zero roots lost their nonempty canonical sentinel: %q", got)
					}
				case "explicit_roots":
					want := make([]string, len(tc.Roots))
					for i, token := range tc.Roots {
						want[i] = filepath.Clean(filepath.Join(cwd, token))
					}
					if !found || value != strings.Join(want, ",") {
						t.Fatalf("ordered logical roots: got %q, want %q", value, strings.Join(want, ","))
					}
				default:
					t.Fatalf("unknown oracle mode %q", tc.Mode)
				}
			})
		}
	}
}

func TestLiquibaseSearchPathRejectsDuplicateOptions(t *testing.T) {
	root := t.TempDir()
	resolver := inputset.NewWorkspaceResolver(root, root, nil)
	forms := []string{"kebab_split", "kebab_equals", "camel_split", "camel_equals"}
	option := func(form, value string) []string {
		flag := "--search-path"
		if strings.HasPrefix(form, "camel") {
			flag = "--searchPath"
		}
		if strings.HasSuffix(form, "equals") {
			return []string{flag + "=" + value}
		}
		return []string{flag, value}
	}
	for _, first := range forms {
		for _, second := range forms {
			for _, values := range [][2]string{{"db", "shared"}, {"", "shared"}, {"db", ""}, {"", ""}} {
				name := fmt.Sprintf("%s/%s/%q/%q", first, second, values[0], values[1])
				t.Run(name, func(t *testing.T) {
					args := append([]string{"update"}, option(first, values[0])...)
					args = append(args, option(second, values[1])...)
					got, err := NormalizeArgs(args, resolver, true)
					if err == nil || len(got) != 0 {
						t.Fatalf("duplicate search options must refuse without partial args: args=%q result=%q err=%v", args, got, err)
					}
				})
			}
		}
	}
}

func TestLiquibaseSearchPathMissingOperand(t *testing.T) {
	for _, flag := range []string{"--search-path", "--searchPath"} {
		t.Run(flag, func(t *testing.T) {
			root := t.TempDir()
			got, err := NormalizeArgs([]string{"update", flag}, inputset.NewWorkspaceResolver(root, root, nil), true)
			if err == nil || len(got) != 0 {
				t.Fatalf("absent operand accepted: %q %v", got, err)
			}
		})
	}
}
