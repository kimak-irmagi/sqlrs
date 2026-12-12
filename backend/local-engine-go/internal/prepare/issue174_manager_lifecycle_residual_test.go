package prepare

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/managedidentity"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/sqliteconn"
)

// O01/J02, issue174-coverage-program-2026-11-18: normal admission is the
// positive control. The wrapper refuses only the reached public read/admission
// boundary; it never manufactures successful journal data or past history.
type issue174ManagerRefusal struct {
	*queue.SQLiteStore
	cancel bool
}

type issue174ManagerAdmissionQueue struct {
	queue.Store
	refuse bool
	calls  int
}

func (q *issue174ManagerAdmissionQueue) CreateJob(ctx context.Context, job queue.JobRecord) error {
	q.calls++
	if q.refuse {
		return errIssue174WorkflowRefused
	}
	return q.Store.CreateJob(ctx, job)
}

func (q *issue174ManagerRefusal) LoadContainerJobView(context.Context, string) (queue.ContainerJobView, error) {
	return queue.ContainerJobView{}, errIssue174WorkflowRefused
}
func (q *issue174ManagerRefusal) RequestJobCancellation(ctx context.Context, id, at string) (queue.JobCancellation, error) {
	if q.cancel {
		return queue.JobCancellation{}, errIssue174WorkflowRefused
	}
	return q.SQLiteStore.RequestJobCancellation(ctx, id, at)
}

// issue174ManagerPeer reads an independent connection to the actual admitted
// database. Complete table inventories include private ownership and sequences;
// comparisons never print retained credentials, SQL or private journal values.
func issue174ManagerPeer(t *testing.T, db *sql.DB) *sql.DB {
	t.Helper()
	var sequence int
	var name, path string
	if err := db.QueryRow("PRAGMA database_list").Scan(&sequence, &name, &path); err != nil || name != "main" || path == "" {
		t.Fatal("independent inventory requires the real main database", err)
	}
	peer, err := sqliteconn.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = peer.Close() })
	return peer
}

func issue174ManagerInventory(t *testing.T, peer *sql.DB) map[string][]string {
	t.Helper()
	rows, err := peer.Query("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var table string
		if err = rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, table)
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err = rows.Close(); err != nil {
		t.Fatal(err)
	}
	result := make(map[string][]string, len(tables))
	for _, table := range tables {
		quoted := `"` + strings.ReplaceAll(table, `"`, `""`) + `"`
		rows, err := peer.Query("SELECT * FROM " + quoted)
		if err != nil {
			t.Fatal(err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		result[table] = []string{}
		for rows.Next() {
			values := make([]any, len(columns))
			pointers := make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err = rows.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(values)
			if err != nil {
				t.Fatal("inventory encoding failed")
			}
			result[table] = append(result[table], string(encoded))
		}
		if err = rows.Err(); err != nil {
			t.Fatal(err)
		}
		if err = rows.Close(); err != nil {
			t.Fatal(err)
		}
		sort.Strings(result[table])
	}
	return result
}

func TestIssue174ManagerProjectionRefusal(t *testing.T) {
	for _, mode := range []string{"missing-capability", "read-refused"} {
		for _, surface := range []string{"status", "jobs", "events"} {
			t.Run(mode+"/"+surface, func(t *testing.T) {
				m, _, job, db, runtime := newIssue174Workflow(t)
				base := m.queue.(*queue.SQLiteStore)
				if status, found := m.Get(job); !found || status.JobID != job || status.Status != StatusQueued {
					t.Fatal("valid admitted status control unavailable")
				}
				if jobs := m.ListJobs(job); len(jobs) != 1 || jobs[0].JobID != job {
					t.Fatal("valid admitted listing control unavailable")
				}
				if _, found, done, err := m.EventsSince(job, 0); err != nil || !found || done {
					t.Fatal("valid admitted event control unavailable", err)
				}
				peer := issue174ManagerPeer(t, db)
				before := issue174ManagerInventory(t, peer)
				if mode == "missing-capability" {
					m.queue = issue174NarrowQueue{Store: base}
				} else {
					m.queue = &issue174ManagerRefusal{SQLiteStore: base}
				}
				switch surface {
				case "status":
					if status, found := m.Get(job); found || !reflect.DeepEqual(status, Status{}) {
						t.Fatal("unavailable projection published a status")
					}
				case "jobs":
					if jobs := m.ListJobs(job); len(jobs) != 0 {
						t.Fatal("unavailable projection published a listing")
					}
				case "events":
					events, found, done, err := m.EventsSince(job, 0)
					want := errIssue174WorkflowRefused
					if mode == "missing-capability" {
						want = queue.ErrPlanningSchema
					}
					if !errors.Is(err, want) || !found || done || len(events) != 0 {
						t.Fatal("unavailable event projection reported completion or data")
					}
				}
				if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) || runtime.starts != 0 || runtime.invocations != 0 {
					t.Fatal("public read mutated history or started work")
				}
			})
		}
	}
}

func TestIssue174ManagerCancellationRefusal(t *testing.T) {
	for _, mode := range []string{"missing-capability", "admission-refused"} {
		t.Run(mode, func(t *testing.T) {
			m, _, job, db, runtime := newIssue174Workflow(t)
			base := m.queue.(*queue.SQLiteStore)
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			want := errIssue174WorkflowRefused
			if mode == "missing-capability" {
				m.queue = issue174NarrowQueue{Store: base}
				want = queue.ErrLiquibaseFinalization
			} else {
				m.queue = &issue174ManagerRefusal{SQLiteStore: base, cancel: true}
			}
			status, found, accepted, err := m.Cancel(job)
			if !errors.Is(err, want) || !found || accepted || !reflect.DeepEqual(status, Status{}) {
				t.Fatal("refused cancellation reported acceptance")
			}
			if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
				t.Fatal("refused cancellation changed durable authority")
			}
			m.queue = base
			status, found, accepted, err = m.Cancel(job)
			if err != nil || !found || !accepted || status.Status != StatusQueued {
				t.Fatal("valid cancellation control was not accepted", err)
			}
			if cancellation, found, err := base.LoadJobCancellation(t.Context(), job); err != nil || !found || cancellation.JobID != job {
				t.Fatal("accepted cancellation was not durable", err)
			}
			if runtime.starts != 0 || runtime.invocations != 0 {
				t.Fatal("cancellation launched work")
			}
		})
	}
}

// O01: interrupted container work is paused for #170, never routed through
// legacy mutable-input recovery. Only the public pause and its event may change;
// every private execution/session/credential/ownership row stays identical.
func TestIssue174ManagerRecoveryDoesNotReplay(t *testing.T) {
	for _, status := range []string{StatusQueued, StatusRunning} {
		t.Run(status, func(t *testing.T) {
			m, _, job, db, runtime := newIssue174Workflow(t)
			base := m.queue.(*queue.SQLiteStore)
			m.now = func() time.Time { return time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC) }
			if status == StatusRunning {
				if err := base.UpdateJob(t.Context(), job, queue.JobUpdate{Status: strPtr(status), StartedAt: strPtr(m.normalTimestamp())}); err != nil {
					t.Fatal(err)
				}
			}
			original, found, err := base.GetJob(t.Context(), job)
			if err != nil || !found || original.Status != status {
				t.Fatal("normal admitted recovery control unavailable", err)
			}
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			var sequence int64
			if err := peer.QueryRow("SELECT coalesce((SELECT seq FROM sqlite_sequence WHERE name='prepare_events'),0)").Scan(&sequence); err != nil {
				t.Fatal(err)
			}
			if err := m.Recover(t.Context()); err != nil {
				t.Fatal(err)
			}
			problem, err := json.Marshal(ErrorResponse{Code: "recovery_required", Message: "Liquibase work requires reconciliation"})
			if err != nil {
				t.Fatal(err)
			}
			expected := original
			expected.Status, expected.ErrorJSON = "recovery_required", strPtr(string(problem))
			actual, found, err := base.GetJob(t.Context(), job)
			if err != nil || !found || !reflect.DeepEqual(actual, expected) {
				t.Fatal("recovery changed the original request or lost the safe pause", err)
			}
			events, err := base.ListEventsSince(t.Context(), job, 0)
			if err != nil || len(events) != 1 {
				t.Fatal("recovery must publish exactly one pause event", err)
			}
			wantEvent := queue.EventRecord{Seq: sequence + 1, JobID: job, Type: "error", Ts: m.normalTimestamp(), Status: strPtr("recovery_required"), ErrorJSON: strPtr(string(problem))}
			if !reflect.DeepEqual(events[0], wantEvent) {
				t.Fatal("recovery event contains a different outcome or private data")
			}
			after := issue174ManagerInventory(t, peer)
			for table, rows := range before {
				if table != "prepare_jobs" && table != "prepare_events" && table != "sqlite_sequence" && !reflect.DeepEqual(rows, after[table]) {
					t.Fatal("recovery mutated retained private authority in", table)
				}
			}
			if len(before) != len(after) {
				t.Fatal("recovery changed the schema inventory")
			}
			if runtime.starts != 0 || runtime.invocations != 0 || runtime.passwords != 0 || runtime.verifications != 0 || len(runtime.containers) != 0 || len(runtime.databases) != 0 {
				t.Fatal("recovery automatically resumed native work")
			}
			if err := m.Recover(t.Context()); err != nil || !reflect.DeepEqual(after, issue174ManagerInventory(t, peer)) {
				t.Fatal("repeated recovery replayed or changed the paused history", err)
			}
		})
	}
}

// O01/J02: resolve/identity refusal cannot durably admit a request; a reached
// CreateJob refusal cannot report acceptance. The control uses real admission
// and stops the worker at its existing store-validation boundary before native I/O.
func TestIssue174ManagerManagedAdmissionRefusal(t *testing.T) {
	for _, boundary := range []string{"image", "identity", "queue"} {
		t.Run(boundary, func(t *testing.T) {
			m, prepared, db, _, _ := managedExecutionFixture(t)
			m.async = false
			m.validateStore = func(string) error { return errIssue174WorkflowRefused }
			m.idGen = func() (string, error) { return "issue174-admission-control", nil }
			runtime := &fakeRuntime{resolvedImage: prepared.request.ImageID}
			m.runtime = runtime
			q := &issue174ManagerAdmissionQueue{Store: m.queue}
			m.queue = q
			accepted, err := m.Submit(t.Context(), prepared.request)
			if err != nil || accepted.JobID != "issue174-admission-control" || q.calls != 1 {
				t.Fatal("valid managed admission control failed", err)
			}
			if job, found, err := q.GetJob(t.Context(), accepted.JobID); err != nil || !found || job.Status != StatusFailed {
				t.Fatal("control did not stop at the reached pre-runtime boundary", err)
			}
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			m.idGen = func() (string, error) { return "issue174-admission-refused", nil }
			q.calls = 0
			request := prepared.request
			switch boundary {
			case "image":
				request.ImageID = "postgres:17"
				runtime.resolveErr = errIssue174WorkflowRefused
			case "identity":
				request.ImageID = "postgres@sha256:invalid"
			case "queue":
				q.refuse = true
			}
			accepted, err = m.Submit(t.Context(), request)
			if err == nil || !reflect.DeepEqual(accepted, Accepted{}) {
				t.Fatal("refused admission reported acceptance")
			}
			if boundary == "identity" && !errors.Is(err, managedidentity.ErrInvalid) {
				t.Fatal("identity refusal did not reach the real identity validator")
			}
			if boundary == "image" && (len(runtime.resolveCalls) != 1 || runtime.resolveCalls[0] != request.ImageID || !strings.Contains(err.Error(), "cannot resolve image")) {
				t.Fatal("image refusal did not reach the requested resolver exactly once")
			}
			wantCalls := 0
			if boundary == "queue" {
				wantCalls = 1
				if !errors.Is(err, errIssue174WorkflowRefused) {
					t.Fatal("queue refusal lost its cause")
				}
			}
			if q.calls != wantCalls || !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
				t.Fatal("refusal crossed admission or changed retained history")
			}
			if len(runtime.startCalls) != 0 || len(runtime.execCalls) != 0 || runtime.initCreated {
				t.Fatal("admission refusal executed native work")
			}
		})
	}
}

// The deletion interleaving uses the real legacy queue writer after the
// cancellation outcome is durable, before Cancel reads its public status.
type issue174ManagerConcurrentDelete struct {
	*queue.SQLiteStore
	t                         *testing.T
	deleteAfterError, deleted bool
	events                    int
}

func (q *issue174ManagerConcurrentDelete) AppendEvent(ctx context.Context, event queue.EventRecord) (int64, error) {
	sequence, err := q.SQLiteStore.AppendEvent(ctx, event)
	if err != nil {
		return sequence, err
	}
	q.events++
	if event.Type == "error" && q.deleteAfterError {
		job, found, err := q.SQLiteStore.GetJob(ctx, event.JobID)
		if err != nil || !found || job.Status != StatusFailed {
			q.t.Fatal("deletion did not reach a durable terminal outcome", err)
		}
		if err := q.SQLiteStore.DeleteJob(ctx, event.JobID); err != nil {
			q.t.Fatal(err)
		}
		q.deleted = true
	}
	return sequence, nil
}

func TestIssue174ManagerCancellationDeletionInterleaving(t *testing.T) {
	for _, concurrentDelete := range []bool{false, true} {
		name := "retained"
		if concurrentDelete {
			name = "deleted-after-terminal"
		}
		t.Run(name, func(t *testing.T) {
			m, prepared, db, _, _ := managedExecutionFixture(t)
			base := m.queue.(*queue.SQLiteStore)
			const job = "issue174-cancel-delete"
			if err := base.CreateJob(t.Context(), queue.JobRecord{JobID: job, Status: StatusQueued, Purpose: "prepare", PrepareKind: "psql", ImageID: prepared.request.ImageID,
				ResolvedImageID: prepared.effectiveImageID(), LineageRef: prepared.managed.LineageRef, IdentityDigest: prepared.managed.IdentityDigest, CreatedAt: m.normalTimestamp()}); err != nil {
				t.Fatal(err)
			}
			q := &issue174ManagerConcurrentDelete{SQLiteStore: base, t: t, deleteAfterError: concurrentDelete}
			m.queue = q
			runtime := &fakeRuntime{}
			m.runtime = runtime
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			status, found, accepted, err := m.Cancel(job)
			if err != nil || !found || !accepted || q.deleted != concurrentDelete || q.events != 2 {
				t.Fatal("reached cancellation/deletion lost acceptance or its terminal ordering", err)
			}
			if concurrentDelete {
				if !reflect.DeepEqual(status, Status{}) {
					t.Fatal("concurrent deletion manufactured a status")
				}
				if _, found, err := base.GetJob(t.Context(), job); err != nil || found {
					t.Fatal("concurrent deletion resurrected the job", err)
				}
			} else if status.Status != StatusFailed || status.Error == nil || status.Error.Code != "cancelled" {
				t.Fatal("retained cancellation control lost its chosen outcome")
			}
			after := issue174ManagerInventory(t, peer)
			for table, rows := range before {
				if table != "prepare_jobs" && table != "prepare_events" && table != "sqlite_sequence" && !reflect.DeepEqual(rows, after[table]) {
					t.Fatal("cancellation/deletion changed private authority in", table)
				}
			}
			if m.getRunner(job) != nil || len(runtime.startCalls) != 0 || len(runtime.execCalls) != 0 || len(runtime.initCalls) != 0 {
				t.Fatal("cancellation/deletion leaked an owner or executed native work")
			}
		})
	}
}
