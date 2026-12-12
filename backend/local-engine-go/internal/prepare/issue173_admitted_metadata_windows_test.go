package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
)

// F08 uses actual Windows read denial at the admitted-settings reader.
func TestIssue173AdmittedSettingsWindowsReadRefusal(t *testing.T) {
	p, view, before := issue173AdmittedMetadataFixture(t, false)
	file := filepath.Join(view, "project", "liquibase.properties")
	release := issue174ProjectionExclusive(t, file)
	properties, digest, err := readAdmittedLiquibaseSettings(view, p)
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) || pathErr.Op != "open" || pathErr.Path != file || !errors.Is(err, windows.ERROR_SHARING_VIOLATION) || properties != nil || digest != "" {
		t.Fatal("admitted read denial was hidden or returned partial identity", err)
	}
	release()
	properties, digest, err = readAdmittedLiquibaseSettings(view, p)
	if err != nil || digest != before || !reflect.DeepEqual(properties, map[string]string{"x": "y"}) {
		t.Fatal("restored admitted settings changed", err)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "x=y\n" {
		t.Fatal("read denial changed admitted bytes", err)
	}
}
