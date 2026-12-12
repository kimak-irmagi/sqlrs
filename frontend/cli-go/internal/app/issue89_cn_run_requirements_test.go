// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/inputset"
	"github.com/sqlrs/cli/internal/refctx"
)

// CN04.1 adds only missing ref-value cases; existing instance/mode controls
// remain unchanged. This exercises parsing before a filesystem/ref context.
func TestIssue89CNRunMissingRefValues(t *testing.T) {
	for _, args := range [][]string{{"--ref"}, {"--ref", " "}, {"--ref="}, {"--ref-mode"}, {"--ref-mode="}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			_, help, err := parseRunArgs(args)
			var exit *ExitError
			if !errors.As(err, &exit) || exit.Code != 2 || help || !strings.Contains(err.Error(), "Missing value for --ref") {
				t.Fatal("lost missing ref-value error", err)
			}
		})
	}
}

// Existing filesystem interface, with a named source rather than a guessed
// read ordinal. The same fixture is used for cache stage-order observations.
type issue89CNSourceFS struct {
	inputset.FileSystem
	source     string
	readErr    error
	bound      bool
	traceReads int
	reads      int
}

func (fs *issue89CNSourceFS) ReadFile(path string) ([]byte, error) {
	if filepath.Clean(path) == filepath.Clean(fs.source) {
		fs.reads++
		if fs.bound {
			fs.traceReads++
		}
		if fs.readErr != nil {
			return nil, fs.readErr
		}
	}
	return fs.FileSystem.ReadFile(path)
}

type issue89CNReader struct{ err error }

func (r issue89CNReader) Read([]byte) (int, error) { return 0, r.err }

// CN04.3 verifies actual context-collector propagation, not engine execution.
// Source/reader errors cannot return usable partial steps or materialized stdin.
func TestIssue89CNRunContextInputRefusals(t *testing.T) {
	for _, kind := range []string{"psql", "pgbench"} {
		for _, fault := range []string{"missing-source", "source-read", "stdin-read"} {
			t.Run(kind+"/"+fault, func(t *testing.T) {
				root := t.TempDir()
				source := filepath.Join(root, "query.sql")
				problem := errors.New("cn-source-refused")
				if fault != "missing-source" {
					if err := os.WriteFile(source, []byte("select 1;\n"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				fs := &issue89CNSourceFS{FileSystem: inputset.OSFileSystem{}, source: source}
				if fault == "source-read" {
					fs.readErr = problem
				}
				ctx := &refctx.Context{WorkspaceRoot: root, BaseDir: root, FileSystem: fs}
				args := []string{"-f", "query.sql"}
				var reader io.Reader = strings.NewReader("")
				if fault == "stdin-read" {
					args = []string{"-f", "-"}
					reader = issue89CNReader{problem}
				}
				var err error
				if kind == "psql" {
					got, e := buildPsqlRunStepsForContext(args, root, root, ctx, reader)
					err = e
					if len(got) != 0 {
						t.Fatal("partial psql steps escaped")
					}
				} else {
					got, stdin, e := materializePgbenchRunArgsForContext(args, root, root, ctx, reader)
					err = e
					if len(got) != 0 || stdin != nil {
						t.Fatal("partial pgbench binding escaped")
					}
				}
				if err == nil {
					t.Fatal("context source refusal disappeared")
				}
				if fault != "missing-source" && !strings.Contains(err.Error(), problem.Error()) {
					t.Fatal("original read refusal disappeared", err)
				}
				if fault == "source-read" && fs.reads == 0 {
					t.Fatal("test did not reach source read")
				}
				if fault != "missing-source" {
					if data, e := os.ReadFile(source); e != nil || string(data) != "select 1;\n" {
						t.Fatal("collector changed source", e)
					}
				}
			})
		}
	}
}

// CN04.4: stronger assertions on the existing pgbench reader boundary; no
// server or SQL is involved, and no public-dispatch evidence is claimed.
func TestIssue89CNPgbenchSourceReadRefusals(t *testing.T) {
	problem := errors.New("cn-stdin-refused")
	got, err := readPgbenchFileSource(pgbenchFileSource{UsesStdin: true}, issue89CNReader{problem})
	if !errors.Is(err, problem) || got != "" {
		t.Fatal("lost stdin refusal", err)
	}
	got, err = readPgbenchFileSource(pgbenchFileSource{Path: filepath.Join(t.TempDir(), "absent.sql")}, nil)
	if !errors.Is(err, os.ErrNotExist) || got != "" {
		t.Fatal("lost file refusal", err)
	}
}
