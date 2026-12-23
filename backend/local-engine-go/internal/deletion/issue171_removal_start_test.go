package deletion

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
	storeSQLite "github.com/sqlrs/engine-local/internal/store/sqlite"
)

// A06/DF06 exercises the real deletion caller with standalone SQLite metadata.
// This qualifies removal ordering, not managed admission fencing or native Btrfs.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4A.
func TestIssue171A06ExplicitRemovalStart(t *testing.T) {
	for _, cut := range []string{"preflight-refused", "marker-revocation-refused", "partial-byte-removal", "bytes-removed-metadata-rejected", "metadata-committed-reply-lost"} {
		t.Run(cut, func(t *testing.T) {
			root := t.TempDir()
			dbfile := filepath.Join(root, "catalog.db")
			base, err := storeSQLite.Open(dbfile)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { base.Close() })
			sentinel := errors.New("A06 reached removal cut")
			s := &issue171RemovalStore{Store: base, cut: cut, err: sentinel}
			id := strings.Repeat("a", 64)
			image := "postgres:17"
			if err := base.CreateState(t.Context(), store.StateCreate{StateID: id, StateFingerprint: id, ImageID: image, PrepareKind: "psql", PrepareArgsNormalized: "[]", CreatedAt: "2026-12-13T00:00:00Z"}); err != nil {
				t.Fatal(err)
			}
			fs := &issue171CallerRemovalFS{StateFS: statefs.NewManager(statefs.Options{Backend: "copy"}), cut: cut, err: sentinel, t: t}
			dir, err := fs.StateDir(root, image, id)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			fs.dir = dir
			marker := statefs.PublishedMarkerPath(dir, fs.Kind())
			if cut == "marker-revocation-refused" {
				if err := os.Mkdir(marker, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(marker, "keep"), []byte("marker obstruction"), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.WriteFile(marker, []byte("ok"), 0600); err != nil {
					t.Fatal(err)
				}
				if err := statefs.VerifyPublishedMarker(dir, fs.Kind()); err != nil {
					t.Fatal(err)
				}
			}
			for _, name := range []string{"first", "second"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte("owned payload"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			m, constructErr := NewManager(Options{Store: s, StateFS: fs, StateStoreRoot: root})
			if constructErr != nil {
				t.Fatal(constructErr)
			}
			_, exists, deleteErr := m.DeleteState(t.Context(), id, DeleteOptions{})
			if !exists {
				t.Fatal("existing deletion target not found")
			}
			err = deleteErr
			if cut == "marker-revocation-refused" {
				if err == nil {
					t.Fatal("marker obstruction admitted destructive removal")
				}
			} else if !errors.Is(err, sentinel) {
				t.Fatal("expected named cut", err)
			}
			peer, openErr := storeSQLite.Open(dbfile)
			if openErr != nil {
				t.Fatal(openErr)
			}
			defer peer.Close()
			_, found, readErr := peer.GetState(t.Context(), id)
			if readErr != nil || found != (cut != "metadata-committed-reply-lost") {
				t.Fatal("independent metadata settlement", found, readErr)
			}
			switch cut {
			case "preflight-refused", "marker-revocation-refused":
				if fs.calls != 0 || s.calls != 0 {
					t.Fatal("pre-start refusal reached destructive work", fs.calls, s.calls)
				}
				for _, name := range []string{"first", "second"} {
					if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(data) != "owned payload" {
						t.Fatal("pre-start refusal changed payload", err)
					}
				}
				if cut == "preflight-refused" {
					if err := statefs.VerifyPublishedMarker(dir, fs.Kind()); err != nil {
						t.Fatal("preflight revoked readiness", err)
					}
				}
			case "partial-byte-removal":
				if fs.calls != 1 || s.calls != 0 {
					t.Fatal("partial removal crossed metadata boundary", fs.calls, s.calls)
				}
				if _, err := os.Stat(filepath.Join(dir, "first")); !os.IsNotExist(err) {
					t.Fatal("partial effect not reached", err)
				}
				if data, err := os.ReadFile(filepath.Join(dir, "second")); err != nil || string(data) != "owned payload" {
					t.Fatal("residual bytes lost", err)
				}
				if err := statefs.VerifyPublishedMarker(dir, fs.Kind()); err == nil {
					t.Fatal("partial deletion remains reusable")
				}
			default:
				if fs.calls != 1 || s.calls != 1 {
					t.Fatal("metadata cut not reached", fs.calls, s.calls)
				}
				if _, err := os.Lstat(dir); !os.IsNotExist(err) {
					t.Fatal("byte removal did not finish", err)
				}
			}
		})
	}
}

// These observers preserve the real state layout and SQLite writer. A lost reply
// is injected only after the actual metadata commit, then checked by a peer.
type issue171RemovalStore struct {
	*storeSQLite.Store
	cut   string
	err   error
	calls int
}

func (s *issue171RemovalStore) DeleteState(ctx context.Context, id string) error {
	s.calls++
	if s.cut == "bytes-removed-metadata-rejected" {
		return s.err
	}
	if err := s.Store.DeleteState(ctx, id); err != nil {
		return err
	}
	if s.cut == "metadata-committed-reply-lost" {
		return s.err
	}
	return nil
}

type issue171CallerRemovalFS struct {
	statefs.StateFS
	cut   string
	err   error
	t     *testing.T
	dir   string
	calls int
}

func (f *issue171CallerRemovalFS) CheckRemoval(context.Context, string) error {
	if f.cut == "preflight-refused" {
		return f.err
	}
	return nil
}
func (f *issue171CallerRemovalFS) RemovePath(ctx context.Context, dir string) error {
	f.calls++
	if dir != f.dir {
		f.t.Fatal("wrong deletion target", dir)
	}
	if _, err := os.Lstat(statefs.PublishedMarkerPath(dir, f.Kind())); !os.IsNotExist(err) {
		f.t.Fatal("caller entered backend with reusable state", err)
	}
	if f.cut == "partial-byte-removal" {
		if err := os.Remove(filepath.Join(dir, "first")); err != nil {
			return err
		}
		return f.err
	}
	return f.StateFS.RemovePath(ctx, dir)
}
