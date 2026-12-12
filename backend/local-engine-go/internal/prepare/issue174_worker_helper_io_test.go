// Audited F05/F07 reuse: existing native OS/provider capabilities only.
package prepare

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// O02/W02: reuse S01's existing provider FileOps. Engine-owned helper bytes
// must be durably published, reread and materialized before the corresponding
// executor can start. No new product seam or global filesystem replacement.
type issue174WorkerHelperOps struct {
	fileops.Native
	plan, step, fail string
	trace            []string
}

func (o *issue174WorkerHelperOps) blob(path string) string {
	if filepath.Base(filepath.Dir(path)) != "blobs" {
		return ""
	}
	if filepath.Base(path) == strings.TrimPrefix(o.plan, "sha256:") {
		return "plan"
	}
	if filepath.Base(path) == strings.TrimPrefix(o.step, "sha256:") {
		return "step"
	}
	return ""
}
func (o *issue174WorkerHelperOps) hit(label string) error {
	if label == "" {
		return nil
	}
	o.trace = append(o.trace, label)
	if label == o.fail {
		return errIssue174WorkflowRefused
	}
	return nil
}
func (o *issue174WorkerHelperOps) Link(from, to string) error {
	label := ""
	if kind := o.blob(to); kind != "" {
		label = kind + "-publish"
	}
	if filepath.Base(to) == "capture.sh" {
		label = "plan-materialize"
	}
	if filepath.Base(to) == "step-capture.sh" {
		label = "step-materialize"
	}
	if err := o.hit(label); err != nil {
		return err
	}
	return o.Native.Link(from, to)
}
func (o *issue174WorkerHelperOps) ReadFile(path string) ([]byte, error) {
	data, err := o.Native.ReadFile(path)
	if err == nil {
		if kind := o.blob(path); kind != "" {
			if refused := o.hit(kind + "-read"); refused != nil {
				return nil, refused
			}
		}
	}
	return data, err
}
func issue174ObserveWorkerHelperIO(m *PrepareService, fail string) *issue174WorkerHelperOps {
	_, plan := engineRuntime.LiquibaseCaptureHelper()
	_, step := engineRuntime.LiquibaseStepCaptureHelper()
	ops := &issue174WorkerHelperOps{plan: plan, step: step, fail: fail}
	m.containerLiquibase.Sources = inputbundle.NewWithFileOps(m.containerLiquibase.Sources.Root, ops)
	return ops
}
func TestIssue174WorkerHelperIOAuthority(t *testing.T) {
	m, p, job, _, _ := newIssue174Workflow(t)
	control := issue174ObserveWorkerHelperIO(m, "")
	if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
		t.Fatal("normal helper IO positive control failed")
	}
	expected := []string{"plan-publish", "plan-read", "plan-materialize", "step-publish", "step-read", "step-materialize"}
	if !reflect.DeepEqual(control.trace, expected) {
		t.Fatal("helper control missed publication/read/materialization order", control.trace)
	}
	for index, boundary := range expected {
		t.Run(boundary, func(t *testing.T) {
			m, p, job, db, r := newIssue174Workflow(t)
			cas := m.containerLiquibase.Sources.Root
			before := issue174ProjectionInventory(t, cas)
			ops := issue174ObserveWorkerHelperIO(m, boundary)
			outcome := runIssue174Workflow(t, m, p, job)
			status, found := m.Get(job)
			if outcome != preparecost.Failed || !found || status.Status != "recovery_required" || status.FinishedAt != nil || status.Result != nil || status.Error == nil || status.Error.Code != "recovery_required" || status.Error.Details != "" {
				t.Fatal("helper refusal granted execution/publication authority", outcome, status.Error)
			}
			if !reflect.DeepEqual(ops.trace, expected[:index+1]) {
				t.Fatal("helper refusal missed its exact prefix or tried later IO", ops.trace)
			}
			starts := 1
			if boundary == "plan-publish" {
				starts = 0
			}
			if r.invocations != 0 || r.starts != starts {
				t.Fatal("helper refusal executed SQL or allocated a replacement DB", r.invocations, r.starts)
			}
			for _, table := range []string{"instances", "states", "prepare_liquibase_job_finalizations"} {
				var count int
				if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
					t.Fatal("helper refusal published metadata", table, count, err)
				}
			}
			after := issue174ProjectionInventory(t, cas)
			for path, old := range before {
				if after[path] != old {
					t.Fatal("helper refusal replaced an old admitted artifact", path)
				}
			}
			if err := filepath.WalkDir(cas, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if strings.HasPrefix(d.Name(), ".artifact-") {
					t.Fatal("helper refusal leaked owned staging file", path)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(cas); err != nil {
				t.Fatal("helper failure removed the admitted store", err)
			}
		})
	}
}
