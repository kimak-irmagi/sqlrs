// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J02/P02: an existing guarded second-attempt fixture cannot grant an initial
// working session while its preview remains incomplete. This is a metadata
// reader qualification, not a replay producer or native absence observation.
func TestIssue174FirstSessionIncompleteReplayRead(t *testing.T) {
	seed, template := newIssue174FirstSessionProof(t)
	positive, _ := seed.copy(t)
	before := mainPathJournalRows(t, positive.peer)
	session, err := positive.q.PlanLiquibaseSession(t.Context(), template)
	handoffCheck(t, err)
	assertIssue174FirstSessionProof(t, positive, before, session)
	const linked = "SELECT count(*),min(old.resolution) FROM prepare_step_attempts old"
	const warnings = "SELECT count(*) FROM prepare_events"
	cases := []struct {
		name, prefix string
		fields       map[int]driver.Value
		schemaError  bool
	}{
		{"incomplete-current-preview", linked, nil, false},
		{"missing-replay-link", linked, map[int]driver.Value{0: int64(0)}, true},
		{"unreadable-link-count", linked, map[int]driver.Value{0: "not-a-count"}, true},
		{"missing-replay-warning", warnings, map[int]driver.Value{0: int64(0)}, true},
		{"duplicate-replay-warning", warnings, map[int]driver.Value{0: int64(2)}, true},
		{"warning-for-never-started", linked, map[int]driver.Value{1: "never_started"}, true},
		{"unknown-previous-resolution", linked, map[int]driver.Value{1: "unknown"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newPlanningDBFixture(t, 0)
			current := planningDBSecondAttempt(t, f)
			var foreignKeys, ignoredChecks int
			handoffCheck(t, f.db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys))
			handoffCheck(t, f.db.QueryRow("PRAGMA ignore_check_constraints").Scan(&ignoredChecks))
			if foreignKeys != 1 || ignoredChecks != 0 {
				t.Fatal("existing fixture disabled schema guards")
			}
			launch := template
			launch.Session.JobID, launch.Session.ExecutionFingerprint = f.attempt.JobID, f.record.ExecutionFingerprint
			launch.Session.CloneID = "first-session-after-preview-replay"
			launch.Session.StartKind, launch.Session.StartID = "image", f.clone.SourceImageID
			launch.Clone = queue.ClonePlan{ID: launch.Session.CloneID, Ref: "jobs/" + f.attempt.JobID + "/first_after_replay", PlannedRuntimeName: "sqlrs-db-first-after-replay", Generation: 3, SourceKind: "image", SourceImageID: f.clone.SourceImageID}
			// Use the existing component observer only for contradictory returned rows;
			// the control returns every actual SQLite value unchanged.
			bridge := &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: f.db, q: f.q}}
			observed, control := issue174ObserveFields(t, bridge, f.db.Driver(), tc.prefix, tc.fields)
			inventory := issue174ConsumerInventory(t, f.db)
			got, err := observed.PlanLiquibaseSession(t.Context(), launch)
			expected := queue.ErrCommonAttempt
			if tc.schemaError {
				expected = queue.ErrPlanningSchema
			}
			if !errors.Is(err, expected) || !reflect.DeepEqual(got, queue.LiquibaseSessionRecord{}) || control.hits != 1 || control.badShape {
				t.Fatal("incomplete or inconsistent preview granted admission or missed its read", err, control.hits)
			}
			issue174ConsumerUnchanged(t, f.db, inventory)
			actual, found, err := f.q.LoadPlanningAttempt(t.Context(), current.JobID, 2)
			handoffCheck(t, err)
			if !found || actual.Attempt.AttemptNo != 2 || actual.Attempt.CloneID != current.CloneID {
				t.Fatal("refusal lost current preview")
			}
			issue174ConsumerUnchanged(t, f.db, inventory)
		})
	}
}

// P02/J02: discarded ordinary replay history is not a cancellation proof.
// Reuse the existing guarded two-attempt fixture; add no producer or SQL row.
func TestIssue174HistoricalPreviewCancellationDistinction(t *testing.T) {
	p := newPlanningDBFixture(t, 0)
	current := planningDBSecondAttempt(t, p)
	bridge := &issue174FailureFixture{issue174DisposalFixture: &issue174DisposalFixture{db: p.db, q: p.q}}
	snapshot := filepath.Join(t.TempDir(), "existing-two-attempt-history.db")
	_, err := p.db.ExecContext(t.Context(), "VACUUM INTO ?", snapshot)
	handoffCheck(t, err)
	seed := &issue174LifecycleSeed{issue174MatrixSeed: &issue174MatrixSeed{f: bridge, snapshot: snapshot}}
	control, native := seed.copy(t)
	before := issue174ConsumerInventory(t, control.peer)
	native.record = true
	want, found, err := control.q.LoadPlanningAttempt(t.Context(), p.attempt.JobID, 1)
	native.record = false
	handoffCheck(t, err)
	if !found || want.Attempt.AttemptNo != 1 || want.Attempt.Resolution != "discarded_clone" || want.ClonePhase != "retained" || want.CancelledDisposal {
		t.Fatal("ordinary historical discard became cancellation authority", want)
	}
	issue174ConsumerUnchanged(t, control.peer, before)
	latest, ok, err := control.q.LoadPlanningAttempt(t.Context(), current.JobID, 2)
	handoffCheck(t, err)
	if !ok || latest.Attempt.CloneID != current.CloneID {
		t.Fatal("historical read lost current preview")
	}
	for index, read := range native.reads {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%02d/stream_%t", index+1, stream), func(t *testing.T) {
				f, refused := seed.copy(t)
				inventory := issue174ConsumerInventory(t, f.peer)
				refused.record, refused.failAt, refused.stream = true, index+1, stream
				got, found, err := f.q.LoadPlanningAttempt(t.Context(), p.attempt.JobID, 1)
				refused.record = false
				if err == nil || found || !reflect.DeepEqual(got, queue.PlanningRecoverySnapshot{}) || refused.hits != 1 || len(refused.reads) != index+1 || refused.reads[index].query != read.query {
					t.Fatal("unreadable historical proof returned partial authority", err, refused.hits)
				}
				issue174ConsumerUnchanged(t, f.peer, inventory)
				retryCtx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
				defer cancel()
				recovered, ok, e := f.q.LoadPlanningAttempt(retryCtx, p.attempt.JobID, 1)
				handoffCheck(t, e)
				if !ok || !reflect.DeepEqual(recovered, want) || f.db.Stats().InUse != 0 {
					t.Fatal("reader lost original snapshot or leaked borrower")
				}
				issue174ConsumerUnchanged(t, f.peer, inventory)
			})
		}
	}
}

// J02: absent current bindings/sessions are ordinary metadata lookup results,
// never reusable state or deletion authority. Both presence and absence come
// from the unchanged real SQLite database, not fabricated driver replies.
func TestIssue174CurrentBindingMissingLookup(t *testing.T) {
	f := newIssue174Disposal(t, true, false, false)
	before := issue174ConsumerInventory(t, f.peer)
	binding, found, err := f.q.GetLiquibaseJobBinding(t.Context(), f.session.JobID)
	handoffCheck(t, err)
	if !found || binding.ExecutionFingerprint != f.session.ExecutionFingerprint || binding.BundleManifestDigest == "" {
		t.Fatal("present job binding control failed")
	}
	state := f.session.CursorID
	fingerprint, found, err := f.q.GetLiquibaseStateExecution(t.Context(), state)
	handoffCheck(t, err)
	if !found || fingerprint != binding.ExecutionFingerprint {
		t.Fatal("present state provenance control failed")
	}
	session, found, err := f.q.ReadLiquibaseSession(t.Context(), f.session.SessionID)
	handoffCheck(t, err)
	if !found || session.JobID != f.session.JobID || session.CloneID != f.session.CloneID || session.RunnerPhase != "stopped" {
		t.Fatal("present session control failed")
	}
	t.Run("job-binding", func(t *testing.T) {
		got, ok, e := f.q.GetLiquibaseJobBinding(t.Context(), "unallocated-binding-job")
		if e != nil || ok || got != (queue.LiquibaseJobBinding{}) {
			t.Fatal("missing job binding returned partial identity", e)
		}
	})
	t.Run("state-provenance", func(t *testing.T) {
		absent := strings.Repeat("f", 64)
		var count int
		handoffCheck(t, f.peer.QueryRow("SELECT count(*) FROM liquibase_state_bindings WHERE state_id=?", absent).Scan(&count))
		if count != 0 {
			t.Fatal("absence fixture unexpectedly reused an existing state")
		}
		got, ok, e := f.q.GetLiquibaseStateExecution(t.Context(), absent)
		if e != nil || ok || got != "" {
			t.Fatal("missing provenance granted reusable state", e)
		}
	})
	t.Run("session", func(t *testing.T) {
		got, ok, e := f.q.ReadLiquibaseSession(t.Context(), "unallocated-session")
		if e != nil || ok || !reflect.DeepEqual(got, queue.LiquibaseSessionRecord{}) {
			t.Fatal("missing session returned partial ownership", e)
		}
	})
	again, ok, err := f.q.ReadLiquibaseSession(t.Context(), session.SessionID)
	handoffCheck(t, err)
	if !ok || !reflect.DeepEqual(again, session) {
		t.Fatal("missing lookup changed original session")
	}
	issue174ConsumerUnchanged(t, f.peer, before)
}
