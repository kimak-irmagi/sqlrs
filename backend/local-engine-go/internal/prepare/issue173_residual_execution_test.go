package prepare

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// Match the existing standalone execution component used by the retained
// execution tests. A managed service is never stripped of its access authority
// to enter this path; native/managed success has separate connected controls.
func issue173ResidualExecution(t *testing.T) (*PrepareService, preparedRequest, *fakeStore, *fakeStateFS, *fakeRuntime) {
	t.Helper()
	catalog, fs, runtime := &fakeStore{}, &fakeStateFS{}, &fakeRuntime{}
	m := newManagerWithDeps(t, catalog, newQueueStore(t), &testDeps{runtime: runtime, statefs: fs})
	p, err := m.prepareRequest(Request{PrepareKind: "psql", ImageID: "image-1", PsqlArgs: []string{"-c", "SELECT 1"}})
	if err != nil {
		t.Fatal(err)
	}
	return m, p, catalog, fs, runtime
}

// E01/E02 in issue173-linux-prepare-residual-2026-12-11.md exercise the
// existing execution orchestrator; publication and SQL calls are observed at
// their existing collaborators. These are not managed/native success proofs.
func issue173ResidualUnpublished(t *testing.T, catalog *fakeStore, m *PrepareService) {
	t.Helper()
	if len(catalog.states) != 0 || len(catalog.instances) != 0 || len(catalog.deletedStates) != 0 {
		t.Fatal("runtime preparation published or deleted catalog entries")
	}
	if sql, ok := m.psql.(*fakePsqlRunner); !ok || len(sql.runs) != 0 {
		t.Fatal("runtime preparation invoked SQL")
	}
}

func TestIssue173ResidualInitializationBoundary(t *testing.T) {
	for _, mode := range []string{"control", "base-directory-refused", "initialization-refused"} {
		t.Run(mode, func(t *testing.T) {
			m, prepared, catalog, fs, runtime := issue173ResidualExecution(t)
			const job = "issue173-residual-initialization"
			createJobRecord(t, m.queue, job, prepared.request, StatusRunning)
			refused := errors.New("residual initialization refused")
			if mode == "base-directory-refused" {
				fs.ensureBaseErr = refused
			} else if mode == "initialization-refused" {
				runtime.initErr = refused
			}
			paths, err := resolveStatePaths(m.stateStoreRoot, prepared.effectiveImageID(), "", fs)
			if err != nil {
				t.Fatal("valid prepared identity has no state layout", err)
			}
			result, failure := m.executor.startRuntime(t.Context(), job, prepared,
				&TaskInput{Kind: "image", ID: prepared.effectiveImageID()})
			issue173ResidualUnpublished(t, catalog, m)
			if mode == "control" {
				if failure != nil || result == nil || result.instance.ID == "" || len(runtime.initCalls) != 1 || len(runtime.startCalls) != 1 || len(fs.cloneCalls) != 1 {
					t.Fatal("successful control lost initialization or runtime", failure)
				}
				if data, err := os.ReadFile(filepath.Join(paths.baseDir, baseInitMarkerName)); err != nil || string(data) != "ok" {
					t.Fatal("successful initialization lost its marker", err)
				}
				if err := runtime.Stop(t.Context(), result.instance.ID); err != nil {
					t.Fatal(err)
				}
				if err := result.cleanup(); err != nil {
					t.Fatal(err)
				}
				return
			}
			if result != nil || failure == nil || failure.Code != "internal_error" || failure.Message != "cannot initialize base state" || failure.Details != refused.Error() {
				t.Fatal("initialization refusal lost its cause/classification", failure)
			}
			wantInit := 0
			if mode == "initialization-refused" {
				wantInit = 1
			}
			if len(runtime.initCalls) != wantInit || len(runtime.startCalls) != 0 || len(fs.cloneCalls) != 0 || len(fs.snapshotCalls) != 0 {
				t.Fatal("initialization refusal advanced into clone/start/snapshot")
			}
			if _, err := os.Stat(filepath.Join(paths.baseDir, baseInitMarkerName)); !os.IsNotExist(err) {
				t.Fatal("failed initialization fabricated a completion marker", err)
			}
		})
	}
}

// Forwarding uses the existing runtime collaborator and log-sink context;
// neither global logger state nor a product injection point is introduced.
type issue173ResidualLoggingRuntime struct {
	*fakeRuntime
}

func (r *issue173ResidualLoggingRuntime) InitBase(ctx context.Context, image, path string) error {
	if sink := engineRuntime.LogSinkFromContext(ctx); sink != nil {
		sink("residual base initialization")
	}
	return r.fakeRuntime.InitBase(ctx, image, path)
}

func (r *issue173ResidualLoggingRuntime) Start(ctx context.Context, request engineRuntime.StartRequest) (engineRuntime.Instance, error) {
	if sink := engineRuntime.LogSinkFromContext(ctx); sink != nil {
		sink("residual runtime start")
	}
	return r.fakeRuntime.Start(ctx, request)
}

func TestIssue173ResidualRuntimeDiagnostics(t *testing.T) {
	m, prepared, catalog, _, runtime := issue173ResidualExecution(t)
	const job, foreign = "issue173-residual-diagnostics", "issue173-foreign-diagnostics"
	createJobRecord(t, m.queue, job, prepared.request, StatusRunning)
	createJobRecord(t, m.queue, foreign, prepared.request, StatusRunning)
	m.runtime = &issue173ResidualLoggingRuntime{fakeRuntime: runtime}
	result, failure := m.executor.startRuntime(t.Context(), job, prepared,
		&TaskInput{Kind: "image", ID: prepared.effectiveImageID()})
	if failure != nil || result == nil || len(runtime.initCalls) != 1 || len(runtime.startCalls) != 1 {
		t.Fatal("diagnostic forwarding changed successful execution", failure)
	}
	issue173ResidualUnpublished(t, catalog, m)
	events, found, _, err := m.EventsSince(job, 0)
	if err != nil || !found {
		t.Fatal("diagnostics lost their job", err)
	}
	var markers []string
	for _, event := range events {
		if event.Message == "docker: residual base initialization" || event.Message == "docker: residual runtime start" {
			markers = append(markers, event.Message)
		}
	}
	if !reflect.DeepEqual(markers, []string{"docker: residual base initialization", "docker: residual runtime start"}) {
		t.Fatal("diagnostics lost prefix, ordering or single delivery", markers)
	}
	events, found, _, err = m.EventsSince(foreign, 0)
	if err != nil || !found || len(events) != 0 {
		t.Fatal("runtime diagnostics leaked to a different job", err, events)
	}
	if err := runtime.Stop(t.Context(), result.instance.ID); err != nil {
		t.Fatal(err)
	}
	if err := result.cleanup(); err != nil {
		t.Fatal(err)
	}
}
