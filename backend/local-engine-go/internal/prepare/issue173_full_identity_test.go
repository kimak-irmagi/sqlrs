package prepare

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	"github.com/sqlrs/engine-local/internal/store"
)

const issue173IdentitySQL = "--liquibase formatted sql\n--changeset sqlrs:1\nSELECT 1;\n--changeset sqlrs:2\nSELECT 2;\n--changeset sqlrs:3\nSELECT 3;\n"
const issue173IdentityProperties = "liquibase.command.contextFilter=dev\n"

// SP13/SP14 and test amendment section 8: normal admission/planning/publication
// fixes the target and runner; an actual SQLite/cache/StateFS workflow observes
// SQL counts. This is component evidence, not native or remote-gateway success.
func issue173IdentityControl(t *testing.T, explicit bool) (*PrepareService, preparedRequest, string, *sql.DB, *issue174WorkflowRuntime) {
	t.Helper()
	m, base, _, db, runtime := newIssue174Workflow(t)
	// The initial fixture job remains an independent, untouched queued peer.
	// Admit our actual control after authoring its ordinary settings and roots.
	if err := os.WriteFile(filepath.Join(base.request.WorkDir, "liquibase.properties"), []byte(issue173IdentityProperties), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(base.request.WorkDir, "db"), 0700); err != nil {
		t.Fatal(err)
	}
	if explicit {
		base.request.LiquibaseArgs = []string{"update", "--search-path", ".,db", "--changelog-file", "changelog.sql"}
	}
	job := "issue173-full-identity-control"
	p := admitIssue174WorkflowAgain(t, m, base, job, "prepare")
	if runIssue174Workflow(t, m, p, job) != preparecost.Succeeded {
		status, _ := m.Get(job)
		t.Fatal("normal identity control", status.Error)
	}
	if runtime.invocations != 3 {
		t.Fatal("control did not execute all three steps", runtime.invocations)
	}
	return m, p, job, db, runtime
}

type issue173StepIdentity struct {
	Hash, State, Path, ID, Author string
	Input                         TaskInput
}

func issue173StepIdentities(t *testing.T, status Status, cached bool) []issue173StepIdentity {
	t.Helper()
	if status.Status != StatusSucceeded || status.Result == nil {
		t.Fatal("incomplete identity observation", status.Error)
	}
	var result []issue173StepIdentity
	for _, task := range status.Tasks {
		if task.Type != "state_execute" {
			continue
		}
		if task.TaskHash == "" || task.OutputStateID == "" || task.Input == nil || task.Cached == nil || *task.Cached != cached {
			t.Fatal("missing task/state/cache evidence", task)
		}
		result = append(result, issue173StepIdentity{task.TaskHash, task.OutputStateID, task.ChangesetPath, task.ChangesetID, task.ChangesetAuthor, *task.Input})
	}
	if len(result) != 3 || status.Result.StateID != result[2].State {
		t.Fatal("missing ordered three-step plan/result", result)
	}
	for i, step := range result {
		if step.ID != string(rune('1'+i)) || step.Author != "sqlrs" {
			t.Fatal("unexpected changeset identity", result)
		}
	}
	return result
}

func TestIssue173FullIdentityRelocationAndCache(t *testing.T) {
	m, p, control, db, runtime := issue173IdentityControl(t, false)
	q := m.queue.(*queue.SQLiteStore)
	before, _ := m.Get(control)
	wantSteps := issue173StepIdentities(t, before, false)
	wantBinding, found, err := q.GetLiquibaseExecutionForJob(t.Context(), control)
	if err != nil || !found {
		t.Fatal("control binding", err)
	}
	for _, mode := range []string{"relocated", "reverse-discovery", "equals-spelling", "empty-canonical", "empty-alias", "captured-manifest"} {
		t.Run(mode, func(t *testing.T) {
			project := filepath.Join(t.TempDir(), "source")
			if err := os.Mkdir(project, 0700); err != nil {
				t.Fatal(err)
			}
			if mode == "captured-manifest" {
				view := filepath.Join(t.TempDir(), "admitted-view")
				ref := inputbundle.BundleRef{ManifestDigest: wantBinding.BundleManifestDigest}
				if err := m.containerLiquibase.Sources.Materialize(t.Context(), ref, view); err != nil {
					t.Fatal(err)
				}
				if err := m.containerLiquibase.Sources.VerifyMaterialized(t.Context(), ref, view); err != nil {
					t.Fatal(err)
				}
				project = filepath.Join(view, "project")
				// Prove CAS manifest acquisition after original source disappearance.
				// The external source_manifest gateway remains separately qualified.
				if err := os.Rename(p.request.WorkDir, p.request.WorkDir+"-detached"); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(p.request.WorkDir); !os.IsNotExist(err) {
					t.Fatal("original source remained available", err)
				}
			} else {
				files := []string{"changelog.sql", "liquibase.properties"}
				if mode == "reverse-discovery" {
					files[0], files[1] = files[1], files[0]
				}
				for _, name := range files {
					contents := issue173IdentitySQL
					if name == "liquibase.properties" {
						contents = issue173IdentityProperties
					}
					if err := os.WriteFile(filepath.Join(project, name), []byte(contents), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			fresh := p
			fresh.request.WorkDir = project
			switch mode {
			case "equals-spelling":
				fresh.request.LiquibaseArgs = []string{"update", "--changelog-file=changelog.sql"}
			case "empty-canonical":
				fresh.request.LiquibaseArgs = []string{"update", "--search-path=", "--changelog-file", "changelog.sql"}
			case "empty-alias":
				fresh.request.LiquibaseArgs = []string{"update", "--searchPath", "", "--changelog-file", "changelog.sql"}
			}
			job := "issue173-identity-" + mode
			fresh = admitIssue174WorkflowAgain(t, m, fresh, job, "prepare")
			if runIssue174Workflow(t, m, fresh, job) != preparecost.Succeeded {
				status, _ := m.Get(job)
				t.Fatal("equivalent workflow", status.Error)
			}
			status, _ := m.Get(job)
			if got := issue173StepIdentities(t, status, true); !reflect.DeepEqual(got, wantSteps) {
				t.Fatal("relocation/acquisition changed task or state identity", got, wantSteps)
			}
			got, found, err := q.GetLiquibaseExecutionForJob(t.Context(), job)
			if err != nil || !found {
				t.Fatal("equivalent binding", err)
			}
			for _, pair := range [][2]string{{got.DeclarationDigest, wantBinding.DeclarationDigest}, {got.EffectiveConfigDigest, wantBinding.EffectiveConfigDigest}, {got.BundleManifestDigest, wantBinding.BundleManifestDigest}, {got.ExecutionFingerprint, wantBinding.ExecutionFingerprint}, {got.TargetIdentityDigest, wantBinding.TargetIdentityDigest}, {got.ImageManifestDigest, wantBinding.ImageManifestDigest}, {got.DriverDigest, wantBinding.DriverDigest}} {
				if pair[0] == "" || pair[0] != pair[1] {
					t.Fatal("equivalent immutable execution changed binding", pair)
				}
			}
			if got.PolicyRevision != "lb-container-v2" {
				t.Fatal("equivalent cache changed replay authority")
			}
			var sessions int
			if err := db.QueryRow("SELECT count(*) FROM prepare_liquibase_sessions WHERE job_id=?", job).Scan(&sessions); err != nil {
				t.Fatal(err)
			}
			states, err := m.store.ListStates(t.Context(), store.StateFilters{})
			if err != nil || len(states) != 3 || sessions != 0 || runtime.invocations != 3 || len(runtime.containers) != 0 {
				t.Fatal("equivalent cache replayed SQL or replaced published states", err, sessions, runtime.invocations)
			}
			expectedStates := map[string]bool{}
			for _, step := range wantSteps {
				expectedStates[step.State] = true
			}
			for _, state := range states {
				if !expectedStates[state.StateID] {
					t.Fatal("cache replaced an original state ID", state.StateID)
				}
				dir, err := m.statefs.StateDir(m.stateStoreRoot, state.ImageID, state.StateID)
				if err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
				if err != nil || string(data) != "owned baseline\n" {
					t.Fatal("equivalent cache lost independent snapshot bytes", err)
				}
			}

		})
	}
	after, found, err := q.GetLiquibaseExecutionForJob(t.Context(), control)
	if err != nil || !found || !reflect.DeepEqual(after, wantBinding) {
		t.Fatal("cache adoption rewrote original execution history", err)
	}
}

func TestIssue173SemanticIdentityInvalidatesStateCache(t *testing.T) {
	for _, mode := range []string{"root-order", "root-repeat", "resource", "ordinary-setting", "bundle-bytes"} {
		t.Run(mode, func(t *testing.T) {
			m, p, control, _, runtime := issue173IdentityControl(t, true)
			before, _ := m.Get(control)
			wantSteps := issue173StepIdentities(t, before, false)
			q := m.queue.(*queue.SQLiteStore)
			original, found, err := q.GetLiquibaseExecutionForJob(t.Context(), control)
			if err != nil || !found {
				t.Fatal(err)
			}
			fresh := p
			switch mode {
			case "root-order":
				fresh.request.LiquibaseArgs = []string{"update", "--search-path", "db,.", "--changelog-file", "changelog.sql"}
			case "root-repeat":
				fresh.request.LiquibaseArgs = []string{"update", "--search-path", ".,db,db", "--changelog-file", "changelog.sql"}
			case "resource":
				if err := os.WriteFile(filepath.Join(p.request.WorkDir, "other.sql"), []byte(issue173IdentitySQL), 0600); err != nil {
					t.Fatal(err)
				}
				fresh.request.LiquibaseArgs = []string{"update", "--search-path", ".,db", "--changelog-file", "other.sql"}
				runtime.output = strings.ReplaceAll(runtime.output, "changelog.sql", "other.sql")
			case "ordinary-setting":
				if err := os.WriteFile(filepath.Join(p.request.WorkDir, "liquibase.properties"), []byte("liquibase.command.contextFilter=prod\n"), 0600); err != nil {
					t.Fatal(err)
				}
			case "bundle-bytes":
				if err := os.WriteFile(filepath.Join(p.request.WorkDir, "changelog.sql"), []byte(issue173IdentitySQL+"-- captured source revision\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			job := "issue173-changed-" + mode
			fresh = admitIssue174WorkflowAgain(t, m, fresh, job, "prepare")
			if runIssue174Workflow(t, m, fresh, job) != preparecost.Succeeded {
				status, _ := m.Get(job)
				t.Fatal("semantic-change workflow", status.Error)
			}
			status, _ := m.Get(job)
			steps := issue173StepIdentities(t, status, false)
			for i, step := range steps {
				if step.Hash == wantSteps[i].Hash || step.State == wantSteps[i].State {
					t.Fatal("semantic change adopted old step/state cache", mode, i)
				}
			}
			if runtime.invocations != 6 || status.Result.StateID == before.Result.StateID {
				t.Fatal("semantic change skipped SQL or adopted old final result", runtime.invocations)
			}
			got, found, err := q.GetLiquibaseExecutionForJob(t.Context(), job)
			if err != nil || !found || got.ExecutionFingerprint == original.ExecutionFingerprint || got.PolicyRevision != "lb-container-v2" {
				t.Fatal("semantic input omitted or replay authority changed", err)
			}
			if mode == "root-order" || mode == "root-repeat" {
				if got.BundleManifestDigest != original.BundleManifestDigest || got.EffectiveConfigDigest == original.EffectiveConfigDigest {
					t.Fatal("root-only pair changed bytes or omitted ordered search identity")
				}
			}
			if mode == "bundle-bytes" && got.EffectiveConfigDigest != original.EffectiveConfigDigest {
				t.Fatal("byte-only pair changed ordinary/search semantics")
			}
			after, found, err := q.GetLiquibaseExecutionForJob(t.Context(), control)
			if err != nil || !found || !reflect.DeepEqual(after, original) {
				t.Fatal("semantic invalidation mutated original history", err)
			}
		})
	}
}
