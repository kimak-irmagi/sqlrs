package prepare

import (
	"path/filepath"
	"testing"
)

// F06: the pure lexical coordinate model is independent of host existence and
// relocation. It merges actual ancestors without granting them filesystem access.
// See liquibase-search-path-component-amendment.md section 4.
func TestIssue173LexicalSourceCoordinates(t *testing.T) {
	for _, base := range []string{t.TempDir(), t.TempDir()} {
		cwd := filepath.Join(base, "workspace", "app")
		roots := []string{filepath.Join(cwd, "db"), filepath.Join(base, "shared"), filepath.Join(cwd, "db")}
		extra := []string{filepath.Join(base, "config")}
		sources, err := newLiquibaseViewSources(cwd, roots, extra)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ path, want string }{{cwd, "workspace/app"}, {roots[0], "workspace/app/db"}, {roots[1], "shared"}, {extra[0], "config"}} {
			source, relative, err := sources.coordinate(tc.path)
			if err != nil || source != "project" || relative != tc.want {
				t.Fatal("lexical source coordinates depend on host/discovery instead of declared frame", source, relative, tc.want, err)
			}
		}
	}
}

// Incomparable absolute/relative frames cannot be repaired using the engine's
// current directory. These are input-vector checks of a pure metadata component,
// not constructed native producers, saved authority or fake callback failures.
func TestIssue173LexicalCoordinatesRefuseIncomparableFrames(t *testing.T) {
	absolute := filepath.Join(t.TempDir(), "absolute")
	volume := filepath.VolumeName(absolute)
	// Keep each mixed pair in one volume; Windows drive-relative paths must
	// not be resolved using the process drive cwd either.
	relativeRoot, relativeCwd, relativeDefaults := volume+"relative-root", volume+"relative-cwd", volume+"relative-defaults"
	for _, tc := range []struct {
		name, cwd    string
		roots, extra []string
	}{
		{name: "absolute cwd relative root", cwd: absolute, roots: []string{relativeRoot}},
		{name: "relative cwd absolute root", cwd: relativeCwd, roots: []string{absolute}},
		{name: "absolute cwd relative defaults parent", cwd: absolute, extra: []string{relativeDefaults}},
		{name: "relative frame missing shared ancestor", cwd: "project", roots: []string{filepath.Join("..", "outside")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if sources, err := newLiquibaseViewSources(tc.cwd, tc.roots, tc.extra); err == nil || sources != nil {
				t.Fatal("incomparable source frames acquired an implicit engine-cwd context", err)
			}
		})
	}
}

func TestIssue173LexicalSourceQueryRefusesDifferentFrame(t *testing.T) {
	sources, err := newLiquibaseViewSources("relative-project", []string{filepath.Join("relative-project", "db")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := sources.coordinate(filepath.Join(t.TempDir(), "absolute-query")); err == nil {
		t.Fatal("absolute query was interpreted in a relative source frame")
	}
}
