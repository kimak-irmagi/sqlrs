package prepare

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// SP01/SP04: independently consume the fixed CLI/reference vectors at the
// production engine argument-preparation boundary. See
// docs/architecture/liquibase-search-path-tests.md; no host Liquibase is run.
//
//go:embed testdata/search-path-conformance-v1.json
var lbSearchContractJSON []byte

type lbSearchContractCase struct {
	Name    string   `json:"name"`
	Present bool     `json:"present"`
	Value   string   `json:"value"`
	Mode    string   `json:"mode"`
	Roots   []string `json:"roots"`
}

func lbSearchContractCases(t *testing.T) []lbSearchContractCase {
	t.Helper()
	var data struct {
		Revision int                    `json:"revision"`
		Versions []string               `json:"reference_versions"`
		Cases    []lbSearchContractCase `json:"cases"`
	}
	decoder := json.NewDecoder(bytes.NewReader(lbSearchContractJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		t.Fatal(err)
	}
	if data.Revision != 1 || len(data.Cases) != 17 || strings.Join(data.Versions, ",") != "5.0.3,5.0.4" {
		t.Fatalf("unexpected conformance metadata: %+v", data)
	}
	return data.Cases
}

func lbSearchContractOperand(t *testing.T, args []string) (string, bool) {
	t.Helper()
	var values []string
	for i := 0; i < len(args); i++ {
		flag, value, equals := strings.Cut(args[i], "=")
		if flag != "--search-path" && flag != "--searchPath" {
			continue
		}
		if !equals {
			i++
			if i == len(args) {
				t.Fatalf("projected search flag has no operand: %q", args)
			}
			value = args[i]
		}
		values = append(values, value)
	}
	if len(values) > 1 {
		t.Fatalf("multiple projected search flags: %q", args)
	}
	if len(values) == 0 {
		return "", false
	}
	return values[0], true
}

// lbSearchContractSource observes where a returned Docker mount actually
// routes an argument. Expected source roots still come only from the fixed
// vectors; this function does not reuse the product's logical root selection.
func lbSearchContractSource(t *testing.T, projected string, mounts []engineRuntime.Mount) string {
	t.Helper()
	selected := -1
	for i, mount := range mounts {
		root := path.Clean(mount.ContainerPath)
		if projected != root && !strings.HasPrefix(projected, root+"/") {
			continue
		}
		if selected < 0 || len(root) > len(path.Clean(mounts[selected].ContainerPath)) {
			selected = i
		}
	}
	if selected < 0 {
		t.Fatalf("search expanded into an unbound private root %q; mounts=%+v", projected, mounts)
	}
	mount := mounts[selected]
	if !mount.ReadOnly {
		t.Fatalf("source root is writable: %+v", mount)
	}
	relative := strings.TrimPrefix(projected, path.Clean(mount.ContainerPath))
	return filepath.Clean(filepath.Join(mount.HostPath, filepath.FromSlash(strings.TrimPrefix(relative, "/"))))
}

func TestLiquibaseSearchPathEngineConformance(t *testing.T) {
	root := t.TempDir()
	cwd := filepath.Join(root, "invocation")
	for _, directory := range []string{cwd, filepath.Join(cwd, "db"), filepath.Join(cwd, "shared"), filepath.Join(cwd, "\u00a0db\u00a0")} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range lbSearchContractCases(t) {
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
				prepared, err := prepareLiquibaseArgs(args, cwd, false, true)
				if err != nil {
					t.Fatalf("valid %s search selection refused: %v", tc.Mode, err)
				}
				value, found := lbSearchContractOperand(t, prepared.normalizedArgs)
				switch tc.Mode {
				case "inherit":
					if found && value != "" {
						t.Fatalf("inherited lookup replaced by private root %q", value)
					}
				case "explicit_none":
					if !found || value != "," {
						t.Fatalf("explicit zero roots lost: %q", prepared.normalizedArgs)
					}
				case "explicit_roots":
					if !found || value == "" {
						t.Fatalf("explicit root list omitted: %q", prepared.normalizedArgs)
					}
					actual := make([]string, 0, len(tc.Roots))
					for _, projected := range strings.Split(value, ",") {
						actual = append(actual, lbSearchContractSource(t, projected, prepared.mounts))
					}
					want := make([]string, len(tc.Roots))
					for i, token := range tc.Roots {
						want[i] = filepath.Clean(filepath.Join(cwd, token))
					}
					if !reflect.DeepEqual(actual, want) {
						t.Fatalf("selected source roots=%q, want=%q", actual, want)
					}
				default:
					t.Fatalf("unknown oracle mode %q", tc.Mode)
				}
			})
		}
	}
}

func TestLiquibaseSearchPathEngineRejectsDuplicates(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"db", "shared"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	forms := [][]string{{"--search-path"}, {"--searchPath"}, {"--search-path="}, {"--searchPath="}}
	option := func(form []string, value string) []string {
		if strings.HasSuffix(form[0], "=") {
			return []string{form[0] + value}
		}
		return []string{form[0], value}
	}
	for i, first := range forms {
		for j, second := range forms {
			for k, values := range [][2]string{{"db", "shared"}, {"", "shared"}, {"db", ""}, {"", ""}} {
				t.Run(fmt.Sprintf("forms_%d_%d/values_%d", i, j, k), func(t *testing.T) {
					args := append([]string{"update"}, option(first, values[0])...)
					args = append(args, option(second, values[1])...)
					if _, err := prepareLiquibaseArgs(args, root, false, true); err == nil {
						t.Fatal("duplicate search options accepted")
					}
				})
			}
		}
	}
}
