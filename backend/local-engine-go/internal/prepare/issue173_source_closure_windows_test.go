package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// F06 uses actual Windows sharing denial at eligible source reads. The existing
// native handle fixture locks only a test-owned file; there is no collector
// FileOps dependency, syscall replacement or broader source permission.
func TestIssue173SourceClosureWindowsSharingRefusal(t *testing.T) {
	for _, mode := range []string{"defaults", "main", "leaf", "recheck"} {
		t.Run(mode, func(t *testing.T) {
			p, root := issue173ClosureWitnessFixture(t)
			relative := "parts/a.sql"
			if mode == "defaults" {
				relative = "liquibase.properties"
			}
			if mode == "main" {
				relative = "master.xml"
			}
			file := filepath.Join(root, filepath.FromSlash(relative))
			original, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			closure, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if err != nil {
				t.Fatal("positive source prerequisite", err)
			}
			if err := closure.recheck(); err != nil {
				t.Fatal("positive witness prerequisite", err)
			}
			unlock := issue174ProjectionExclusive(t, file)
			if mode == "recheck" {
				err = closure.recheck()
			} else {
				refused, problem := collectLiquibaseSourceClosure(t.Context(), p, "")
				if refused != nil {
					t.Fatal("denied source returned a partial closure")
				}
				err = problem
			}
			var pathError *os.PathError
			if !errors.As(err, &pathError) || pathError.Path != file || pathError.Op != "open" {
				t.Fatal("source sharing refusal missed the exact native read", err)
			}
			unlock()
			data, err := os.ReadFile(file)
			if err != nil || string(data) != string(original) {
				t.Fatal("refusal changed original bytes", err)
			}
			restored, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if err != nil {
				t.Fatal("source permission restoration did not recover", err)
			}
			if err := restored.recheck(); err != nil {
				t.Fatal("restored source failed verification", err)
			}
		})
	}
}
