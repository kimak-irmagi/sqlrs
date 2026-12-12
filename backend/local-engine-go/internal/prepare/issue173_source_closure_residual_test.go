package prepare

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// F06 exercises exact closure witnesses and the independent CAS-only consumer.
// See issue173-completion-program-2026-12-07.md. Preparation grants lexical
// source coordinates only; these tests create no queue or runtime authority.
func issue173ClosureWitnessFixture(t *testing.T, extraArgs ...string) (preparedRequest, string) {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"parts", "extras"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range map[string]string{
		"master.xml":           `<databaseChangeLog><includeAll path="parts"/></databaseChangeLog>`,
		"parts/a.sql":          "--liquibase formatted sql\n--changeset sqlrs:173\nSELECT 173;\n",
		"liquibase.properties": "liquibase.logLevel=warning\n",
		"saved.properties":     "liquibase.logLevel=warning\n",
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m, base, _, _, _ := managedExecutionFixture(t)
	m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(t.TempDir(), "cas")}}
	args := append([]string{"update", "--changelog-file=master.xml", "--search-path=.,extras"}, extraArgs...)
	p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: root, LiquibaseArgs: args})
	if err != nil {
		t.Fatal(err)
	}
	return p, root
}

func TestIssue173SourceClosureWitnessMutations(t *testing.T) {
	for _, mode := range []string{"same-stat-bytes", "listing", "missing-root", "cancelled"} {
		t.Run(mode, func(t *testing.T) {
			p, root := issue173ClosureWitnessFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			closure, err := collectLiquibaseSourceClosure(ctx, p, "")
			if err != nil {
				t.Fatal("positive closure prerequisite", err)
			}
			if err := closure.recheck(); err != nil {
				t.Fatal("positive witness prerequisite", err)
			}
			before, _ := closure.selected()
			switch mode {
			case "same-stat-bytes":
				file := filepath.Join(root, "parts", "a.sql")
				original, err := os.Stat(file)
				if err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				changed := strings.Replace(string(data), "SELECT 173", "SELECT 174", 1)
				if changed == string(data) {
					t.Fatal("byte mutation was not established")
				}
				if err := os.WriteFile(file, []byte(changed), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Chtimes(file, original.ModTime(), original.ModTime()); err != nil {
					t.Fatal(err)
				}
				after, err := os.Stat(file)
				if err != nil || !os.SameFile(original, after) || original.Size() != after.Size() || !original.ModTime().Equal(after.ModTime()) {
					t.Fatal("same-stat mutation prerequisite unavailable", err)
				}
			case "listing":
				if err := os.WriteFile(filepath.Join(root, "parts", "late.sql"), []byte("SELECT 174;\n"), 0600); err != nil {
					t.Fatal(err)
				}
			case "missing-root":
				if err := os.Remove(filepath.Join(root, "extras")); err != nil {
					t.Fatal(err)
				}
			case "cancelled":
				cancel()
			}
			err = closure.recheck()
			if err == nil || mode == "cancelled" && !errors.Is(err, context.Canceled) {
				t.Fatal("changed witness became admissible", err)
			}
			after, _ := closure.selected()
			if len(after) != len(before) {
				t.Fatal("refusal selected a newly appearing file")
			}
			for i := range before {
				if before[i] != after[i] {
					t.Fatal("refusal replaced the original selected identity")
				}
			}
		})
	}
}

func TestIssue173SourceClosureRefusesChangedGraph(t *testing.T) {
	for _, mode := range []string{"missing-root", "root-file", "defaults-directory", "defaults-malformed", "explicit-defaults-missing", "includeAll-file", "includeAll-cycle", "includeAll-kind-collision"} {
		t.Run(mode, func(t *testing.T) {
			var extraArgs []string
			if mode == "explicit-defaults-missing" {
				extraArgs = []string{"--defaults-file=saved.properties"}
			}
			p, root := issue173ClosureWitnessFixture(t, extraArgs...)
			if c, err := collectLiquibaseSourceClosure(t.Context(), p, ""); err != nil || c == nil {
				t.Fatal("positive graph prerequisite", err)
			}
			write := func(name, data string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			switch mode {
			case "missing-root", "root-file":
				if err := os.Remove(filepath.Join(root, "extras")); err != nil {
					t.Fatal(err)
				}
				if mode == "root-file" {
					write("extras", "foreign root sentinel")
				}
			case "defaults-directory":
				if err := os.Remove(filepath.Join(root, "liquibase.properties")); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(filepath.Join(root, "liquibase.properties"), 0700); err != nil {
					t.Fatal(err)
				}
			case "defaults-malformed":
				write("liquibase.properties", "liquibase.logLevel=\\uZZZZ\n")
			case "explicit-defaults-missing":
				if err := os.Remove(filepath.Join(root, "saved.properties")); err != nil {
					t.Fatal(err)
				}
			case "includeAll-file":
				write("master.xml", `<databaseChangeLog><includeAll path="file.sql"/></databaseChangeLog>`)
				write("file.sql", "SELECT 173;\n")
			case "includeAll-cycle":
				write("parts/cycle.xml", `<databaseChangeLog><includeAll path="parts"/></databaseChangeLog>`)
			case "includeAll-kind-collision":
				if err := os.MkdirAll(filepath.Join(root, "extras", "parts", "branch"), 0700); err != nil {
					t.Fatal(err)
				}
				write("parts/branch", "foreign collision sentinel")
			}
			closure, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if err == nil || closure != nil {
				t.Fatal("invalid graph returned a usable closure", err)
			}
			if mode == "includeAll-kind-collision" || mode == "root-file" {
				name, want := "parts/branch", "foreign collision sentinel"
				if mode == "root-file" {
					name, want = "extras", "foreign root sentinel"
				}
				data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
				if err != nil || string(data) != want {
					t.Fatal("refusal modified foreign sentinel", err)
				}
			}
		})
	}
}

func TestIssue173CapturedClosureRejectsManifestDisagreement(t *testing.T) {
	for _, mode := range []string{"valid", "extra-file", "missing-file", "directories", "renamed", "digest"} {
		t.Run(mode, func(t *testing.T) {
			p, source := issue173ClosureWitnessFixture(t)
			closure, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if err != nil {
				t.Fatal(err)
			}
			files, dirs := closure.selected()
			bundle := inputbundle.Store{Root: filepath.Join(t.TempDir(), "cas")}
			ref, err := bundle.PublishView(t.Context(), files, dirs)
			if err != nil {
				t.Fatal(err)
			}
			view := filepath.Join(t.TempDir(), "view")
			if err := bundle.Materialize(t.Context(), ref, view); err != nil {
				t.Fatal(err)
			}
			manifest, err := bundle.ReadManifest(ref)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(source, "master.xml"), []byte("original host no longer contains a valid changelog"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := verifyCapturedLiquibaseSourceClosure(t.Context(), p, view, manifest); err != nil {
				t.Fatal("CAS-only positive prerequisite", err)
			}
			switch mode {
			case "extra-file":
				manifest.Files = append(manifest.Files, inputbundle.Entry{Path: "project/unselected.sql", Digest: manifest.Files[0].Digest})
			case "missing-file":
				manifest.Files = manifest.Files[1:]
			case "directories":
				manifest.Directories = append(manifest.Directories, "project/unselected")
			case "renamed":
				manifest.Files[0].Path = "project/foreign.sql"
			case "digest":
				sum := sha256.Sum256([]byte("different retained bytes"))
				manifest.Files[0].Digest = "sha256:" + hex.EncodeToString(sum[:])
			}
			err = verifyCapturedLiquibaseSourceClosure(t.Context(), p, view, manifest)
			if (err != nil) != (mode != "valid") {
				t.Fatal("CAS closure/manifest disposition", mode, err)
			}
			if err := bundle.VerifyMaterialized(t.Context(), ref, view); err != nil {
				t.Fatal("closure consumer changed retained bytes", err)
			}
		})
	}
}
