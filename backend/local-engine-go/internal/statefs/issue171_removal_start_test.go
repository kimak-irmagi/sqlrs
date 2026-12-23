package statefs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A06/DF06 tests real residual files and readiness, never an imagined rollback.
// Metadata cuts belong to the separately approved prepare/deletion caller roots.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md §4A.
func TestIssue171A06RemovalStartBoundary(t *testing.T) {
	refused := errors.New("owned removal refused")
	for _, kind := range []string{"copy", "btrfs"} {
		t.Run(kind, func(t *testing.T) {
			for _, cut := range []string{"preflight-refused", "marker-revocation-refused", "partial-byte-removal", "already-unready-retry"} {
				t.Run(cut, func(t *testing.T) {
					dir := filepath.Join(t.TempDir(), "state")
					if err := os.Mkdir(dir, 0700); err != nil {
						t.Fatal(err)
					}
					marker := PublishedMarkerPath(dir, kind)
					if err := os.MkdirAll(filepath.Dir(marker), 0700); err != nil {
						t.Fatal(err)
					}
					if cut == "marker-revocation-refused" {
						if err := os.Mkdir(marker, 0700); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(marker, "keep"), []byte("marker obstruction"), 0600); err != nil {
							t.Fatal(err)
						}
					} else if cut != "already-unready-retry" {
						if err := os.WriteFile(marker, []byte("ok"), 0600); err != nil {
							t.Fatal(err)
						}
					}
					if cut == "preflight-refused" || cut == "partial-byte-removal" {
						if err := VerifyPublishedMarker(dir, kind); err != nil {
							t.Fatal("valid published-state prerequisite", err)
						}
					}
					first, second := filepath.Join(dir, "first"), filepath.Join(dir, "second")
					for _, path := range []string{first, second} {
						if err := os.WriteFile(path, []byte("owned payload"), 0600); err != nil {
							t.Fatal(err)
						}
					}
					fs := &issue171RemovalFS{kind: kind}
					if cut == "preflight-refused" {
						fs.preflight = refused
					}
					fs.remove = func(ctx context.Context, path string) error {
						if _, err := os.Lstat(marker); !os.IsNotExist(err) {
							t.Fatalf("destructive backend entered before readiness revocation: %v", err)
						}
						if path != dir {
							t.Fatal("wrong owned removal target", path)
						}
						if cut == "partial-byte-removal" {
							if err := os.Remove(first); err != nil {
								t.Fatal(err)
							}
							return refused
						}
						return os.RemoveAll(path)
					}
					started, err := RemovePublishedState(t.Context(), fs, dir)
					switch cut {
					case "preflight-refused":
						if started || !errors.Is(err, refused) || fs.calls != 0 {
							t.Fatal("preflight refusal granted effects", started, err, fs.calls)
						}
						if data, err := os.ReadFile(marker); err != nil || string(data) != "ok" {
							t.Fatal("preflight changed ready marker", err)
						}
					case "marker-revocation-refused":
						if started || err == nil || fs.calls != 0 {
							t.Fatal("marker refusal granted effects", started, err, fs.calls)
						}
					case "partial-byte-removal":
						if !started || !errors.Is(err, refused) || fs.calls != 1 {
							t.Fatal("partial effects misclassified", started, err, fs.calls)
						}
						if _, err := os.Stat(first); !os.IsNotExist(err) {
							t.Fatal("partial effect not reached", err)
						}
						if data, err := os.ReadFile(second); err != nil || string(data) != "owned payload" {
							t.Fatal("unremoved bytes lost", err)
						}
						if _, err := os.Lstat(marker); !os.IsNotExist(err) {
							t.Fatal("failed backend restored readiness", err)
						}
						fs.remove = func(_ context.Context, path string) error { return os.RemoveAll(path) }
						started, err = RemovePublishedState(t.Context(), fs, dir)
						if !started || err != nil || fs.calls != 2 {
							t.Fatal("authorized retry failed", started, err, fs.calls)
						}
					case "already-unready-retry":
						if !started || err != nil || fs.calls != 1 {
							t.Fatal("unready repeat did not converge", started, err, fs.calls)
						}
					}
					if !started {
						for _, path := range []string{first, second} {
							if data, err := os.ReadFile(path); err != nil || string(data) != "owned payload" {
								t.Fatal("pre-start refusal changed payload", err)
							}
						}
					}
				})
			}
		})
	}
	t.Run("cancelled-preflight", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		fs := &issue171RemovalFS{kind: "copy"}
		started, err := RemovePublishedState(ctx, fs, filepath.Join(t.TempDir(), "state"))
		if started || !errors.Is(err, context.Canceled) || fs.calls != 0 {
			t.Fatal("cancelled preflight admitted removal", started, err, fs.calls)
		}
	})
}

// Only external removal behavior is substituted. Directory bytes and marker
// revocation are actual filesystem effects; Btrfs kernel success is not claimed.
type issue171RemovalFS struct {
	StateFS
	kind      string
	preflight error
	remove    func(context.Context, string) error
	calls     int
}

func (f *issue171RemovalFS) Kind() string                               { return f.kind }
func (f *issue171RemovalFS) CheckRemoval(context.Context, string) error { return f.preflight }
func (f *issue171RemovalFS) RemovePath(ctx context.Context, path string) error {
	f.calls++
	return f.remove(ctx, path)
}
