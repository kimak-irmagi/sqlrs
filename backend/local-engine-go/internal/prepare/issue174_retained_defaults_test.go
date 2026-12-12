// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// C01/O03: the binding consumer reads the saved defaults bytes, including both
// admitted explicit spellings. A subsequent client edit cannot change the CAS
// view or its effective digest. RD01/RD02 align the retained fixture with the
// revision-1 binding; see issue173-retained-defaults-reuse-alignment-2026-12-08.md.
func TestIssue174RetainedDefaultsConsumer(t *testing.T) {
	for _, mode := range []string{"implicit", "split", "equals", "explicit-missing", "implicit-missing", "directory", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			root, source := t.TempDir(), t.TempDir()
			args := []string{"update", "--changelog-file=master.sql"}
			file := "liquibase.properties"
			if mode == "split" || mode == "equals" || mode == "explicit-missing" {
				file = "saved.properties"
			}
			if mode == "split" {
				args = append(args, "--defaults-file", file)
			}
			if mode == "equals" || mode == "explicit-missing" {
				args = append(args, "--defaults-file="+file)
			}
			if err := os.WriteFile(filepath.Join(source, "master.sql"), []byte("--liquibase formatted sql\n--changeset sqlrs:1\nSELECT 1;\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(source, file), []byte("liquibase.logLevel=warning\n"), 0600); err != nil {
				t.Fatal(err)
			}
			m, base, _, _, _ := managedExecutionFixture(t)
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(root, "prepare-cas")}}
			p, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: source, LiquibaseArgs: args})
			if err != nil {
				t.Fatal(err)
			}
			const bindingJSON = `{"mode":"inherit","roots":[],"resources":[{"operand_kind":"relative_resource","resource_name":"master.sql","path":"master.sql"}]}`
			encoded, err := json.Marshal(p.liquibaseSearchBinding)
			if err != nil || string(encoded) != bindingJSON || p.liquibaseContainerWorkDir != "/sqlrs/view/project" {
				t.Fatalf("unexpected prepared binding: %s, workdir %q, error %v", encoded, p.liquibaseContainerWorkDir, err)
			}
			if err := os.Remove(filepath.Join(source, file)); err != nil {
				t.Fatal(err)
			}
			content := []byte("liquibase.logLevel=warning\n")
			if mode == "malformed" {
				content = []byte("liquibase.logLevel=\\uZZZZ\n")
			}
			if mode == "directory" {
				if err := os.Mkdir(filepath.Join(source, file), 0700); err != nil {
					t.Fatal(err)
				}
			} else if !strings.HasSuffix(mode, "missing") {
				if err := os.WriteFile(filepath.Join(source, file), content, 0600); err != nil {
					t.Fatal(err)
				}
			}
			bundle := inputbundle.Store{Root: filepath.Join(root, "cas")}
			ref, err := bundle.PublishRoots(t.Context(), []inputbundle.MountedRoot{{Path: "project", Source: source}})
			if err != nil {
				t.Fatal(err)
			}
			// Real admission already retained the bytes. This mutable host edit is not
			// allowed to influence binding or silently repair a saved missing file.
			if mode != "directory" {
				if err := os.WriteFile(filepath.Join(source, file), []byte("liquibase.logLevel=severe\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			materialized := filepath.Join(root, "materialized")
			if err := bundle.Materialize(t.Context(), ref, materialized); err != nil {
				t.Fatal(err)
			}
			got, digest, err := readAdmittedLiquibaseSettings(materialized, p)
			if mode == "explicit-missing" || mode == "directory" || mode == "malformed" {
				if err == nil || got != nil || digest != "" {
					t.Fatal("unavailable retained defaults returned a partial binding")
				}
			} else {
				want := map[string]string{"liquibase.logLevel": "warning"}
				if mode == "implicit-missing" {
					want = map[string]string{}
				}
				// Independently encode the documented array/domain contract, using
				// the literal checked binding rather than the production digest helper.
				hash := func(values ...any) string {
					data, marshalErr := json.Marshal(values)
					if marshalErr != nil {
						t.Fatal(marshalErr)
					}
					sum := sha256.Sum256(data)
					return "sha256:" + hex.EncodeToString(sum[:])
				}
				wantDigest := hash("lb-effective-inputs-v2", hash(want), hash("lb-search-path-v1", json.RawMessage(bindingJSON)))
				if err != nil || !reflect.DeepEqual(got, want) || digest != wantDigest {
					t.Fatal("saved defaults changed after host mutation", err)
				}
				altered := p
				binding := *p.liquibaseSearchBinding
				binding.Mode = "explicit_none"
				altered.liquibaseSearchBinding = &binding
				bad, badDigest, badErr := readAdmittedLiquibaseSettings(materialized, altered)
				if badErr == nil || bad != nil || badDigest != "" {
					t.Fatal("changed binding returned a partial effective identity")
				}
			}
			if err := bundle.VerifyMaterialized(t.Context(), ref, materialized); err != nil {
				t.Fatal("defaults consumer changed immutable view", err)
			}
		})
	}
}
