// Audited reuse: issue173-completion-program-2026-12-07.md F05 shared orchestration.
package prepare

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// O03/W02/W03 from issue174-coverage-program-2026-11-18.md: capacity failures
// and publication refusal retain their classification and cannot publish an
// instance. Each adapter forwards the real successful SQLite/filesystem call.

type issue174ExecutionPublicationStore struct {
	store.Store
	mode        string
	calls       int
	cancel      func()
	reads       []string
	recordReads bool
	failRead    int
}

func (s *issue174ExecutionPublicationStore) GetState(ctx context.Context, stateID string) (store.StateEntry, bool, error) {
	state, found, err := s.Store.GetState(ctx, stateID)
	if !s.recordReads {
		return state, found, err
	}
	s.reads = append(s.reads, stateID)
	if err == nil && len(s.reads) == s.failRead {
		return store.StateEntry{}, false, errIssue174WorkflowRefused
	}
	return state, found, err
}

func (s *issue174ExecutionPublicationStore) CreateState(ctx context.Context, state store.StateCreate) error {
	s.calls++
	if s.mode == "metadata-cancelled" {
		s.cancel()
		return ctx.Err()
	}
	if s.mode == "metadata-refused" {
		return errIssue174WorkflowRefused
	}
	if s.mode == "metadata-nospace" {
		return issue174ExecutionNoSpace{}
	}
	return s.Store.CreateState(ctx, state)
}

// Establish the cold path before refusing each reached state read. All reads
// refer to the sole normally planned output, including the locked cache recheck;
// the adapter first performs the real SQLite read and never invents a row.
func TestIssue174PsqlColdStateReadAuthority(t *testing.T) {
	var count int
	run := func(t *testing.T, failAt int) int {
		t.Helper()
		m, prepared, _, db, runtime := newIssue174Workflow(t)
		m.async = false
		const job = "issue174-psql-state-read"
		m.idGen = func() (string, error) { return job, nil }
		metadata := &issue174ExecutionPublicationStore{Store: m.store, recordReads: true, failRead: failAt}
		m.store = metadata
		sql := &fakePsqlRunner{output: "SELECT 1\n"}
		m.psql = sql
		a, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: prepared.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
		metadata.recordReads = false
		if err != nil || a.JobID != job {
			t.Fatal("state read refusal bypassed admission", err)
		}
		status, found := m.Get(job)
		if !found || m.getRunner(job) != nil {
			t.Fatal("state read lost terminal projection or worker completion")
		}
		tasks, err := m.queue.ListTasks(t.Context(), job)
		if err != nil {
			t.Fatal(err)
		}
		var output string
		for _, task := range tasks {
			if task.Type == "state_execute" && task.OutputStateID != nil {
				output = *task.OutputStateID
			}
		}
		if len(metadata.reads) == 0 || metadata.reads[0] == "" {
			t.Fatal("path did not reach a named state read")
		}
		for _, id := range metadata.reads {
			if id != metadata.reads[0] || output != "" && id != output {
				t.Fatal("state read used another output owner")
			}
		}
		if failAt == 0 {
			if output == "" || status.Status != StatusSucceeded || status.Result == nil || status.Result.StateID != output || len(sql.runs) != 1 {
				t.Fatal("cold state-read positive control did not publish", status.Error)
			}
			return len(metadata.reads)
		}
		if output == "" && len(sql.runs) != 0 {
			t.Fatal("unplanned output reached SQL execution")
		}
		// #171 PA04: only the final state read follows activation.
		wantActivations := 0
		if failAt == count {
			wantActivations = 1
			if len(sql.runs) != 1 {
				t.Fatal("final read must follow exactly one SQL execution", len(sql.runs))
			}
		}
		if len(metadata.reads) != failAt || status.Status != StatusFailed || status.Result != nil || status.Error == nil || len(sql.runs) > 1 || len(runtime.databases) != 0 || runtime.passwords != wantActivations {
			t.Fatal("unreadable state advanced or replayed execution", failAt, status.Error, len(metadata.reads))
		}
		peer := issue174ManagerPeer(t, db)
		var instances int
		if err := peer.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil || instances != 0 {
			t.Fatal("unreadable state published an instance", err)
		}
		return len(metadata.reads)
	}
	t.Run("control", func(t *testing.T) { count = run(t, 0) })
	if count < 4 {
		t.Fatal("control missed cold-cache and publication reads", count)
	}
	for index := 1; index <= count; index++ {
		t.Run(fmt.Sprintf("read_%02d", index), func(t *testing.T) { run(t, index) })
	}
}

type issue174ExecutionPublicationFS struct {
	statefs.StateFS
	mode, target string
	calls        int
	removed      []string
}

func (f *issue174ExecutionPublicationFS) RemovePath(ctx context.Context, path string) error {
	f.removed = append(f.removed, path)
	return f.StateFS.RemovePath(ctx, path)
}

func (f *issue174ExecutionPublicationFS) Snapshot(ctx context.Context, source, target string) error {
	f.calls++
	f.target = target
	if f.mode == "snapshot-nospace" {
		return issue174ExecutionNoSpace{}
	}
	if err := f.StateFS.Snapshot(ctx, source, target); err != nil {
		return err
	}
	if f.mode == "marker-blocked" {
		return os.Mkdir(stateBuildMarkerPath(target, f.Kind()), 0700)
	}
	return nil
}

type issue174ExecutionPublicationDBMS struct {
	dbms.Connector
	mode              string
	prepares, resumes int
}

func (d *issue174ExecutionPublicationDBMS) PrepareSnapshot(ctx context.Context, i engineRuntime.Instance) error {
	d.prepares++
	if d.mode == "prepare-nospace" {
		return issue174ExecutionNoSpace{}
	}
	return d.Connector.PrepareSnapshot(ctx, i)
}

func (d *issue174ExecutionPublicationDBMS) ResumeSnapshot(ctx context.Context, i engineRuntime.Instance) error {
	d.resumes++
	if d.mode == "resume-nospace" {
		return issue174ExecutionNoSpace{}
	}
	return d.Connector.ResumeSnapshot(ctx, i)
}

type issue174ExecutionPublicationPsql struct {
	mode   string
	runner *fakePsqlRunner
	calls  int
}

func (p *issue174ExecutionPublicationPsql) Run(ctx context.Context, i engineRuntime.Instance, r PsqlRunRequest) (string, error) {
	p.calls++
	if p.mode == "sql-nospace" {
		return "", issue174ExecutionNoSpace{}
	}
	return p.runner.Run(ctx, i, r)
}

func TestIssue174PsqlCapacityAndPublicationRefusals(t *testing.T) {
	for _, mode := range []string{"control", "sql-nospace", "prepare-nospace", "snapshot-nospace", "resume-nospace", "metadata-refused", "metadata-nospace", "metadata-cancelled", "marker-blocked"} {
		t.Run(mode, func(t *testing.T) {
			m, prepared, _, db, runtime := newIssue174Workflow(t)
			m.async = false
			const job = "issue174-publication-psql"
			m.idGen = func() (string, error) { return job, nil }
			fs := &issue174ExecutionPublicationFS{StateFS: m.statefs, mode: mode}
			connector := &issue174ExecutionPublicationDBMS{Connector: m.dbms, mode: mode}
			metadata := &issue174ExecutionPublicationStore{Store: m.store, mode: mode, cancel: func() {
				runner := m.getRunner(job)
				if runner == nil || runner.cancel == nil {
					t.Fatal("publication lost its live cancellation owner")
				}
				runner.cancel()
			}}
			sql := &issue174ExecutionPublicationPsql{mode: mode, runner: &fakePsqlRunner{output: "SELECT 1\n"}}
			m.statefs, m.dbms, m.store, m.psql = fs, connector, metadata, sql
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			a, err := m.Submit(t.Context(), Request{PrepareKind: "psql", ImageID: prepared.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}})
			if err != nil || a.JobID != job {
				t.Fatal("refusal bypassed durable admission", err)
			}
			status, found := m.Get(job)
			if !found || sql.calls != 1 || m.getRunner(job) != nil {
				t.Fatal("execution lost its single SQL invocation or worker completion")
			}
			if mode == "control" {
				if status.Status != StatusSucceeded || status.Error != nil || status.Result == nil || status.Result.DSN == "" || len(runtime.databases) != 1 || metadata.calls != 1 || fs.calls != 1 || connector.prepares != 1 || connector.resumes != 1 {
					t.Fatal("publication positive control did not complete every boundary", status.Error)
				}
				return
			}
			code := "internal_error"
			if mode == "metadata-cancelled" {
				code = "cancelled"
			}
			if mode == "sql-nospace" || mode == "prepare-nospace" || mode == "snapshot-nospace" || mode == "resume-nospace" || mode == "metadata-nospace" {
				code = "cache_limit_too_small"
			}
			if status.Status != StatusFailed || status.Error == nil || status.Error.Code != code || status.Result != nil {
				t.Fatal("publication refusal lost classification or became success", status.Error)
			}
			if code == "cache_limit_too_small" {
				phase := "snapshot"
				if mode == "sql-nospace" {
					phase = "prepare_step"
				}
				if mode == "metadata-nospace" {
					phase = "metadata_commit"
				}
				var details map[string]any
				if json.Unmarshal([]byte(status.Error.Details), &details) != nil || details["phase"] != phase {
					t.Fatal("capacity refusal lost its reached phase")
				}
			}
			if len(runtime.databases) != 0 || runtime.passwords != 0 {
				t.Fatal("failed publication retained live runtime or activated credentials")
			}
			wantSnapshot, wantMetadata := 1, 0
			if mode == "sql-nospace" || mode == "prepare-nospace" {
				wantSnapshot = 0
			}
			if mode == "metadata-refused" || mode == "metadata-nospace" || mode == "metadata-cancelled" || mode == "marker-blocked" {
				wantMetadata = 1
			}
			if fs.calls != wantSnapshot || metadata.calls != wantMetadata {
				t.Fatal("refused execution advanced beyond its reached boundary", fs.calls, metadata.calls)
			}
			var states, instances int
			if err := peer.QueryRow("SELECT count(*) FROM states").Scan(&states); err != nil {
				t.Fatal(err)
			}
			if err := peer.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil {
				t.Fatal(err)
			}
			wantStates := 0
			if mode == "marker-blocked" {
				wantStates = 1
			}
			if states != wantStates || instances != 0 {
				t.Fatal("refusal fabricated metadata or published an instance", states, instances)
			}
			// Keep the unrelated admitted Liquibase history byte-for-byte intact.
			after := issue174ManagerInventory(t, peer)
			for _, table := range []string{"liquibase_job_bindings", "liquibase_execution_bindings", "prepare_liquibase_job_finalizations", "prepare_liquibase_sessions", "prepare_step_attempts"} {
				if _, exists := before[table]; !exists {
					t.Fatal("missing independent history table", table)
				}
				if !reflect.DeepEqual(after[table], before[table]) {
					t.Fatal("psql refusal changed unrelated Liquibase history", table)
				}
			}
			if mode == "metadata-refused" || mode == "metadata-nospace" {
				cleanup := 0
				for _, removed := range fs.removed {
					if removed == fs.target {
						cleanup++
					}
				}
				if fs.target == "" || cleanup != 1 {
					t.Fatal("metadata refusal lost its exact bounded snapshot cleanup", cleanup)
				}
			}
		})
	}
}
