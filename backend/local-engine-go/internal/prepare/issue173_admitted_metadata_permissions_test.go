//go:build linux || darwin

package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

// F08 uses actual non-root permission denial at the admitted-settings reader.
func TestIssue173AdmittedSettingsLinuxReadRefusal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("admitted-settings permission control requires non-root execution")
	}
	p, view, before := issue173AdmittedMetadataFixture(t, false)
	file := filepath.Join(view, "project", "liquibase.properties")
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	restore := func() {
		once.Do(func() {
			if err := os.Chmod(file, info.Mode().Perm()); err != nil {
				t.Error(err)
			}
		})
	}
	t.Cleanup(restore)
	properties, digest, err := readAdmittedLiquibaseSettings(view, p)
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) || pathErr.Op != "open" || pathErr.Path != file || !errors.Is(err, os.ErrPermission) || properties != nil || digest != "" {
		t.Fatal("admitted read denial was hidden or returned partial identity", err)
	}
	restore()
	properties, digest, err = readAdmittedLiquibaseSettings(view, p)
	if err != nil || digest != before || !reflect.DeepEqual(properties, map[string]string{"x": "y"}) {
		t.Fatal("restored admitted settings changed", err)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "x=y\n" {
		t.Fatal("read denial changed admitted bytes", err)
	}
}
