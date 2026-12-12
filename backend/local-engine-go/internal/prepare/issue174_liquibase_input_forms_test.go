package prepare

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// O03 preserves the existing host/container argument contracts. These tests
// exercise engine-side normalization and metadata parsing only; they neither
// change CLI search-path admission nor close the CN05.1/#173 dependency.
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
				path = "/sqlrs/mnt/path1"
			}
			want := []string{"--changelog-file=" + path, "--log-level=info", "update"}
			if !reflect.DeepEqual(got.normalizedArgs, want) || !reflect.DeepEqual(got.lockPaths, []string{file}) {
				t.Fatal("argument form lost exact changelog or option order", got.normalizedArgs, got.lockPaths)
			}
			if rewrite {
				if !reflect.DeepEqual(got.mounts, []engineRuntime.Mount{{HostPath: file, ContainerPath: "/sqlrs/mnt/path1", ReadOnly: true}}) {
					t.Fatal("rewritten changelog lost its exact read-only mount")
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
		if err != nil || !reflect.DeepEqual(got.normalizedArgs, []string{"--changelog-file=classpath:db/changelog.xml", "update"}) || len(got.lockPaths) != 0 {
			t.Fatal("logical remote changelog became a host file", err)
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
			var problem ValidationError
			if !errors.As(err, &problem) || problem.Code != "invalid_argument" || !reflect.ValueOf(got).IsZero() {
				t.Fatal("malformed file-bearing argument retained partial admission", err)
			}
		})
	}
}

// Malformed DATABASECHANGELOG text does not supply checksum metadata. Keep
// the complete raw SQL body and its independently computed hash as fallback.
func TestIssue174LiquibaseMalformedChecksumMetadata(t *testing.T) {
	for _, line := range []string{
		"INSERT INTO databasechangelog (ID, MD5SUM VALUES ('1','9:abc');",
		"INSERT INTO databasechangelog (ID, MD5SUM) VALUES '1','9:abc';",
		"INSERT INTO databasechangelog (ID, MD5SUM) VALUES ('1','9:abc';",
		"INSERT INTO databasechangelog (ID, MD5SUM) VALUES ('1');",
	} {
		t.Run(fmt.Sprintf("form_%d", len(line)), func(t *testing.T) {
			body := "SELECT 1;\n" + line
			got, err := parseLiquibaseUpdateSQL("-- Changeset db/input.sql::one::author\n" + body)
			sum := sha256.Sum256([]byte(body))
			if err != nil || len(got) != 1 || got[0].Path != "db/input.sql" || got[0].ID != "one" || got[0].Author != "author" || got[0].SQL != body || got[0].Checksum != "" || got[0].SQLHash != fmt.Sprintf("%x", sum) || liquibaseChangesetHash(got[0]) != got[0].SQLHash {
				t.Fatal("malformed checksum metadata replaced the complete SQL fallback", err)
			}
		})
	}
	valid := "INSERT INTO databasechangelog (ID, MD5SUM) VALUES ('1','9:abc');"
	got, err := parseLiquibaseUpdateSQL("-- Changeset db/input.sql::one::author\n" + valid)
	if err != nil || len(got) != 1 || got[0].Checksum != "9:abc" || !strings.Contains(got[0].SQL, valid) {
		t.Fatal("valid checksum control did not survive malformed observations", err)
	}
}
