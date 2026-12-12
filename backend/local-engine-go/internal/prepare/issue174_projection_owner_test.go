// Audited reuse: issue173-completion-program-2026-12-07.md F05.
package prepare

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// T03/O02 isolate the filesystem owner's authority port. This observer checks
// the exact reference and current admission on every call; it is not a SQLite
// or native absence proof. W/T independently qualify those concrete owners.
type issue174ProjectionAuthority struct {
	job                            string
	intent                         queue.FinalizationSnapshot
	allocation, resume, cleanup    error
	allocations, resumes, cleanups int
}

func (a *issue174ProjectionAuthority) CheckLiquibaseProjectionAllocation(ctx context.Context, job string) error {
	a.allocations++
	if err := ctx.Err(); err != nil {
		return err
	}
	if job != a.job {
		return errLiquibaseProjection
	}
	return a.allocation
}
func (a *issue174ProjectionAuthority) CheckLiquibaseProjectionResume(ctx context.Context, job string) error {
	a.resumes++
	if err := ctx.Err(); err != nil {
		return err
	}
	if job != a.job {
		return errLiquibaseProjection
	}
	return a.resume
}
func (a *issue174ProjectionAuthority) CheckLiquibaseProjectionCleanup(ctx context.Context, i queue.FinalizationSnapshot) error {
	a.cleanups++
	if err := ctx.Err(); err != nil {
		return err
	}
	if !reflect.DeepEqual(i, a.intent) {
		return errLiquibaseProjection
	}
	return a.cleanup
}

func newIssue174Projection(t *testing.T) (*liquibaseProjectionOwner, *liquibaseProjectionJob, *liquibaseProjectionCopy, *issue174ProjectionAuthority) {
	t.Helper()
	a := &issue174ProjectionAuthority{job: "issue174-projection"}
	a.intent = queue.FinalizationSnapshot{JobID: a.job, Digest: "sha256:" + strings.Repeat("a", 64)}
	o, err := newLiquibaseProjectionOwner(filepath.Join(t.TempDir(), "materialized"), a)
	if err != nil {
		t.Fatal(err)
	}
	j, err := o.OpenJob(t.Context(), a.job)
	if err != nil {
		t.Fatal(err)
	}
	c, err := j.AllocateCopy(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{c.Settings, c.Sources, c.Driver} {
		if err := os.Mkdir(filepath.Join(dir, "nested"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "nested", "owned"), []byte("owned disposable payload\n"), 0400); err != nil {
			t.Fatal(err)
		}
	}
	return o, j, c, a
}

// Include names, entry kind/mode and exact bytes, so preflight refusal cannot
// hide earlier removal or a permissions change to an otherwise valid payload.
func issue174ProjectionInventory(t *testing.T, root string) map[string]string {
	t.Helper()
	items := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, os.ErrNotExist) && path == root {
			return nil
		}
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		value := info.Mode().String()
		if info.Mode().IsRegular() {
			bytes, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			value += fmt.Sprintf(":%x", sha256.Sum256(bytes))
		}
		items[filepath.ToSlash(rel)] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func TestIssue174ProjectionOwnerLifecycle(t *testing.T) {
	o, j, c, a := newIssue174Projection(t)
	ref, err := c.protectedRef(strings.Repeat("b", 24))
	if err != nil {
		t.Fatal(err)
	}
	before := issue174ProjectionInventory(t, o.root)
	reopened, err := o.reopenCopy(t.Context(), a.job, ref)
	if err != nil || reopened.root != c.root || !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
		t.Fatal("reopen replaced or changed owned projection", err)
	}
	other, err := j.AllocateCopy(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(j.root, "owner.json")); err != nil {
		t.Fatal("per-copy close removed job ownership", err)
	}
	if _, err := os.Stat(other.root); err != nil {
		t.Fatal("per-copy close removed another copy", err)
	}
	if err := c.Close(); err != nil {
		t.Fatal("repeated copy close failed", err)
	}
	if _, err := o.reopenCopy(t.Context(), a.job, ref); err == nil {
		t.Fatal("missing original copy was silently replaced")
	}
	if err := o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent); err == nil {
		t.Fatal("live job namespace certified absent")
	}
	if err := o.CleanupJob(t.Context(), a.intent); err != nil {
		t.Fatal(err)
	}
	if err := o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent); err != nil {
		t.Fatal(err)
	}
	if err := o.CleanupJob(t.Context(), a.intent); err != nil {
		t.Fatal("repeated cleanup failed", err)
	}
	if a.resumes != 2 || a.allocations != 3 || a.cleanups != 4 {
		t.Fatal("owner did not recheck current authority", a.resumes, a.allocations, a.cleanups)
	}
}

func TestIssue174ProjectionOwnerAuthority(t *testing.T) {
	for _, operation := range []string{"open", "allocate", "resume", "cleanup", "absence"} {
		t.Run(operation, func(t *testing.T) {
			o, j, c, a := newIssue174Projection(t)
			ref, err := c.protectedRef(strings.Repeat("b", 24))
			if err != nil {
				t.Fatal(err)
			}
			before := issue174ProjectionInventory(t, o.root)
			a.allocation, a.resume, a.cleanup = errIssue174WorkflowRefused, errIssue174WorkflowRefused, errIssue174WorkflowRefused
			switch operation {
			case "open":
				_, err = o.OpenJob(t.Context(), a.job)
			case "allocate":
				_, err = j.AllocateCopy(t.Context())
			case "resume":
				_, err = o.reopenCopy(t.Context(), a.job, ref)
			case "cleanup":
				err = o.CleanupJob(t.Context(), a.intent)
			case "absence":
				err = o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent)
			}
			if !errors.Is(err, errIssue174WorkflowRefused) || !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
				t.Fatal("refused authority changed filesystem", err)
			}
		})
	}
}

func TestIssue174ProjectionOwnershipPublicationResume(t *testing.T) {
	for _, cut := range []string{"before:ownership_publish", "after:ownership_publish"} {
		t.Run(cut, func(t *testing.T) {
			a := &issue174ProjectionAuthority{job: "publication"}
			o, err := newLiquibaseProjectionOwner(filepath.Join(t.TempDir(), "materialized"), a)
			if err != nil {
				t.Fatal(err)
			}
			o.hook = func(point string) error {
				if point == cut {
					return errIssue174WorkflowRefused
				}
				return nil
			}
			j, err := o.OpenJob(t.Context(), a.job)
			if !errors.Is(err, errIssue174WorkflowRefused) || j != nil {
				t.Fatal("publication cut returned usable ownership", err)
			}
			o.hook = nil
			j, err = o.OpenJob(t.Context(), a.job)
			if err != nil {
				t.Fatal("interrupted marker could not resume", err)
			}
			bytes, err := os.ReadFile(filepath.Join(j.root, "owner.json"))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := o.OpenJob(t.Context(), a.job); err != nil {
				t.Fatal(err)
			}
			after, err := os.ReadFile(filepath.Join(j.root, "owner.json"))
			if err != nil || string(bytes) != string(after) {
				t.Fatal("reopen overwrote published ownership", err)
			}
		})
	}
}

func TestIssue174ProjectionCleanupContinuation(t *testing.T) {
	for _, point := range []string{"payload_remove", "copy_remove", "staging_remove", "owner_remove", "job_remove"} {
		for _, when := range []string{"before:", "after:"} {
			for _, cancelled := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s%s/cancel_%t", when, point, cancelled), func(t *testing.T) {
					o, j, _, a := newIssue174Projection(t)
					if err := os.WriteFile(filepath.Join(j.root, "owner.pending"), []byte("interrupted staging"), 0600); err != nil {
						t.Fatal(err)
					}
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					hits := 0
					o.hook = func(cut string) error {
						if cut == when+point {
							hits++
							if cancelled {
								cancel()
								return ctx.Err()
							}
							return errIssue174WorkflowRefused
						}
						return nil
					}
					err := o.CleanupJob(ctx, a.intent)
					want := errIssue174WorkflowRefused
					if cancelled {
						want = context.Canceled
					}
					if hits != 1 || !errors.Is(err, want) {
						t.Fatal("cleanup missed its actual boundary", hits, err)
					}
					o.hook = nil
					if err := o.CleanupJob(t.Context(), a.intent); err != nil {
						t.Fatal("partial cleanup lost original locator", err)
					}
					if err := o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent); err != nil {
						t.Fatal("continued cleanup did not prove absence", err)
					}
				})
			}
		}
	}
}

func TestIssue174ProjectionCorruptNamespace(t *testing.T) {
	for _, variant := range []string{"missing-marker", "marker-directory", "marker-json", "marker-revision", "marker-job", "marker-key", "marker-spacing", "marker-extra-field", "marker-oversize", "pending-directory", "unknown-job-entry", "unknown-copy-name", "copy-entry-file", "unknown-copy-child"} {
		t.Run(variant, func(t *testing.T) {
			o, j, c, a := newIssue174Projection(t)
			ref, err := c.protectedRef(strings.Repeat("b", 24))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := o.reopenCopy(t.Context(), a.job, ref); err != nil {
				t.Fatal("positive namespace cannot reopen", err)
			}
			marker := filepath.Join(j.root, "owner.json")
			original, err := os.ReadFile(marker)
			if err != nil {
				t.Fatal(err)
			}
			write := func(path string, data []byte) {
				t.Helper()
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			mkdir := func(path string) {
				t.Helper()
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			}
			switch variant {
			case "missing-marker", "marker-directory":
				if err := os.Remove(marker); err != nil {
					t.Fatal(err)
				}
				if variant == "marker-directory" {
					mkdir(marker)
				}
			case "marker-json":
				write(marker, []byte("{"))
			case "marker-spacing":
				write(marker, append([]byte(" "), original...))
			case "marker-extra-field":
				write(marker, []byte(strings.Replace(string(original), `"revision":1`, `"revision":1,"extra":true`, 1)))
			case "marker-oversize":
				write(marker, []byte(strings.Repeat("x", 65537)))
			case "marker-revision", "marker-job", "marker-key":
				var owner projectionOwnership
				if err := json.Unmarshal(original, &owner); err != nil {
					t.Fatal(err)
				}
				if variant == "marker-revision" {
					owner.Revision = 2
				}
				if variant == "marker-job" {
					owner.JobID = "foreign"
				}
				if variant == "marker-key" {
					owner.Key = strings.Repeat("f", 64)
				}
				bytes, err := json.Marshal(owner)
				if err != nil {
					t.Fatal(err)
				}
				write(marker, bytes)
			case "pending-directory":
				mkdir(filepath.Join(j.root, "owner.pending"))
			case "unknown-job-entry":
				write(filepath.Join(j.root, "foreign"), []byte("must survive refusal"))
			case "unknown-copy-name":
				mkdir(filepath.Join(j.root, "copies", "not-owned"))
			case "copy-entry-file":
				write(filepath.Join(j.root, "copies", "copy-"+strings.Repeat("f", 32)), []byte("must survive refusal"))
			case "unknown-copy-child":
				write(filepath.Join(c.root, "foreign"), []byte("must survive refusal"))
			}
			before := issue174ProjectionInventory(t, o.root)
			if err := o.CleanupJob(t.Context(), a.intent); err == nil {
				t.Fatal("ambiguous namespace granted destructive cleanup")
			}
			if err := c.Close(); err == nil {
				t.Fatal("per-copy close bypassed whole-namespace validation")
			}
			if handle, err := o.reopenCopy(t.Context(), a.job, ref); err == nil || handle != nil {
				t.Fatal("ambiguous namespace reopened a usable copy")
			}
			if !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
				t.Fatal("preflight refusal changed a legitimate or foreign entry")
			}
		})
	}
}
