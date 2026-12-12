//go:build liquibase_search_path_native

package prepare

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/deletion"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// D01/F13 observations retain the real native runtime and unchanged command.
// Docker inspection and /proc observations never supply cleanup/replay proof.
// See liquibase-search-path-tests.md section 9 and the completion programme.
type issue173IsolationRuntime struct {
	*searchEngineCaptureObservation
	workdir      string
	observations int
	problems     []error
}

func (r *issue173IsolationRuntime) problem(err error) {
	if err != nil {
		r.problems = append(r.problems, err)
	}
}

// Observe the exact allocated parent before every real child. Bound SQLRS
// inputs must be read-only; private capture must remain in the container layer.
func (r *issue173IsolationRuntime) inspectInputs(ctx context.Context, id string) {
	raw, err := exec.CommandContext(ctx, "docker", "inspect", id).Output()
	if err != nil {
		r.problem(fmt.Errorf("native source mount inspection: %w", err))
		return
	}
	var views []struct {
		ID     string `json:"Id"`
		Config struct{ WorkingDir string }
		Mounts []struct {
			Type, Source, Destination string
			RW                        bool
		}
	}
	if err := json.Unmarshal(raw, &views); err != nil || len(views) != 1 || views[0].ID != id {
		r.problem(fmt.Errorf("native exact parent inspection unavailable"))
		return
	}
	if views[0].Config.WorkingDir != r.workdir {
		r.problem(fmt.Errorf("native parent logical working directory differs from admission"))
	}
	sources := 0
	for _, m := range views[0].Mounts {
		if m.Destination == "/" || m.Destination == "/sqlrs" || m.Destination == "/sqlrs/capture" || strings.HasPrefix(m.Destination, "/sqlrs/capture/") {
			r.problem(fmt.Errorf("covering/private capture bind observed"))
			continue
		}
		if strings.HasPrefix(m.Destination, "/sqlrs/") && (m.Type != "bind" || m.Source == "" || m.RW) {
			r.problem(fmt.Errorf("SQLRS input was not a read-only bind"))
		}
		if !strings.HasPrefix(m.Destination, "/sqlrs/view/") {
			continue
		}
		sources++
		if m.RW || m.Type != "bind" || m.Source == "" {
			continue // The failed mount assertion grants no write-probe permission.
		}
		// Operands are separate argv entries. The fixed script touches only its
		// test-owned probe and removes that probe if a protection is broken.
		script := `test ! -e "$1/.issue173-isolation-probe" || exit 2; if touch "$1/.issue173-isolation-probe" 2>/dev/null; then rm -f "$1/.issue173-isolation-probe"; exit 1; fi; test ! -e "$1/.issue173-isolation-probe"`
		if err := exec.CommandContext(ctx, "docker", "exec", "--user", "1001:1001", id, "/bin/sh", "-c", script, "probe", m.Destination).Run(); err != nil {
			r.problem(fmt.Errorf("native child could write source view: %w", err))
		}
	}
	if sources == 0 {
		r.problem(fmt.Errorf("native parent has no source-view bind"))
	}
}

// /proc is read in the exact allocated container while the unmodified native
// invocation runs. Merely requesting --user or reading image metadata is not
// treated as evidence of the actual Java process UID. Root reads only status;
// /proc cwd would require extra ptrace permission or an interfering UID1001
// observer. The parent working directory is checked separately by inspection.
func (r *issue173IsolationRuntime) InvokeTrackedLiquibaseStep(ctx context.Context, name, dir string, identity engineRuntime.StepCaptureIdentity, args []string, limit int64) (engineRuntime.CompleteStepCapture, error) {
	if len(identity.RunnerID) != 64 {
		r.problem(fmt.Errorf("native parent ID unavailable"))
	}
	r.inspectInputs(ctx, identity.RunnerID)
	type result struct {
		capture engineRuntime.CompleteStepCapture
		err     error
	}
	done := make(chan result, 1)
	go func() {
		capture, err := r.mainPathNativeRuntime.InvokeTrackedLiquibaseStep(ctx, name, dir, identity, args, limit)
		done <- result{capture, err}
	}()
	script := `for proc in /proc/[0-9]*; do
 [ -r "$proc/comm" ] || continue
 IFS= read -r comm < "$proc/comm" || continue
 [ "$comm" = java ] || continue
 uid=$(awk '/^Uid:/{print $2,$3,$4,$5}' "$proc/status") || continue
 gid=$(awk '/^Gid:/{print $2,$3,$4,$5}' "$proc/status") || continue
 printf '%s\t%s\n' "$uid" "$gid"
 done`
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	observed := false
	for {
		select {
		case completed := <-done:
			if !observed {
				r.problem(fmt.Errorf("actual native Liquibase Java process was not observed"))
			}
			return completed.capture, completed.err
		default:
		}
		if observed {
			completed := <-done
			return completed.capture, completed.err
		}
		inspectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		raw, err := exec.CommandContext(inspectCtx, "docker", "exec", "--user", "0", identity.RunnerID, "/bin/sh", "-c", script).Output()
		cancel()
		if err != nil {
			r.problem(fmt.Errorf("native process observation unavailable: %w", err))
			completed := <-done
			return completed.capture, completed.err
		}
		output := strings.TrimSpace(string(raw))
		if output != "" {
			fields := strings.Split(output, "\t")
			if len(fields) != 2 || fields[0] != "1001 1001 1001 1001" || fields[1] != "1001 1001 1001 1001" {
				r.problem(fmt.Errorf("native Java UID/GID differs from D01 contract"))
			} else {
				r.observations++
			}
			observed = true
		}
		select {
		case completed := <-done:
			if !observed {
				r.problem(fmt.Errorf("native Java process ended before observation"))
			}
			return completed.capture, completed.err
		case <-ticker.C:
		}
	}
}

// Complete the already approved D01 read-only/UID/private-parent gate with a
// genuine multi-step normal workflow, fixed data oracle and normal deletion.
func TestIssue173NativeSourceIsolation(t *testing.T) {
	if runtime.GOOS == "linux" && os.Geteuid() == 0 {
		t.Fatal("D01 requires an ordinary non-root Linux engine")
	}
	f := searchEngineNativeFixture(t)
	// t.TempDir's nested child mode is not the private-parent prerequisite.
	// Set that explicit owned fixture input before preparation/invocation;
	// the unchanged assertions below require production to preserve it.
	if runtime.GOOS == "linux" {
		if err := os.Chmod(f.root, 0700); err != nil {
			t.Fatal("private owned host parent fixture", err)
		}
	}
	initialContainers := nativeSessionContainerInventory(t, f.ctx)
	p, err := f.m.prepareRequest(f.req)
	if err != nil {
		t.Fatal(err)
	}
	original := issue174ProjectionInventory(t, f.project)
	parent, err := os.Stat(f.root)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" && parent.Mode().Perm()&0077 != 0 {
		t.Fatal("native host parent was not owner-private")
	}
	observed := &issue173IsolationRuntime{searchEngineCaptureObservation: f.rt, workdir: p.liquibaseContainerWorkDir}
	f.m.runtime = observed
	accepted, err := f.m.Submit(f.ctx, f.req)
	if err != nil {
		t.Fatal(err)
	}
	status, found := f.m.Get(accepted.JobID)
	if !found || status.Status != StatusSucceeded || status.Result == nil {
		t.Fatal("native isolation workflow incomplete", status.Error)
	}
	searchEngineJournal(t, f.ctx, status.Result.DSN)
	if len(observed.problems) != 0 || observed.observations != 3 || len(f.rt.runners) != 3 || len(f.rt.sessionCreates) != 1 {
		t.Fatal("native source/UID observations incomplete", observed.problems, observed.observations, len(f.rt.runners), len(f.rt.sessionCreates))
	}
	if !reflect.DeepEqual(original, issue174ProjectionInventory(t, f.project)) {
		t.Fatal("native source tree or private permissions changed")
	}
	after, err := os.Stat(f.root)
	if err != nil || parent.Mode() != after.Mode() {
		t.Fatal("private host parent permissions changed", err)
	}
	// The public deletion workflow, rather than a fallback, discharges the final
	// instance. Every independently recorded allocation must then be absent.
	manager := explicitDeletionManager(t, f.m, true)
	result, found, err := manager.DeleteInstance(f.ctx, status.Result.InstanceID, deletion.DeleteOptions{})
	if err != nil || !found || result.Outcome != deletion.OutcomeDeleted {
		t.Fatal("native normal deletion incomplete", err)
	}
	for _, id := range f.rt.allocated {
		if err := f.rt.VerifyContainerAbsent(f.ctx, id); err != nil {
			t.Fatal("native owned runtime retained before fallback", err)
		}
	}
	for id := range nativeSessionContainerInventory(t, f.ctx) {
		if _, existed := initialContainers[id]; !existed {
			t.Fatal("an additional native container remains before fallback; qualification is incomplete")
		}
	}
	t.Logf("D01 actual Java UID/GID=1001; source binds read-only; original private parents unchanged; SQL=%d normal-zero-owned=true", len(f.rt.runners))
}
