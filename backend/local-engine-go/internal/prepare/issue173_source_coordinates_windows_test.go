package prepare

import "testing"

// F06: Windows volumes are metadata frames, not a requirement for actual drives.
// Sources follow declared root order; an unknown volume is never a source grant.
// See liquibase-search-path-component-amendment.md section 4.
func TestIssue173LexicalWindowsSourceVolumes(t *testing.T) {
	sources, err := newLiquibaseViewSources(`C:\source\app`, []string{`D:\roots\db`, `C:\source\app\db`, `D:\roots\shared`}, []string{`E:\settings`})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, source, relative string }{
		{`c:\source\app\db`, "project", "db"},
		{`D:\roots\db`, "external1", "db"},
		{`d:\roots\shared`, "external1", "shared"},
		{`E:\settings`, "external2", "."},
	} {
		source, relative, err := sources.coordinate(tc.path)
		if err != nil || source != tc.source || relative != tc.relative {
			t.Fatal("volume/root declaration order changed logical coordinates", source, relative, err)
		}
	}
	if _, _, err := sources.coordinate(`Z:\unknown\asset.sql`); err == nil {
		t.Fatal("unknown volume acquired source coordinates")
	}
}
