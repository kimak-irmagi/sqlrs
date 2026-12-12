package prepare

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// OA01–OA05 in issue173-coverage-boundary-amendment-2026-12-08.md.
// All filesystem successes are native; one reached boundary may refuse.
var errOA = errors.New("owned artifact IO refused")

type oaCall struct{ op, path string }
type oaOps struct {
	fileops.Native
	record       bool
	calls        []oaCall
	failAt, hits int
	sibling, cas string
}

func (o *oaOps) step(op, p string) error {
	if !o.record {
		return nil
	}
	o.calls = append(o.calls, oaCall{op, p})
	if len(o.calls) == o.failAt {
		o.hits++
		return errOA
	}
	return nil
}
func (o *oaOps) Lstat(p string) (fs.FileInfo, error) {
	if e := o.step("lstat", p); e != nil {
		return nil, e
	}
	return o.Native.Lstat(p)
}
func (o *oaOps) Mkdir(p string, m fs.FileMode) error {
	if e := o.step("mkdir", p); e != nil {
		return e
	}
	return o.Native.Mkdir(p, m)
}
func (o *oaOps) ReadDir(p string) ([]fs.DirEntry, error) {
	if e := o.step("read-dir", p); e != nil {
		return nil, e
	}
	return o.Native.ReadDir(p)
}
func (o *oaOps) ReadFile(p string) ([]byte, error) {
	if e := o.step("read-file", p); e != nil {
		return nil, e
	}
	return o.Native.ReadFile(p)
}
func (o *oaOps) WalkDir(p string, v fs.WalkDirFunc) error {
	if e := o.step("walk", p); e != nil {
		return e
	}
	return o.Native.WalkDir(p, func(p string, d fs.DirEntry, e error) error {
		if e == nil && d.IsDir() {
			if refused := o.step("walk-read", p); refused != nil {
				return v(p, d, refused)
			}
		}
		return v(p, d, e)
	})
}
func (o *oaOps) Remove(p string) error {
	if e := o.step("remove", p); e != nil {
		return e
	}
	return o.Native.Remove(p)
}
func (o *oaOps) Chmod(p string, m fs.FileMode) error {
	if e := o.step("chmod", p); e != nil {
		return e
	}
	return o.Native.Chmod(p, m)
}
func (o *oaOps) MkdirAll(p string, m fs.FileMode) error {
	if e := o.step("mkdir-all", p); e != nil {
		return e
	}
	return o.Native.MkdirAll(p, m)
}
func (o *oaOps) WriteFile(p string, b []byte, m fs.FileMode) error {
	if e := o.step("write-file", p); e != nil {
		return e
	}
	return o.Native.WriteFile(p, b, m)
}

type oaMarker struct {
	nativeProjectionMarkerIO
	fail                                            string
	creates, writes, syncs, closes, publishes, dirs int
}
type oaPending struct {
	projectionPendingFile
	o      *oaMarker
	closed bool
}

func (o *oaMarker) CreatePending(p string) (projectionPendingFile, error) {
	o.creates++
	if o.fail == "create" {
		return nil, errOA
	}
	f, e := o.nativeProjectionMarkerIO.CreatePending(p)
	if e != nil {
		return nil, e
	}
	w := &oaPending{projectionPendingFile: f, o: o}
	if o.fail == "partial-open" {
		return w, errOA
	}
	return w, nil
}
func (f *oaPending) Write(b []byte) (int, error) {
	f.o.writes++
	if f.o.fail == "write" {
		return 0, errOA
	}
	if f.o.fail == "partial-write" {
		n, e := f.projectionPendingFile.Write(b[:len(b)/2])
		return n, errors.Join(e, errOA)
	}
	return f.projectionPendingFile.Write(b)
}
func (f *oaPending) Sync() error {
	f.o.syncs++
	if f.o.fail == "sync" {
		return errOA
	}
	return f.projectionPendingFile.Sync()
}
func (f *oaPending) Close() error {
	if f.closed {
		panic("pending closed twice")
	}
	f.closed = true
	f.o.closes++
	e := f.projectionPendingFile.Close()
	if f.o.fail == "close" {
		return errors.Join(e, errOA)
	}
	return e
}
func (o *oaMarker) PublishOwner(from, to string) error {
	o.publishes++
	if o.fail == "publish" {
		return errOA
	}
	e := o.nativeProjectionMarkerIO.PublishOwner(from, to)
	if e == nil && o.fail == "publish-lost" {
		return errOA
	}
	return e
}
func (o *oaMarker) SyncDirectory(p string) error {
	o.dirs++
	if o.fail == "directory-sync" {
		return errOA
	}
	e := o.nativeProjectionMarkerIO.SyncDirectory(p)
	if e == nil && o.fail == "directory-sync-lost" {
		return errOA
	}
	return e
}
func oaOwner(t *testing.T, ops fileops.Ops, marker projectionMarkerIO) (*liquibaseProjectionOwner, *issue174ProjectionAuthority) {
	t.Helper()
	a := &issue174ProjectionAuthority{job: "oa-job", intent: queue.FinalizationSnapshot{JobID: "oa-job", Digest: "sha256:" + strings.Repeat("a", 64)}}
	o, e := newLiquibaseProjectionOwnerWithIO(filepath.Join(t.TempDir(), "owned"), a, ownedArtifactIO{ops: ops, marker: marker})
	if e != nil {
		t.Fatal(e)
	}
	return o, a
}
func oaPayload(t *testing.T, c *liquibaseProjectionCopy) {
	t.Helper()
	for _, p := range []string{c.Settings, c.Sources, c.Driver} {
		if e := os.Mkdir(filepath.Join(p, "nested"), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(p, "nested", "payload"), []byte("owned bytes"), 0400); e != nil {
			t.Fatal(e)
		}
	}
}

func TestOA02MarkerDurabilityAndReopen(t *testing.T) {
	control := &oaMarker{}
	o, a := oaOwner(t, nil, control)
	j, e := o.OpenJob(t.Context(), a.job)
	if e != nil || j == nil || control.creates != 1 || control.closes != 1 || control.dirs != 1 {
		t.Fatal("native marker control", e)
	}
	for _, cut := range []string{"create", "partial-open", "write", "partial-write", "sync", "close", "publish", "publish-lost", "directory-sync", "directory-sync-lost"} {
		t.Run(cut, func(t *testing.T) {
			m := &oaMarker{fail: cut}
			o, a := oaOwner(t, nil, m)
			j, e := o.OpenJob(t.Context(), a.job)
			if e == nil || j != nil {
				t.Fatal("failed marker returned authority", e)
			}
			root := o.job(a.job).root
			if _, e := os.Lstat(filepath.Join(root, "copies")); !os.IsNotExist(e) {
				t.Fatal("payload before durable marker", e)
			}
			if cut != "create" && m.closes != 1 {
				t.Fatal("real handle not closed once", m.closes)
			}
			published := cut == "publish-lost" || cut == "directory-sync" || cut == "directory-sync-lost"
			var marker []byte
			if published {
				marker, e = os.ReadFile(filepath.Join(root, "owner.json"))
				if e != nil {
					t.Fatal(e)
				}
			}
			creates, writes, publishes, dirs := m.creates, m.writes, m.publishes, m.dirs
			m.fail = ""
			j, e = o.OpenJob(t.Context(), a.job)
			if e != nil || j == nil {
				t.Fatal("reopen failed", e)
			}
			if m.dirs != dirs+1 {
				t.Fatal("reopen skipped directory sync", m.dirs, dirs)
			}
			if published {
				after, e := os.ReadFile(filepath.Join(root, "owner.json"))
				if e != nil || !reflect.DeepEqual(after, marker) || m.creates != creates || m.writes != writes || m.publishes != publishes {
					t.Fatal("marked reopen rewrote marker", e)
				}
			}
			a.allocation = errOA
			if got, e := o.OpenJob(t.Context(), a.job); e == nil || got != nil {
				t.Fatal("reopen bypassed DB authority")
			}
		})
	}
}

func TestOA03To05ProjectionFilesystemCuts(t *testing.T) {
	for _, phase := range []string{"open", "allocate", "validate", "copy-close", "job-cleanup"} {
		t.Run(phase, func(t *testing.T) {
			setup := func(t *testing.T) (*liquibaseProjectionOwner, *liquibaseProjectionJob, *liquibaseProjectionCopy, *oaOps, *issue174ProjectionAuthority) {
				t.Helper()
				ops := &oaOps{}
				o, a := oaOwner(t, ops, nil)
				ops.cas = filepath.Join(filepath.Dir(o.root), "cas")
				if e := os.WriteFile(ops.cas, []byte("immutable CAS"), 0600); e != nil {
					t.Fatal(e)
				}
				if phase == "open" {
					return o, nil, nil, ops, a
				}
				j, e := o.OpenJob(t.Context(), a.job)
				if e != nil {
					t.Fatal(e)
				}
				if phase == "allocate" {
					return o, j, nil, ops, a
				}
				c, e := j.AllocateCopy(t.Context())
				if e != nil {
					t.Fatal(e)
				}
				oaPayload(t, c)
				if phase == "copy-close" {
					s, e := j.AllocateCopy(t.Context())
					if e != nil {
						t.Fatal(e)
					}
					oaPayload(t, s)
					ops.sibling = s.root
				}
				return o, j, c, ops, a
			}
			run := func(t *testing.T, o *liquibaseProjectionOwner, j *liquibaseProjectionJob, c *liquibaseProjectionCopy, a *issue174ProjectionAuthority) (*liquibaseProjectionCopy, error) {
				switch phase {
				case "open":
					_, e := o.OpenJob(t.Context(), a.job)
					return nil, e
				case "allocate":
					return j.AllocateCopy(t.Context())
				case "validate":
					_, _, e := j.validate()
					return nil, e
				case "copy-close":
					return nil, c.Close()
				case "job-cleanup":
					return nil, o.CleanupJob(t.Context(), a.intent)
				}
				panic("unknown phase")
			}
			o, j, c, ops, a := setup(t)
			ops.record = true
			_, e := run(t, o, j, c, a)
			ops.record = false
			if e != nil {
				t.Fatal("native control", e)
			}
			trace := append([]oaCall(nil), ops.calls...)
			if len(trace) == 0 {
				t.Fatal("no IO")
			}
			for index, call := range trace {
				t.Run(fmt.Sprintf("%03d-%s", index+1, call.op), func(t *testing.T) {
					o, j, c, ops, a := setup(t)
					before := issue174ProjectionInventory(t, o.root)
					var sibling map[string]string
					if ops.sibling != "" {
						sibling = issue174ProjectionInventory(t, ops.sibling)
					}
					ops.record, ops.failAt = true, index+1
					partial, e := run(t, o, j, c, a)
					ops.record = false
					if e == nil || ops.hits != 1 || len(ops.calls) < index+1 || ops.calls[index].op != call.op {
						t.Fatal("missed reached IO refusal", e, ops.hits)
					}
					if phase == "validate" && !reflect.DeepEqual(before, issue174ProjectionInventory(t, o.root)) {
						t.Fatal("inspection refusal changed namespace")
					}
					if partial != nil {
						if phase != "allocate" {
							t.Fatal("unexpected partial copy")
						}
						if _, e := os.Lstat(partial.root); e != nil {
							t.Fatal("lost partial locator", e)
						}
						if e := partial.Close(); e != nil {
							t.Fatal(e)
						}
					}
					if phase == "copy-close" {
						if e := c.Close(); e != nil {
							t.Fatal("continuation", e)
						}
						if e := c.Close(); e != nil {
							t.Fatal("late close", e)
						}
					}
					if phase == "job-cleanup" {
						if e := o.CleanupJob(t.Context(), a.intent); e != nil {
							t.Fatal("continuation", e)
						}
						if e := o.VerifyLiquibaseProjectionsAbsent(t.Context(), a.intent); e != nil {
							t.Fatal(e)
						}
					}
					if sibling != nil && !reflect.DeepEqual(sibling, issue174ProjectionInventory(t, ops.sibling)) {
						t.Fatal("removed sibling copy")
					}
					bytes, e := os.ReadFile(ops.cas)
					if e != nil || string(bytes) != "immutable CAS" {
						t.Fatal("changed CAS", e)
					}
				})
			}
		})
	}
}

type oaQueue struct {
	queue.Store
	*issue174ProjectionAuthority
}
type oaBlockingOps struct {
	fileops.Native
	path             string
	entered, release chan struct{}
	once             sync.Once
}

func (o *oaBlockingOps) Lstat(p string) (fs.FileInfo, error) {
	if p == o.path {
		o.once.Do(func() { close(o.entered); <-o.release })
	}
	return o.Native.Lstat(p)
}
func TestOA01ImmutableSelectionAndUnlockedValidation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "materialized")
	blocked := &oaBlockingOps{path: root, entered: make(chan struct{}), release: make(chan struct{})}
	a := &issue174ProjectionAuthority{job: "oa-job"}
	m := &PrepareService{queue: &oaQueue{issue174ProjectionAuthority: a}, containerLiquibase: &LiquibaseContainerDeps{MaterializedRoot: root}, ownedIO: ownedArtifactIO{ops: blocked}}
	var release sync.Once
	unblock := func() { release.Do(func() { close(blocked.release) }) }
	defer unblock()
	done := make(chan error, 1)
	go func() { _, e := m.localLiquibaseProjectionOwner(true); done <- e }()
	select {
	case <-blocked.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("validation not reached")
	}
	selected := make(chan ownedArtifactIO, 1)
	go func() { selected <- m.localOwnedArtifactIO() }()
	select {
	case io := <-selected:
		if io.ops != blocked || io.marker == nil {
			t.Fatal("wrong selection")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("IO retained selection mutex")
	}
	unblock()
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	owner, e := m.localLiquibaseProjectionOwner(true)
	if e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(root); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(root, []byte("substituted"), 0600); e != nil {
		t.Fatal(e)
	}
	if got, e := m.localLiquibaseProjectionOwner(true); e == nil || got != nil {
		t.Fatal("cached owner skipped validation")
	}
	if e := os.Remove(root); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	if got, e := m.localLiquibaseProjectionOwner(true); e != nil || got != owner {
		t.Fatal("cached identity changed", e)
	}
	second := &PrepareService{ownedIO: ownedArtifactIO{ops: &oaOps{}}}
	if second.localOwnedArtifactIO().ops == blocked || m.localOwnedArtifactIO().ops != blocked {
		t.Fatal("service capability leaked")
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if m.localOwnedArtifactIO().ops != blocked {
				t.Error("selection changed")
			}
		}()
	}
	wg.Wait()
}

// OA03: the filesystem supplies a real EEXIST at the generated copy name.
// No random source or FileInfo is replaced; allocation must not adopt it.
type oaCollisionOps struct {
	fileops.Native
	path string
}

func (o *oaCollisionOps) Mkdir(p string, m fs.FileMode) error {
	if o.path == "" && projectionCopyPattern.MatchString(filepath.Base(p)) {
		if e := o.Native.Mkdir(p, m); e != nil {
			return e
		}
		o.path = p
		if e := os.WriteFile(filepath.Join(p, "existing"), []byte("not this allocation"), 0600); e != nil {
			return e
		}
	}
	return o.Native.Mkdir(p, m)
}
func TestOA03ExistingCopyIsNotAdopted(t *testing.T) {
	ops := &oaCollisionOps{}
	o, a := oaOwner(t, ops, nil)
	j, e := o.OpenJob(t.Context(), a.job)
	if e != nil {
		t.Fatal(e)
	}
	marker, e := os.ReadFile(filepath.Join(j.root, "owner.json"))
	if e != nil {
		t.Fatal(e)
	}
	c, e := j.AllocateCopy(t.Context())
	if e == nil || c != nil || ops.path == "" {
		t.Fatal("existing copy granted allocation", e)
	}
	bytes, e := os.ReadFile(filepath.Join(ops.path, "existing"))
	if e != nil || string(bytes) != "not this allocation" {
		t.Fatal("existing copy changed", e)
	}
	after, e := os.ReadFile(filepath.Join(j.root, "owner.json"))
	if e != nil || !reflect.DeepEqual(after, marker) {
		t.Fatal("collision changed job marker", e)
	}
}
func TestOA01ConcurrentFirstSelection(t *testing.T) {
	ops := &oaOps{}
	m := &PrepareService{ownedIO: ownedArtifactIO{ops: ops}}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			selected := m.localOwnedArtifactIO()
			if selected.ops != ops || selected.marker == nil {
				t.Error("first selection disagreed")
			}
		}()
	}
	wg.Wait()
	m.ownedIO = ownedArtifactIO{}
	if m.localOwnedArtifactIO().ops != ops {
		t.Fatal("frozen selection replaced")
	}
}
