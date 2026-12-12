package prepare

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// F04/F06: relative explicit defaults retain their public spelling while the
// actual worker and cache explanation consume the admitted immutable closure.
// See liquibase-search-path-tests.md, explicit defaults controls.
func TestIssue173PublicRelativeDefaultsWorkflow(t *testing.T) {
	m, p, _, _, runtime := newIssue174Workflow(t)
	properties := []byte("liquibase.searchPath=.\nliquibase.logLevel=warning\n")
	if err := os.WriteFile(filepath.Join(p.request.WorkDir, "prefs.properties"), properties, 0600); err != nil {
		t.Fatal(err)
	}
	p.request.LiquibaseArgs = []string{"update", "--defaults-file", "prefs.properties", "--changelog-file", "changelog.sql"}
	m.async = false
	sequence := 0
	m.idGen = func() (string, error) { sequence++; return fmt.Sprintf("issue173-relative-defaults-%d", sequence), nil }
	accepted, err := m.Submit(t.Context(), p.request)
	if err != nil {
		t.Fatal(err)
	}
	status, found := m.Get(accepted.JobID)
	if !found || status.Status != StatusSucceeded || status.Result == nil || runtime.invocations != 3 {
		t.Fatal("relative defaults did not complete all steps", status.Error, runtime.invocations)
	}
	issue173StepIdentities(t, status, false)
	q := m.queue.(*queue.SQLiteStore)
	record, found, err := q.GetJob(t.Context(), accepted.JobID)
	if err != nil || !found || record.RequestJSON == nil {
		t.Fatal("missing saved request", err)
	}
	var saved persistedContainerRequest
	if err := json.Unmarshal([]byte(*record.RequestJSON), &saved); err != nil || !reflect.DeepEqual(saved.Request, p.request) || saved.Container == nil {
		t.Fatal("raw defaults request was rewritten", err)
	}
	binding, found, err := q.GetLiquibaseJobBinding(t.Context(), accepted.JobID)
	if err != nil || !found {
		t.Fatal(err)
	}
	manifest, err := m.containerLiquibase.Sources.ReadManifest(inputbundle.BundleRef{ManifestDigest: binding.BundleManifestDigest})
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, entry := range manifest.Files {
		names[entry.Path] = true
	}
	if !reflect.DeepEqual(names, map[string]bool{"project/changelog.sql": true, "project/prefs.properties": true}) {
		t.Fatal("explicit defaults captured unrelated or missing input", names)
	}
	explanation, err := m.CacheExplain(t.Context(), p.request)
	if err != nil || explanation.Accepted == nil || explanation.Decision != "" {
		t.Fatal("cache explain did not return its queued reference", explanation, err)
	}
	hit, found := m.Get(explanation.Accepted.JobID)
	if !found || hit.Status != StatusSucceeded || hit.Result != nil || hit.CacheExplainResult == nil || hit.CacheExplainResult.Decision != "hit" || hit.CacheExplainResult.MatchedStateID != status.Result.StateID || runtime.invocations != 3 {
		t.Fatal("explicit defaults explanation lost exact cache", hit.Error, runtime.invocations)
	}
	if got, err := os.ReadFile(filepath.Join(p.request.WorkDir, "prefs.properties")); err != nil || !reflect.DeepEqual(got, properties) {
		t.Fatal("workflow changed caller defaults", err)
	}
}

// Only this provider instance loses manifest readability after its own actual
// native materialization rename. Source collection and all other IO stay native.
type issue173RestoredManifestOps struct {
	fileops.Native
	destination string
	refusal     error
	hits        int
}

func (o *issue173RestoredManifestOps) Rename(old, new string) error {
	if err := o.Native.Rename(old, new); err != nil {
		return err
	}
	o.destination = new
	return nil
}

func (o *issue173RestoredManifestOps) ReadFile(name string) ([]byte, error) {
	if o.destination != "" && o.refusal != nil {
		o.hits++
		return nil, o.refusal
	}
	return o.Native.ReadFile(name)
}

// F06/F07: a materialized view grants neither manifest readability nor runner
// authority. Failed binding must preserve the exact owned cleanup locator.
func TestIssue173RestoredManifestReadRefusal(t *testing.T) {
	m, p, job, db, runtime := newIssue174Workflow(t)
	q := m.queue.(*queue.SQLiteStore)
	record, found, err := q.GetJob(t.Context(), job)
	if err != nil || !found {
		t.Fatal(err)
	}
	p, err = m.prepareFromJob(record)
	if err != nil {
		t.Fatal(err)
	}
	detached := p.request.WorkDir + "-detached"
	if filepath.Dir(detached) != filepath.Dir(p.request.WorkDir) {
		t.Fatal("source move escaped parent")
	}
	if _, err := os.Lstat(detached); !os.IsNotExist(err) {
		t.Fatal("source sibling already exists", err)
	}
	if err := os.Rename(p.request.WorkDir, detached); err != nil {
		t.Fatal(err)
	}
	images := &issue173CapturedImageObservation{costTrimImageRuntime: &costTrimImageRuntime{}}
	m.containerLiquibase.Runtime = images
	_, cleanup, err := m.bindContainerLiquibase(t.Context(), job, p)
	if err != nil || cleanup == nil || images.platforms != 1 || runtime.invocations != 0 {
		t.Fatal("CAS-only positive binding", err)
	}
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	rows := issue174ManagerInventory(t, db)
	cas := issue174ProjectionInventory(t, m.containerLiquibase.Sources.Root)
	refusal := errors.New("manifest read unavailable after materialization")
	ops := &issue173RestoredManifestOps{refusal: refusal}
	m.containerLiquibase.Sources = inputbundle.NewWithFileOps(m.containerLiquibase.Sources.Root, ops)
	bound, cleanup, err := m.bindContainerLiquibase(t.Context(), job, p)
	if !errors.Is(err, refusal) || cleanup == nil || bound.liquibaseProjection == nil || ops.hits != 1 || ops.destination == "" {
		t.Fatal("manifest refusal lost error or cleanup locator", err, ops.hits)
	}
	if images.platforms != 1 || runtime.invocations != 0 || !reflect.DeepEqual(rows, issue174ManagerInventory(t, db)) || !reflect.DeepEqual(cas, issue174ProjectionInventory(t, m.containerLiquibase.Sources.Root)) {
		t.Fatal("manifest refusal reached runtime or changed durable authority")
	}
	ops.refusal = nil
	binding, found, err := q.GetLiquibaseJobBinding(t.Context(), job)
	if err != nil || !found {
		t.Fatal(err)
	}
	if err := m.containerLiquibase.Sources.VerifyMaterialized(t.Context(), inputbundle.BundleRef{ManifestDigest: binding.BundleManifestDigest}, ops.destination); err != nil {
		t.Fatal("native restore was not complete before manifest refusal", err)
	}
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(ops.destination); !os.IsNotExist(err) {
		t.Fatal("failed binding left its restored view", err)
	}
	if !reflect.DeepEqual(rows, issue174ManagerInventory(t, db)) || !reflect.DeepEqual(cas, issue174ProjectionInventory(t, m.containerLiquibase.Sources.Root)) {
		t.Fatal("cleanup changed durable authority or CAS")
	}
	if _, err := os.Stat(filepath.Join(detached, "changelog.sql")); err != nil {
		t.Fatal("source sentinel lost", err)
	}
}

func TestIssue173CacheExplainMissingDefaultsRefusal(t *testing.T) {
	m, p, _, db, runtime := newIssue174Workflow(t)
	images := &issue173CapturedImageObservation{costTrimImageRuntime: &costTrimImageRuntime{}}
	m.containerLiquibase.Runtime = images
	p.request.LiquibaseArgs = []string{"update", "--defaults-file", "absent.properties", "--changelog-file", "changelog.sql"}
	rows := issue174ManagerInventory(t, db)
	result, err := m.CacheExplain(t.Context(), p.request)
	if err == nil || !reflect.DeepEqual(result, CacheExplainPrepareResult{}) {
		t.Fatal("missing defaults returned an accepted job or decision", result, err)
	}
	if !reflect.DeepEqual(rows, issue174ManagerInventory(t, db)) || images.platforms != 0 || runtime.invocations != 0 || runtime.starts != 0 {
		t.Fatal("invalid explanation allocated authority or executed work")
	}
}
