package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
	inputliquibase "github.com/sqlrs/cli/internal/inputset/liquibase"
)

// F12: malformed projected topology must not publish a stage or change source
// bytes. Real owned file/directory collisions exercise reached native failures;
// no process-wide filesystem seam or native migration claim is introduced.
func TestIssue173LiquibaseStageRefusesForeignAndCollidingCoordinates(t *testing.T) {
	for _, variant := range []string{"foreign-base", "foreign-root", "foreign-file", "file-parent", "directory-target"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			namespace := issue89StageTemp(t)
			foreign := filepath.Join(t.TempDir(), "sentinel.sql")
			const sentinel = "foreign bytes remain\n"
			if err := os.WriteFile(foreign, []byte(sentinel), 0600); err != nil {
				t.Fatal(err)
			}
			base := root
			binding := inputliquibase.InvocationBinding{}
			add := func(name string) {
				path := filepath.Join(root, filepath.FromSlash(name))
				binding.Inputs.Entries = append(binding.Inputs.Entries, inputset.InputEntry{Path: name, AbsPath: path, Hash: inputset.HashContent([]byte("selected bytes\n"))})
			}
			source := &issue173StageSource{root: root}
			switch variant {
			case "foreign-base":
				base = filepath.Dir(foreign)
			case "foreign-root":
				binding.Search.Roots = []string{filepath.Dir(foreign)}
			case "foreign-file":
				binding.Inputs.Entries = []inputset.InputEntry{{Path: "sentinel.sql", AbsPath: foreign, Hash: inputset.HashContent([]byte(sentinel))}}
			case "file-parent":
				add("db")
				add("db/child.sql")
			case "directory-target":
				binding.Search.Roots = []string{filepath.Join(root, "db")}
				add("db")
			}
			stage, err := materializeLiquibaseRefInputs(root, base, binding, source)
			if stage != "" {
				t.Cleanup(func() { _ = os.RemoveAll(stage) })
			}
			if err == nil || stage != "" {
				t.Fatal("invalid topology returned a stage", stage, err)
			}
			if variant == "foreign-base" || variant == "foreign-root" || variant == "foreign-file" {
				if source.reads != 0 {
					t.Fatal("foreign coordinate reached source read")
				}
			}
			if variant == "file-parent" && source.reads != 2 || variant == "directory-target" && source.reads != 1 {
				t.Fatal("collision missed native materialization boundary", source.reads)
			}
			issue89AssertEmptyStageNamespace(t, namespace)
			actual, e := os.ReadFile(foreign)
			if e != nil || string(actual) != sentinel {
				t.Fatal("stage refusal changed foreign sentinel", e)
			}
		})
	}
}

// The existing FileSystem capability represents a selected immutable view.
// Stat/ReadDir remain native; only named selected file bytes are supplied.
type issue173StageSource struct {
	inputset.OSFileSystem
	root  string
	reads int
}

func (s *issue173StageSource) ReadFile(name string) ([]byte, error) {
	s.reads++
	if name != filepath.Join(s.root, "db") && name != filepath.Join(s.root, "db/child.sql") {
		return nil, os.ErrPermission
	}
	return []byte("selected bytes\n"), nil
}
