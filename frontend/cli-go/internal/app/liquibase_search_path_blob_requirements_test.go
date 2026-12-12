package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/inputset"
	"github.com/sqlrs/cli/internal/refctx"
)

// TestLiquibaseSearchPathBlobRejectsExternalRoots is SP21/SP23's separate
// negative admission control. Helper URI preservation is deliberately not
// treated as permission to admit an unbounded external search root.
func TestLiquibaseSearchPathBlobRejectsExternalRoots(t *testing.T) {
	for _, rootValue := range []string{"classpath:db", "https://example.invalid/db"} {
		t.Run(rootValue, func(t *testing.T) {
			root := t.TempDir()
			namespace := issue89StageTemp(t)
			const source = "<databaseChangeLog/>\n"
			writeTestFile(t, root, "master.xml", source)
			const sentinel = "unrelated source remains\n"
			writeTestFile(t, root, "sentinel", sentinel)
			ctx := &refctx.Context{WorkspaceRoot: root, BaseDir: root, RefMode: "blob", FileSystem: inputset.OSFileSystem{}}
			bound, err := bindPrepareLiquibaseInputs(cli.PrepareOptions{}, root, root, prepareArgs{PsqlArgs: []string{"update", "--changelog-file", "master.xml", "--search-path", rootValue}}, ctx, false)
			if bound.cleanup != nil {
				// Defensive cleanup also runs when a regressed binder admits it;
				// the test still fails rather than leaking its owned stage.
				t.Cleanup(func() {
					if err := bound.cleanup(); err != nil {
						t.Error(err)
					}
				})
			}
			if err == nil || len(bound.LiquibaseArgs) != 0 {
				t.Fatalf("external search root admitted: args=%q err=%v", bound.LiquibaseArgs, err)
			}
			issue89AssertEmptyStageNamespace(t, namespace)
			for name, want := range map[string]string{"master.xml": source, "sentinel": sentinel} {
				if data, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(data) != want {
					t.Fatal("refused binding changed source", name, err)
				}
			}
		})
	}
}
