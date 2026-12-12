package prepare

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// F06: directory recursion must capture the exact nested closure and required
// parents, then verify from CAS after the original source disappears. A nested
// unsupported loader must refuse without yielding a usable closure.
// See issue173-completion-program-2026-12-07.md F06 and source-capture proposal.
func TestIssue173RecursiveIncludeAllCapture(t *testing.T) {
	for _, mode := range []string{"exact nested closure", "nested unsupported loader"} {
		t.Run(mode, func(t *testing.T) {
			p, root := issue173ClosureWitnessFixture(t)
			nested := filepath.Join(root, "parts", "nested", "deeper")
			if err := os.MkdirAll(nested, 0700); err != nil {
				t.Fatal(err)
			}
			name := "b.sql"
			data := "--liquibase formatted sql\n--changeset sqlrs:nested\nSELECT 174;\n"
			if mode == "nested unsupported loader" {
				name = "b.xml"
				data = `<databaseChangeLog><includeAll path="never-open" resourceComparator="untrusted.Comparator"/></databaseChangeLog>`
			}
			if err := os.WriteFile(filepath.Join(nested, name), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			original := issue174ProjectionInventory(t, root)
			closure, err := collectLiquibaseSourceClosure(t.Context(), p, "")
			if mode == "nested unsupported loader" {
				if err == nil || closure != nil {
					t.Fatal("unsupported nested loader yielded usable closure", err)
				}
				if !reflect.DeepEqual(original, issue174ProjectionInventory(t, root)) {
					t.Fatal("nested refusal changed source tree")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			files, dirs := closure.selected()
			expected := map[string]string{
				"project/master.xml":                `<databaseChangeLog><includeAll path="parts"/></databaseChangeLog>`,
				"project/liquibase.properties":      "liquibase.logLevel=warning\n",
				"project/parts/a.sql":               "--liquibase formatted sql\n--changeset sqlrs:173\nSELECT 173;\n",
				"project/parts/nested/deeper/b.sql": data,
			}
			wantDirs := []string{"project", "project/extras", "project/parts", "project/parts/nested", "project/parts/nested/deeper"}
			if len(files) != len(expected) || !reflect.DeepEqual(dirs, wantDirs) {
				t.Fatal("recursive closure expanded or omitted selected inputs", files, dirs)
			}
			for _, file := range files {
				raw, ok := expected[file.Path]
				sum := sha256.Sum256([]byte(raw))
				if !ok || file.ExpectedDigest != "sha256:"+hex.EncodeToString(sum[:]) {
					t.Fatal("recursive closure changed names or bytes", file.Path)
				}
			}
			bundle := inputbundle.Store{Root: filepath.Join(t.TempDir(), "cas")}
			ref, err := bundle.PublishView(t.Context(), files, dirs)
			if err != nil {
				t.Fatal(err)
			}
			if err := closure.recheck(); err != nil {
				t.Fatal("stable recursive witnesses changed", err)
			}
			if !reflect.DeepEqual(original, issue174ProjectionInventory(t, root)) {
				t.Fatal("recursive capture changed original inputs")
			}
			view := filepath.Join(t.TempDir(), "view")
			if err := bundle.Materialize(t.Context(), ref, view); err != nil {
				t.Fatal(err)
			}
			manifest, err := bundle.ReadManifest(ref)
			if err != nil {
				t.Fatal(err)
			}
			// Move only the owned source tree; no managed store or physical journal
			// target moves. The captured consumer must not fall back to live lookup.
			moved := filepath.Join(filepath.Dir(root), filepath.Base(root)+"-moved")
			if !filepath.IsAbs(root) || !filepath.IsAbs(moved) || filepath.Dir(root) != filepath.Dir(moved) {
				t.Fatal("owned source move escaped its explicitly owned parent")
			}
			if _, err := os.Lstat(moved); !os.IsNotExist(err) {
				t.Fatal("owned move destination already exists", err)
			}
			if err := os.Rename(root, moved); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Rename(moved, root); err != nil {
					t.Error(err)
				}
			})
			if err := verifyCapturedLiquibaseSourceClosure(t.Context(), p, view, manifest); err != nil {
				t.Fatal("recursive CAS-only verification failed", err)
			}
			if err := bundle.VerifyMaterialized(t.Context(), ref, view); err != nil {
				t.Fatal("recursive consumer changed captured view", err)
			}
		})
	}
}

// An embedded absolute include outside every admitted source coordinate must
// be refused even when the file exists and is readable. Its bytes stay owned
// by the independent outside fixture; no source grant is inferred from dirname.
func TestIssue173AbsoluteIncludeOutsideSourceCoordinates(t *testing.T) {
	p, root := issue173ClosureWitnessFixture(t)
	outside := filepath.Join(t.TempDir(), "outside.sql")
	sentinel := []byte("--liquibase formatted sql\n--changeset sqlrs:outside\nSELECT 999;\n")
	if err := os.WriteFile(outside, sentinel, 0600); err != nil {
		t.Fatal(err)
	}
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, []byte(filepath.ToSlash(outside))); err != nil {
		t.Fatal(err)
	}
	master := `<databaseChangeLog><include file="` + escaped.String() + `" relativeToChangelogFile="false"/></databaseChangeLog>`
	if err := os.WriteFile(filepath.Join(root, "master.xml"), []byte(master), 0600); err != nil {
		t.Fatal(err)
	}
	before := issue174ProjectionInventory(t, root)
	if closure, err := collectLiquibaseSourceClosure(t.Context(), p, ""); err == nil || closure != nil {
		t.Fatal("outside absolute reference granted a source coordinate", err)
	}
	if !reflect.DeepEqual(before, issue174ProjectionInventory(t, root)) {
		t.Fatal("outside refusal changed admitted tree")
	}
	if got, err := os.ReadFile(outside); err != nil || !bytes.Equal(got, sentinel) {
		t.Fatal("outside refusal changed foreign sentinel", err)
	}
}
