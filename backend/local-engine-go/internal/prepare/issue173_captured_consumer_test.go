package prepare

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/prepare/searchbinding"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// F06/SP11/SP17: the existing journal port may return an unreadable semantic
// reference. Forward actual guarded SQLite and alter only that returned scalar;
// generic CAS publication grants no job authority. No persisted row is changed.
type issue173CapturedBindingObservation struct {
	*queue.SQLiteStore
	job, digest string
	armed       bool
	hits        int
}

func (q *issue173CapturedBindingObservation) GetLiquibaseJobBinding(ctx context.Context, job string) (queue.LiquibaseJobBinding, bool, error) {
	value, found, err := q.SQLiteStore.GetLiquibaseJobBinding(ctx, job)
	if err == nil && found && q.armed && job == q.job {
		q.hits++
		value.BundleManifestDigest = q.digest
	}
	return value, found, err
}

type issue173CapturedImageObservation struct {
	*costTrimImageRuntime
	platforms int
}

func (r *issue173CapturedImageObservation) RunnerPlatform(ctx context.Context) (engineRuntime.RunnerPlatform, error) {
	r.platforms++
	return r.costTrimImageRuntime.RunnerPlatform(ctx)
}

func TestIssue173CapturedClosureJournalRefusal(t *testing.T) {
	for _, mode := range []string{"missing-root", "missing-main", "missing-child", "unsupported-loader", "remote-child", "unreferenced-file"} {
		t.Run(mode, func(t *testing.T) {
			m, base, _, db, runtime := newIssue174Workflow(t)
			root := base.request.WorkDir
			if err := os.Mkdir(filepath.Join(root, "extra"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "master.xml"), []byte("<databaseChangeLog/>"), 0600); err != nil {
				t.Fatal(err)
			}
			base.request.LiquibaseArgs = []string{"update", "--search-path", ".,extra", "--changelog-file", "master.xml"}
			job := "issue173-captured-" + mode
			p := admitIssue174WorkflowAgain(t, m, base, job, "prepare")
			images := &issue173CapturedImageObservation{costTrimImageRuntime: &costTrimImageRuntime{}}
			m.containerLiquibase.Runtime = images
			// Validate the real saved representation and CAS-only binding after
			// removing the original tree from its admitted host location.
			q := m.queue.(*queue.SQLiteStore)
			record, found, err := q.GetJob(t.Context(), job)
			if err != nil || !found {
				t.Fatal(err)
			}
			if err := os.Rename(root, root+"-detached"); err != nil {
				t.Fatal(err)
			}
			p, err = m.prepareFromJob(record)
			if err != nil {
				t.Fatal("valid saved representation", err)
			}
			_, cleanup, err := m.bindContainerLiquibase(t.Context(), job, p)
			if err != nil || cleanup == nil || images.platforms != 1 || runtime.invocations != 0 {
				t.Fatal("CAS-only positive binding", err, images.platforms, runtime.invocations)
			}
			if err := cleanup(); err != nil {
				t.Fatal(err)
			}
			// Author a well-formed generic CAS bundle independently. Its returned
			// reference is the negative journal observation, never backfilled SQL.
			source := t.TempDir()
			contents := "<databaseChangeLog/>"
			switch mode {
			case "missing-child":
				contents = `<databaseChangeLog><include file="absent.xml"/></databaseChangeLog>`
			case "unsupported-loader":
				contents = `<databaseChangeLog><customChange class="example.Custom"/></databaseChangeLog>`
			case "remote-child":
				contents = `<databaseChangeLog><sqlFile path="https://example.invalid/leaf.sql"/></databaseChangeLog>`
			}
			var selected []inputbundle.SelectedFile
			add := func(name, data string) {
				t.Helper()
				path := filepath.Join(source, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256([]byte(data))
				selected = append(selected, inputbundle.SelectedFile{File: inputbundle.File{Path: name, Source: path}, ExpectedDigest: "sha256:" + hex.EncodeToString(sum[:])})
			}
			if mode != "missing-main" {
				add("project/master.xml", contents)
			} else {
				add("project/other.xml", "<databaseChangeLog/>")
			}
			if mode == "unreferenced-file" {
				add("project/unreferenced.sql", "SELECT 174;\n")
			}
			directories := []string{"project", "project/extra"}
			if mode == "missing-root" {
				directories = []string{"project"}
			}
			ref, err := m.containerLiquibase.Sources.PublishView(t.Context(), selected, directories)
			if err != nil {
				t.Fatal("generic negative bundle", err)
			}
			observer := &issue173CapturedBindingObservation{SQLiteStore: q, job: job, digest: ref.ManifestDigest, armed: true}
			m.queue = observer
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			platforms := images.platforms
			_, cleanup, err = m.bindContainerLiquibase(t.Context(), job, p)
			observer.armed = false
			if err == nil || observer.hits != 1 || images.platforms != platforms || runtime.invocations != 0 {
				t.Fatal("bad captured closure advanced beyond validation", mode, err, observer.hits, images.platforms)
			}
			if cleanup == nil {
				t.Fatal("refusal lost the reached copy locator")
			}
			if err := cleanup(); err != nil {
				t.Fatal("exact rejected-copy cleanup", err)
			}
			if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
				t.Fatal("negative journal observation mutated guarded SQL")
			}
			manifest, err := m.containerLiquibase.Sources.ReadManifest(ref)
			if err != nil || len(manifest.Files) != len(selected) {
				t.Fatal("refusal damaged unrelated immutable CAS", err)
			}
		})
	}
}

// A schema-valid returned root-choice tuple can still contradict the admitted
// first match. The real saved-request decoder must accept its shape; closure
// verification must then refuse its meaning before any image/platform effect.
func TestIssue173CapturedRootChoiceRefusal(t *testing.T) {
	m, base, _, db, runtime := newIssue174Workflow(t)
	root := base.request.WorkDir
	for _, dir := range []string{"a", "b"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range map[string]string{"a/master.xml": `<databaseChangeLog><changeSet id="173" author="sqlrs"><sql>SELECT 173;</sql></changeSet></databaseChangeLog>`, "b/master.xml": `<databaseChangeLog><changeSet id="174" author="sqlrs"><sql>SELECT 174;</sql></changeSet></databaseChangeLog>`, "liquibase.properties": "liquibase.duplicateFileMode=WARN\n"} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	base.request.LiquibaseArgs = []string{"update", "--search-path", "a,b", "--changelog-file", "master.xml"}
	const job = "issue173-captured-root-choice"
	p := admitIssue174WorkflowAgain(t, m, base, job, "prepare")
	q := m.queue.(*queue.SQLiteStore)
	record, found, err := q.GetJob(t.Context(), job)
	if err != nil || !found || record.RequestJSON == nil {
		t.Fatal(err)
	}
	if err := os.Rename(root, root+"-detached"); err != nil {
		t.Fatal(err)
	}
	p, err = m.prepareFromJob(record)
	if err != nil {
		t.Fatal(err)
	}
	images := &issue173CapturedImageObservation{costTrimImageRuntime: &costTrimImageRuntime{}}
	m.containerLiquibase.Runtime = images
	_, cleanup, err := m.bindContainerLiquibase(t.Context(), job, p)
	if err != nil || cleanup == nil || images.platforms != 1 {
		t.Fatal("WARN first-match control", err)
	}
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(*record.RequestJSON), &raw); err != nil {
		t.Fatal(err)
	}
	var snapshot searchbinding.Snapshot
	if err := json.Unmarshal(raw["_sqlrs_container_admission"], &snapshot); err != nil {
		t.Fatal(err)
	}
	if len(snapshot.SearchBinding.Resources) != 1 || snapshot.SearchBinding.Resources[0].RootIndex == nil || *snapshot.SearchBinding.Resources[0].RootIndex != 0 {
		t.Fatal("control did not bind first root")
	}
	second := 1
	snapshot.SearchBinding.Resources[0].RootIndex = &second
	snapshot.SearchBinding.Resources[0].Path = "b/master.xml"
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	raw["_sqlrs_container_admission"] = encoded
	encoded, err = json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	observed := record
	wrong := string(encoded)
	observed.RequestJSON = &wrong
	p, err = m.prepareFromJob(observed)
	if err != nil {
		t.Fatal("negative tuple failed shape validation instead of closure meaning", err)
	}
	peer := issue174ManagerPeer(t, db)
	before := issue174ManagerInventory(t, peer)
	_, cleanup, err = m.bindContainerLiquibase(t.Context(), job, p)
	if !errors.Is(err, searchbinding.ErrInvalid) || cleanup == nil || images.platforms != 1 || runtime.invocations != 0 {
		t.Fatal("wrong saved root choice gained binding/image authority", err, images.platforms)
	}
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
		t.Fatal("returned root-choice fault changed persistent history")
	}
}
