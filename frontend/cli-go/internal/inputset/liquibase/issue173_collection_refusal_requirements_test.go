package liquibase

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
)

// F11: errors at an eligible automatic-default or dependency boundary cannot
// become absence or a lookup fallback. Custom includeAll loaders stay outside
// the supported graph. See issue173-completion-program-2026-12-07.md.
func TestIssue173CollectionRefusalAuthority(t *testing.T) {
	for _, variant := range []string{"defaults-directory", "defaults-stat-denied", "leaf-read-denied", "xml-loader", "json-loader", "yaml-loader"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			main := "master.xml"
			content := `<databaseChangeLog><include file="child.sql"/></databaseChangeLog>`
			args := []string{"--changelog-file=master.xml", "--search-path=."}
			source := &issue173RefusedCollectionFS{}
			switch variant {
			case "defaults-directory":
				if err := os.Mkdir(filepath.Join(root, "liquibase.properties"), 0700); err != nil {
					t.Fatal(err)
				}
			case "defaults-stat-denied":
				source.statDenied = filepath.Join(root, "liquibase.properties")
			case "leaf-read-denied":
				source.readDenied = filepath.Join(root, "child.sql")
			case "xml-loader":
				content = `<databaseChangeLog><includeAll path="parts" resourceComparator="custom.Comparator"/></databaseChangeLog>`
			case "json-loader":
				main = "master.json"
				content = `{"databaseChangeLog":[{"includeAll":{"path":"parts","filter":"custom.Filter"}}]}`
			case "yaml-loader":
				main = "master.yaml"
				content = "databaseChangeLog:\n  - includeAll:\n      path: parts\n      filter: custom.Filter\n"
			}
			args[0] = "--changelog-file=" + main
			writeFile(t, filepath.Join(root, main), content)
			writeFile(t, filepath.Join(root, "child.sql"), "--liquibase formatted sql\n--changeset sqlrs:1\nselect 173;\n")
			writeFile(t, filepath.Join(root, "parts/selected.sql"), "--liquibase formatted sql\n--changeset sqlrs:2\nselect 174;\n")
			got, err := Collect(args, inputset.NewDiffResolver(root), source)
			if err == nil || len(got.Entries) != 0 {
				t.Fatal("refused graph returned usable entries", got, err)
			}
			if variant == "defaults-stat-denied" || variant == "leaf-read-denied" {
				if !errors.Is(err, os.ErrPermission) || source.hits != 1 {
					t.Fatal("original refusal lost or not reached", err, source.hits)
				}
			} else {
				var issue *inputset.UserError
				if !errors.As(err, &issue) || issue.Code != "unsupported_resource" {
					t.Fatal("unsupported graph acquired a different disposition", err)
				}
			}
			actual, e := os.ReadFile(filepath.Join(root, main))
			if e != nil || string(actual) != content {
				t.Fatal("refusal changed original bytes", e)
			}
		})
	}
}

type issue173RefusedCollectionFS struct {
	inputset.OSFileSystem
	statDenied, readDenied string
	hits                   int
}

func (s *issue173RefusedCollectionFS) Stat(name string) (fs.FileInfo, error) {
	if name == s.statDenied {
		s.hits++
		return nil, os.ErrPermission
	}
	return s.OSFileSystem.Stat(name)
}

func (s *issue173RefusedCollectionFS) ReadFile(name string) ([]byte, error) {
	if name == s.readDenied {
		s.hits++
		return nil, os.ErrPermission
	}
	return s.OSFileSystem.ReadFile(name)
}
