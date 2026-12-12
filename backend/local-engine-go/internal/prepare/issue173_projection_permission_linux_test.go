package prepare

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

// F05: actual non-root directory enumeration denial cannot authorize projection
// deletion. This qualifies only the filesystem owner port, not native runtime
// absence or SQLite/recovery authority. Existing collaborators remain unchanged.
func TestIssue173ProjectionLinuxEnumerationRefusal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("projection permission controls require non-root execution")
	}
	for _, level := range []string{"job", "copies", "copy", "payload"} {
		t.Run(level, func(t *testing.T) {
			o, j, c, authority := newIssue174Projection(t)
			if marked, _, err := j.validate(); err != nil || !marked {
				t.Fatal("complete projection control refused", err)
			}
			path := j.root
			switch level {
			case "copies":
				path = filepath.Join(j.root, "copies")
			case "copy":
				path = c.root
			case "payload":
				path = c.Sources
			}
			foreign := filepath.Join(filepath.Dir(o.root), "foreign")
			if err := os.WriteFile(foreign, []byte("preserved"), 0600); err != nil {
				t.Fatal(err)
			}
			before := issue174ProjectionInventory(t, o.root)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			// Preserve traversal/known-file access so this is enumeration refusal,
			// rather than an inaccessible ancestor hiding an earlier marker read.
			if err := os.Chmod(path, 0111); err != nil {
				t.Fatal(err)
			}
			var once sync.Once
			restore := func() {
				once.Do(func() {
					if err := os.Chmod(path, info.Mode().Perm()); err != nil {
						t.Error(err)
					}
				})
			}
			t.Cleanup(restore)
			if _, err := os.ReadDir(path); !errors.Is(err, os.ErrPermission) {
				t.Fatal("fixture did not establish actual enumeration refusal", err)
			}
			if err := o.CleanupJob(t.Context(), authority.intent); err == nil {
				t.Fatal("unreadable subtree granted deletion authority")
			}
			if err := c.Close(); err == nil {
				t.Fatal("copy close ignored incomplete ownership validation")
			}
			restore()
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
				t.Fatal("enumeration refusal changed projection ownership or bytes")
			}
			if err := o.CleanupJob(t.Context(), authority.intent); err != nil {
				t.Fatal("restored permissions lost original cleanup identity", err)
			}
			if err := o.VerifyLiquibaseProjectionsAbsent(t.Context(), authority.intent); err != nil {
				t.Fatal("normal cleanup left an owned projection", err)
			}
			if got, err := os.ReadFile(foreign); err != nil || string(got) != "preserved" {
				t.Fatal("cleanup escaped its own projection", err)
			}
		})
	}
}
