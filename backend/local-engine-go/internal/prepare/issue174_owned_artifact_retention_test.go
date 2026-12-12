package prepare

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// OA02 observes actual retained staging/owner bytes after each marker fault.
// This supplements durability controls without changing their assertions.
func TestOA02ExactRetainedMarkerBytes(t *testing.T) {
	control := &oaMarker{}
	owner, authority := oaOwner(t, nil, control)
	job, err := owner.OpenJob(t.Context(), authority.job)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile(filepath.Join(job.root, "owner.json"))
	if err != nil || len(expected) == 0 {
		t.Fatal("native marker control", err)
	}
	for _, cut := range []string{"create", "partial-open", "write", "partial-write", "sync", "close", "publish", "publish-lost", "directory-sync", "directory-sync-lost"} {
		t.Run(cut, func(t *testing.T) {
			marker := &oaMarker{fail: cut}
			owner, authority := oaOwner(t, nil, marker)
			got, err := owner.OpenJob(t.Context(), authority.job)
			if err == nil || got != nil {
				t.Fatal("refusal returned usable handle", err)
			}
			root := owner.job(authority.job).root
			published := cut == "publish-lost" || cut == "directory-sync" || cut == "directory-sync-lost"
			for _, name := range []string{"owner.pending", "owner.json"} {
				data, err := os.ReadFile(filepath.Join(root, name))
				exists := (name == "owner.json" && published) || (name == "owner.pending" && !published && cut != "create")
				if !exists {
					if !os.IsNotExist(err) {
						t.Fatal("unexpected ownership file", name, err)
					}
					continue
				}
				want := expected
				if cut == "partial-open" || cut == "write" {
					want = nil
				}
				if cut == "partial-write" {
					want = expected[:len(expected)/2]
				}
				if err != nil || !bytes.Equal(data, want) {
					t.Fatal("lost exact retained bytes", name, err, len(data), len(want))
				}
			}
		})
	}
}

// OA04: late inspection failure cannot remove an earlier validated payload.
func TestOA04ValidationBeforeDeletion(t *testing.T) {
	setup := func(t *testing.T) (*liquibaseProjectionOwner, *issue174ProjectionAuthority, *oaOps, string) {
		t.Helper()
		ops := &oaOps{}
		owner, authority := oaOwner(t, ops, nil)
		job, err := owner.OpenJob(t.Context(), authority.job)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			copy, err := job.AllocateCopy(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			oaPayload(t, copy)
		}
		cas := filepath.Join(filepath.Dir(owner.root), "immutable-cas")
		if err := os.WriteFile(cas, []byte("CAS bytes"), 0600); err != nil {
			t.Fatal(err)
		}
		return owner, authority, ops, cas
	}
	owner, authority, ops, _ := setup(t)
	ops.record = true
	if err := owner.CleanupJob(t.Context(), authority.intent); err != nil {
		t.Fatal("native cleanup control", err)
	}
	ops.record = false
	trace := ops.calls
	firstEffect := len(trace)
	for i, call := range trace {
		if call.op == "remove" || call.op == "chmod" {
			firstEffect = i
			break
		}
	}
	if firstEffect == len(trace) {
		t.Fatal("control did not remove owned bytes")
	}
	for _, kind := range []string{"lstat", "read-dir", "read-file", "walk", "walk-read"} {
		index := -1
		for i := 0; i < firstEffect; i++ {
			if trace[i].op == kind {
				index = i
			}
		}
		if kind == "lstat" {
			// The native walk callback inspects this directory before reading children.
			lastRead := -1
			for i := 0; i < firstEffect; i++ {
				if trace[i].op == "walk-read" {
					lastRead = i
				}
			}
			index = -1
			if lastRead >= 0 {
				for i := lastRead + 1; i < firstEffect; i++ {
					if trace[i].op == "lstat" && trace[i].path == trace[lastRead].path {
						index = i
						break
					}
				}
			}
		}
		if index < 0 {
			t.Fatal("control missed inspection boundary", kind)
		}
		t.Run(kind, func(t *testing.T) {
			owner, authority, ops, cas := setup(t)
			before := issue174ProjectionInventory(t, owner.root)
			ops.record, ops.failAt = true, index+1
			err := owner.CleanupJob(t.Context(), authority.intent)
			ops.record = false
			if err == nil || ops.hits != 1 || len(ops.calls) != index+1 || ops.calls[index].op != kind {
				t.Fatal("missed reached refusal", err, ops.hits)
			}
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, owner.root)) {
				t.Fatal("inspection refusal changed the owned inventory")
			}
			checkCAS := func() {
				t.Helper()
				b, e := os.ReadFile(cas)
				if e != nil || string(b) != "CAS bytes" {
					t.Fatal("cleanup changed CAS", e)
				}
			}
			checkCAS()
			if e := owner.CleanupJob(t.Context(), authority.intent); e != nil {
				t.Fatal("retry lost owner locator", e)
			}
			if e := owner.VerifyLiquibaseProjectionsAbsent(t.Context(), authority.intent); e != nil {
				t.Fatal(e)
			}
			checkCAS()
		})
	}
}
