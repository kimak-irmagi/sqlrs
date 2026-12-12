package liquibase

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
)

// F11: aliases and direct collection share shape/URI/root refusals and retain
// converter diagnostics, without falling back to an ambient host resource.
func TestIssue173ValidationRefusalMatrix(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code string
	}{
		{"missing-defaults", []string{"--defaults-file"}, "missing_path_arg"},
		{"missing-main", []string{"--changelog-file"}, "missing_path_arg"},
		{"empty-main", []string{"--changelog-file="}, "empty_path"},
		{"uri-main", []string{"--changelog-file=https://example.invalid/master.xml"}, "unsupported_resource"},
		{"root-is-file", []string{"--search-path=not-a-directory"}, "expected_directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "not-a-directory"), "foreign sentinel")
			issues := ValidateArgs(tc.args, inputset.NewDiffResolver(root), inputset.OSFileSystem{})
			if len(issues) != 1 || issues[0].Code != tc.code {
				t.Fatalf("wrong validation disposition: %+v", issues)
			}
			data, err := os.ReadFile(filepath.Join(root, "not-a-directory"))
			if err != nil || string(data) != "foreign sentinel" {
				t.Fatal("validation changed foreign bytes", err)
			}
		})
	}
}

func TestIssue173RootConversionRefusalRetainsDisposition(t *testing.T) {
	for _, rootOperand := range []string{"roots", "\u00a0roots\u00a0"} {
		for _, typed := range []bool{false, true} {
			t.Run(rootOperand+map[bool]string{true: "/typed", false: "/ordinary"}[typed], func(t *testing.T) {
				root := t.TempDir()
				calls := 0
				problem := error(errors.New("root conversion refused"))
				code := "invalid_path"
				if typed {
					problem = inputset.Errorf("path_outside_workspace", "root conversion refused")
					code = "path_outside_workspace"
				}
				resolver := inputset.NewWorkspaceResolver(root, root, func(path string) (string, error) {
					calls++
					if path != filepath.Join(root, rootOperand) {
						t.Fatalf("root bytes changed before converter: %q", path)
					}
					return "", problem
				})
				issues := ValidateArgs([]string{"--search-path=" + rootOperand}, resolver, inputset.OSFileSystem{})
				if calls != 1 || len(issues) != 1 || issues[0].Code != code {
					t.Fatal("converter refusal lost its disposition", calls, issues)
				}
			})
		}
	}
}

func TestIssue173DefaultsCannotGrantRemoteMain(t *testing.T) {
	root := t.TempDir()
	const properties = "liquibase.command.changelogFile=https://example.invalid/master.xml\n"
	writeFile(t, filepath.Join(root, "liquibase.properties"), properties)
	got, err := Collect([]string{"update"}, inputset.NewDiffResolver(root), inputset.OSFileSystem{})
	if err == nil || len(got.Entries) != 0 {
		t.Fatal("defaults granted remote resource authority", err)
	}
	data, readErr := os.ReadFile(filepath.Join(root, "liquibase.properties"))
	if readErr != nil || string(data) != properties {
		t.Fatal("remote refusal changed defaults", readErr)
	}
}
