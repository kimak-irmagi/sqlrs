package prepare

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// RA01–RA03 preserve argument ordering and explicit host/container boundaries
// under the approved #173 resource-name rules. This is normalization only; see
// issue174-main-test-alignment-2026-12-12.md, not native execution evidence.
func TestIssue174LiquibaseArgumentForms(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "change log.sql")
	if err := os.WriteFile(file, []byte("--liquibase formatted sql\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, rewrite := range []bool{false, true} {
		t.Run(fmt.Sprintf("rewrite_%t", rewrite), func(t *testing.T) {
			args := []string{"--changelog-file=change log.sql", "--log-level=info", "update"}
			got, err := prepareLiquibaseArgs(args, root, false, rewrite)
			if err != nil {
				t.Fatal(err)
			}
			path := file
			if rewrite {
				path = "change log.sql"
			}
			want := []string{"--changelog-file=" + path, "--log-level=info", "update"}
			if !reflect.DeepEqual(got.normalizedArgs, want) || !reflect.DeepEqual(got.lockPaths, []string{file}) {
				t.Fatal("argument form lost exact changelog or option order", got.normalizedArgs, got.lockPaths)
			}
			if rewrite {
				if !reflect.DeepEqual(got.mounts, []engineRuntime.Mount{{HostPath: root, ContainerPath: "/sqlrs/view/project", ReadOnly: true}}) {
					t.Fatal("rewritten changelog lost its exact read-only mount")
				}
				binding, err := json.Marshal(got.searchBinding)
				const wantBinding = `{"mode":"inherit","roots":[],"resources":[{"operand_kind":"relative_resource","resource_name":"change log.sql","path":"change log.sql"}]}`
				if err != nil || string(binding) != wantBinding || got.containerWorkDir != "/sqlrs/view/project" {
					t.Fatalf("resource binding/workdir changed: %s, %q, %v", binding, got.containerWorkDir, err)
				}
			} else if len(got.mounts) != 0 {
				t.Fatal("host argument introduced container mounts")
			}
			want[2] = "update-count"
			want = append(want, "--count", "1")
			if step := applyLiquibaseTaskArgs(got.normalizedArgs, taskState{}); !reflect.DeepEqual(step, want) {
				t.Fatal("per-step command rewrite lost generic option or path bytes", step)
			}
		})
	}
	t.Run("remote-reference", func(t *testing.T) {
		got, err := prepareLiquibaseArgs([]string{"--changelog-file=classpath:db/changelog.xml", "update"}, root, false, true)
		var problem ValidationError
		if !errors.As(err, &problem) || problem.Code != "unsupported_resource" || !reflect.ValueOf(got).IsZero() {
			t.Fatal("remote changelog gained local source authority", err)
		}
	})
	for _, item := range []struct {
		name             string
		args             []string
		windows, rewrite bool
	}{
		{"host-missing-search", []string{"--searchPath=missing", "update"}, false, false},
		{"rewritten-empty-search-item", []string{"--searchPath=.,,.", "update"}, false, true},
		{"windows-split-empty-changelog", []string{"--changelog-file", " ", "update"}, true, true},
		{"windows-equals-empty-changelog", []string{"--changelog-file=", "update"}, true, true},
		{"windows-equals-empty-defaults", []string{"--defaults-file=", "update"}, true, true},
		{"windows-split-empty-search-item", []string{"--searchPath", ".,,.", "update"}, true, true},
		{"windows-equals-empty-search-item", []string{"--searchPath=.,,.", "update"}, true, true},
		{"windows-alias-empty-search-item", []string{"--search-path=.,,.", "update"}, true, true},
	} {
		t.Run(item.name, func(t *testing.T) {
			got, err := prepareLiquibaseArgs(item.args, root, item.windows, item.rewrite)
			if item.name == "rewritten-empty-search-item" || item.name == "windows-split-empty-search-item" || item.name == "windows-equals-empty-search-item" || item.name == "windows-alias-empty-search-item" {
				if err != nil || !reflect.DeepEqual(got.searchPaths, []string{root, root, root}) || len(got.lockPaths) != 0 {
					t.Fatal("blank interior root lost cwd/order", got.searchPaths, got.lockPaths, err)
				}
				if item.windows {
					want := []string{"--searchPath=.,,.", "update"}
					if item.name == "windows-split-empty-search-item" {
						want = []string{"--searchPath", ".,,.", "update"}
					}
					if !reflect.DeepEqual(got.normalizedArgs, want) || len(got.mounts) != 0 || got.containerWorkDir != "" {
						t.Fatal("Windows operand bytes or host boundary changed", got.normalizedArgs, got.mounts)
					}
				} else {
					want := []string{"--searchPath=/sqlrs/view/project,/sqlrs/view/project,/sqlrs/view/project", "update"}
					if !reflect.DeepEqual(got.normalizedArgs, want) || !reflect.DeepEqual(got.mounts, []engineRuntime.Mount{{HostPath: root, ContainerPath: "/sqlrs/view/project", ReadOnly: true}}) || got.containerWorkDir != "/sqlrs/view/project" {
						t.Fatal("container roots lost exact coordinates or read-only ownership", got.normalizedArgs, got.mounts)
					}
					binding, marshalErr := json.Marshal(got.searchBinding)
					const wantBinding = `{"mode":"explicit_roots","roots":[{"source":"project","path":"."},{"source":"project","path":"."},{"source":"project","path":"."}],"resources":[]}`
					if marshalErr != nil || string(binding) != wantBinding {
						t.Fatalf("repeated root binding changed: %s, %v", binding, marshalErr)
					}
				}
				return
			}
			var problem ValidationError
			if !errors.As(err, &problem) || problem.Code != "invalid_argument" || !reflect.ValueOf(got).IsZero() {
				t.Fatal("malformed file-bearing argument retained partial admission", err)
			}
		})
	}
}
