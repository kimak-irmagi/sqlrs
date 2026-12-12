package prepare

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/fileops"
)

// OA07/O03 in the owned-artifact design and coverage programme: refuse one
// reached marker boundary, forwarding every other filesystem operation natively.
type issue174OwnedMarkerOps struct {
	fileops.Native
	mode                     string
	directories, writes      int
	hits                     int
	directory, writtenMarker string
}

func (o *issue174OwnedMarkerOps) MkdirAll(path string, mode os.FileMode) error {
	o.directories++
	o.directory = path
	if o.mode == "directory-refused" {
		o.hits++
		return errIssue174WorkflowRefused
	}
	return o.Native.MkdirAll(path, mode)
}

func (o *issue174OwnedMarkerOps) WriteFile(path string, data []byte, mode os.FileMode) error {
	o.writes++
	o.writtenMarker = path
	if o.mode == "marker-nospace" {
		o.hits++
		return issue174ExecutionNoSpace{}
	}
	return o.Native.WriteFile(path, data, mode)
}

func TestIssue174OwnedMarkerCapacityBoundary(t *testing.T) {
	for _, mode := range []string{"control", "directory-refused", "marker-nospace"} {
		t.Run(mode, func(t *testing.T) {
			m, prepared, _, db, runtime := newIssue174Workflow(t)
			if m.selectedOwnedIO != nil {
				t.Fatal("fixture already selected its immutable IO capability")
			}
			ops := &issue174OwnedMarkerOps{mode: mode}
			m.ownedIO = ownedArtifactIO{ops: ops}
			m.async = false
			const job = "issue174-owned-marker-capacity"
			m.idGen = func() (string, error) { return job, nil }
			sql := &fakePsqlRunner{output: "SELECT 1\n"}
			m.psql = sql
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			accepted, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: prepared.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
			if err != nil || accepted.JobID != job {
				t.Fatal("marker refusal bypassed normal admission", err)
			}
			status, found := m.Get(job)
			if !found || len(sql.runs) != 1 || m.getRunner(job) != nil || ops.directories != 1 {
				t.Fatal("marker boundary lost one SQL invocation, owner or directory operation")
			}
			var stateID, imageID string
			if err := peer.QueryRow("SELECT state_id,image_id FROM states").Scan(&stateID, &imageID); err != nil {
				t.Fatal("marker failure lost its already committed cache locator", err)
			}
			paths, err := resolveStatePaths(m.stateStoreRoot, imageID, stateID, m.statefs)
			if err != nil || paths.stateDir != ops.directory {
				t.Fatal("marker directory belongs to a different state", err)
			}
			marker := stateBuildMarkerPath(paths.stateDir, snapshotKind(m.statefs))
			if mode == "control" {
				bytes, readErr := os.ReadFile(marker)
				if status.Status != StatusSucceeded || status.Result == nil || status.Result.StateID != stateID || readErr != nil || string(bytes) != "ok" || ops.writes != 1 || ops.writtenMarker != marker || runtime.passwords != 1 {
					t.Fatal("native marker control did not complete publication", readErr, status.Error)
				}
				return
			}
			if status.Status != StatusFailed || status.Result != nil || status.Error == nil || ops.hits != 1 || runtime.passwords != 0 || len(runtime.databases) != 0 {
				t.Fatal("refused marker published an instance or retained its runtime", status.Error, ops.hits)
			}
			if _, err := os.Lstat(marker); !os.IsNotExist(err) {
				t.Fatal("refused marker fabricated completion bytes", err)
			}
			if mode == "directory-refused" {
				if ops.writes != 0 || status.Error.Code != "internal_error" || status.Error.Message != "cannot write state marker" {
					t.Fatal("directory refusal advanced to a marker write or changed its cause", status.Error)
				}
			} else {
				var details map[string]any
				if ops.writes != 1 || ops.writtenMarker != marker || status.Error.Code != "cache_limit_too_small" || json.Unmarshal([]byte(status.Error.Details), &details) != nil || details["phase"] != "metadata_commit" {
					t.Fatal("marker ENOSPC lost its capacity classification or phase", status.Error)
				}
			}
			var instances int
			if err := peer.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil || instances != 0 {
				t.Fatal("refused marker published an instance", instances, err)
			}
			after := issue174ManagerInventory(t, peer)
			for _, table := range []string{"liquibase_job_bindings", "liquibase_execution_bindings", "prepare_liquibase_sessions", "prepare_step_attempts"} {
				if !reflect.DeepEqual(before[table], after[table]) {
					t.Fatal("marker refusal changed unrelated ownership", table)
				}
			}
			if filepath.Dir(marker) != ops.directory {
				t.Fatal("marker write escaped its selected state directory")
			}
		})
	}
}
