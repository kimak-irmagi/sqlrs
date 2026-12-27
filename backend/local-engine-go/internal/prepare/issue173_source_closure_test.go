//go:build linux || darwin

package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// F06 qualifies actual permission refusals under the non-root Linux campaign.
// Every chmod targets an owned fixture and is restored before fixture cleanup;
// no collector hook, root fallback or fabricated native proof is used.
func TestIssue173SourceClosureLinuxPermissionRefusal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("source permission qualification requires a non-root runner")
	}
	for _, mode := range []string{"defaults", "main", "leaf", "includeAll-directory", "search-root"} {
		t.Run(mode, func(t *testing.T) {
			p, root := issue173ClosureWitnessFixture(t)
			closure, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if err != nil {
				t.Fatal("positive permission prerequisite", err)
			}
			if err := closure.recheck(); err != nil {
				t.Fatal("positive witness prerequisite", err)
			}
			relative := "parts/a.sql"
			switch mode {
			case "defaults":
				relative = "liquibase.properties"
			case "main":
				relative = "master.xml"
			case "includeAll-directory":
				relative = "parts"
			case "search-root":
				relative = "extras"
			}
			target := filepath.Join(root, filepath.FromSlash(relative))
			info, err := os.Stat(target)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(target, 0); err != nil {
				t.Fatal(err)
			}
			restore := func() {
				t.Helper()
				if err := os.Chmod(target, info.Mode().Perm()); err != nil {
					t.Fatal("owned permission restoration failed", err)
				}
			}
			t.Cleanup(restore)
			refused, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if !errors.Is(err, os.ErrPermission) || refused != nil {
				t.Fatal("permission refusal became absence, fallback or partial closure", err)
			}
			restore()
			restored, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if err != nil {
				t.Fatal("restored source failed collection", err)
			}
			if err := restored.recheck(); err != nil {
				t.Fatal("restored source failed verification", err)
			}
			data, err := os.ReadFile(filepath.Join(root, "parts", "a.sql"))
			if err != nil || string(data) != "--liquibase formatted sql\n--changeset sqlrs:173\nSELECT 173;\n" {
				t.Fatal("permission refusal changed original source", err)
			}
		})
	}
}
