package prepare

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
)

// C01/O03: the binding consumer reads the saved defaults bytes, including both
// admitted explicit spellings. A subsequent client edit cannot change the CAS
// view or its effective digest. These cases add no search-path behavior (#173).
func TestIssue174RetainedDefaultsConsumer(t *testing.T) {
	for _, mode := range []string{"implicit", "split", "equals", "explicit-missing", "implicit-missing", "directory", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			root, source := t.TempDir(), t.TempDir()
			p := preparedRequest{liquibaseContainerWorkDir: "/sqlrs/mnt/path1", normalizedArgs: []string{"update"}}
			file := "liquibase.properties"
			if mode == "split" || mode == "equals" || mode == "explicit-missing" {
				file = "saved.properties"
			}
			if mode == "split" {
				p.normalizedArgs = append(p.normalizedArgs, "--defaults-file", "/sqlrs/mnt/path1/"+file)
			}
			if mode == "equals" || mode == "explicit-missing" {
				p.normalizedArgs = append(p.normalizedArgs, "--defaults-file=/sqlrs/mnt/path1/"+file)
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
			ref, err := bundle.PublishRoots(t.Context(), []inputbundle.MountedRoot{{Path: "path1", Source: source}})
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
				if err != nil || !reflect.DeepEqual(got, want) || digest != digestLiquibaseValues(want) {
					t.Fatal("saved defaults changed after host mutation", err)
				}
			}
			if err := bundle.VerifyMaterialized(t.Context(), ref, materialized); err != nil {
				t.Fatal("defaults consumer changed immutable view", err)
			}
		})
	}
}
