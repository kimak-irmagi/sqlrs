package prepare

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// TestLiquibaseSearchPathAdmissionSnapshot exercises the real request validator
// and atomic job/source admission. It checks the approved private JSON format,
// not Go implementation fields; see SP15/SP17 and the component amendment Р’В§1.
// Full transaction fault injection and startup preflight remain separate tests.
func TestLiquibaseSearchPathAdmissionSnapshot(t *testing.T) {
	for _, mode := range []string{"inherit", "explicit_roots"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			m, base, db, _, _ := managedExecutionFixture(t)
			q := m.queue.(*queue.SQLiteStore)
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := queue.InstallLiquibaseMainPathSchema(ctx, tx); err != nil {
				_ = tx.Rollback()
				t.Fatal(err)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			project := filepath.Join(root, "owned-project")
			mainPath := "master.xml"
			if mode == "explicit_roots" {
				mainPath = "db/master.xml"
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(project, mainPath)), 0700); err != nil {
				t.Fatal(err)
			}
			const contents = `<databaseChangeLog xmlns="http://www.liquibase.org/xml/ns/dbchangelog"><changeSet id="saved" author="sqlrs"><sql>select 901;</sql></changeSet></databaseChangeLog>`
			if err := os.WriteFile(filepath.Join(project, mainPath), []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			m.containerLiquibase = &LiquibaseContainerDeps{Sources: inputbundle.Store{Root: filepath.Join(root, "bundles")}}
			args := []string{"update", "--changelog-file", filepath.Join(project, mainPath)}
			if mode == "explicit_roots" {
				args = append(args, "--search-path", "db")
			}
			prepared, err := m.prepareRequest(Request{PrepareKind: "lb", ImageID: base.request.ImageID, WorkDir: project, LiquibaseArgs: args})
			if err != nil {
				t.Fatal(err)
			}
			prepared.managed = base.managed
			prepared.resolvedImageID = base.resolvedImageID
			job := queue.JobRecord{JobID: "search-admitted", PrepareKind: "lb", Status: "queued", ImageID: base.request.ImageID, ResolvedImageID: base.resolvedImageID, LineageRef: base.managed.LineageRef, IdentityDigest: base.managed.IdentityDigest, CreatedAt: "2026-10-28T00:00:00Z"}
			if err := m.admitContainerLiquibase(ctx, job, prepared); err != nil {
				t.Fatal(err)
			}
			saved, found, err := q.GetJob(ctx, job.JobID)
			if err != nil || !found || saved.RequestJSON == nil {
				t.Fatalf("admission missing: found=%t err=%v", found, err)
			}
			var document map[string]json.RawMessage
			if err := json.Unmarshal([]byte(*saved.RequestJSON), &document); err != nil {
				t.Fatal(err)
			}
			var snapshot struct {
				Revision int `json:"search_semantics_revision"`
				Binding  struct {
					Mode  string `json:"mode"`
					Roots []struct {
						Path string `json:"path"`
					} `json:"roots"`
					Resources []struct {
						Name      string `json:"resource_name"`
						Path      string `json:"path"`
						RootIndex *int   `json:"root_index"`
					} `json:"resources"`
				} `json:"search_binding"`
			}
			if err := json.Unmarshal(document["_sqlrs_container_admission"], &snapshot); err != nil {
				t.Fatal(err)
			}
			if snapshot.Revision != 1 || snapshot.Binding.Mode != mode {
				t.Errorf("saved search interpretation missing/wrong: %+v", snapshot)
			}
			if len(snapshot.Binding.Resources) != 1 || snapshot.Binding.Resources[0].Name != "master.xml" || snapshot.Binding.Resources[0].Path != filepath.ToSlash(mainPath) {
				t.Errorf("resource binding missing/wrong: %+v", snapshot.Binding.Resources)
			}
			if mode == "explicit_roots" && (len(snapshot.Binding.Roots) != 1 || snapshot.Binding.Roots[0].Path != "db" || len(snapshot.Binding.Resources) != 1 || snapshot.Binding.Resources[0].RootIndex == nil || *snapshot.Binding.Resources[0].RootIndex != 0) {
				t.Errorf("selected root choice not retained: %+v", snapshot.Binding)
			}
			// Move only this test's source directory: recovery cannot find the
			// original path, while the test keeps the source bytes recoverable.
			if err := os.Rename(project, filepath.Join(root, "retired-source")); err != nil {
				t.Fatal(err)
			}
			recovered, err := m.prepareFromJob(saved)
			if err != nil || !reflect.DeepEqual(recovered.normalizedArgs, prepared.normalizedArgs) {
				t.Fatalf("saved admission rediscovered live inputs: %q %v", recovered.normalizedArgs, err)
			}
			for _, mount := range recovered.liquibaseMounts {
				if mount.HostPath != "" || !mount.ReadOnly {
					t.Errorf("recovery restored a live/writable host mount: %+v", mount)
				}
			}
			// Each mutation starts from the actual saved snapshot. Rejection is
			// not authority to write the stored row, run SQL or release its lease.
			for _, damage := range []string{"missing_revision", "unknown_revision", "missing_binding", "invalid_binding"} {
				t.Run(damage, func(t *testing.T) {
					var fields map[string]json.RawMessage
					if err := json.Unmarshal(document["_sqlrs_container_admission"], &fields); err != nil {
						t.Fatal(err)
					}
					switch damage {
					case "missing_revision":
						delete(fields, "search_semantics_revision")
					case "unknown_revision":
						fields["search_semantics_revision"] = json.RawMessage(`2`)
					case "missing_binding":
						delete(fields, "search_binding")
					case "invalid_binding":
						fields["search_binding"] = json.RawMessage(`{"mode":"explicit_roots","roots":[],"resources":[{"resource_name":"master.xml","path":"../outside.xml","root_index":999}]}`)
					}
					mutated := make(map[string]json.RawMessage, len(document))
					for key, value := range document {
						mutated[key] = value
					}
					mutated["_sqlrs_container_admission"], err = json.Marshal(fields)
					if err != nil {
						t.Fatal(err)
					}
					encoded, err := json.Marshal(mutated)
					if err != nil {
						t.Fatal(err)
					}
					candidate := saved
					candidate.RequestJSON = strPtr(string(encoded))
					_, loadErr := m.prepareFromJob(candidate)
					if loadErr == nil {
						t.Error("unsupported or inconsistent saved search binding was accepted")
					}
					after, ok, readErr := q.GetJob(ctx, job.JobID)
					if readErr != nil || !ok || after.RequestJSON == nil || *after.RequestJSON != *saved.RequestJSON {
						t.Fatal("failed recovery changed admitted ownership/snapshot", readErr)
					}
					binding, ok, readErr := q.GetLiquibaseJobBinding(ctx, job.JobID)
					if readErr != nil || !ok || strings.TrimSpace(binding.BundleManifestDigest) == "" {
						t.Fatal("failed recovery lost admitted source binding", readErr)
					}
				})
			}
		})
	}
}
