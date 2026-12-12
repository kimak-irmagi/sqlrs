// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"database/sql/driver"
	"reflect"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// P02/J02: readers must reject inconsistent returned planning metadata before
// granting recovery/public-result authority. Forward existing normal SQLite
// rows; do not construct replay/cancelled-disposal histories or physical proof.
// See issue174-coverage-program-2026-11-18.md, J02/P02.
func TestIssue174PlanningReaderIntegrity(t *testing.T) {
	type scenario struct {
		name, prefix string
		fields       map[int]driver.Value
	}
	type family struct {
		name, style, action string
		call                func(*testing.T, *queue.SQLiteStore, *planningDBFixture) (any, bool, error)
		cases               []scenario
	}
	families := []family{
		{name: "attempt", style: "plan", action: "projection", call: func(t *testing.T, q *queue.SQLiteStore, p *planningDBFixture) (any, bool, error) {
			return q.LoadPlanningAttempt(t.Context(), p.attempt.JobID, 1)
		}, cases: []scenario{
			{"conversion", "SELECT a.job_id,a.task_id,a.attempt_no", map[int]driver.Value{2: "not-an-ordinal"}},
			{"empty-capture", "SELECT a.job_id,a.task_id,a.attempt_no", map[int]driver.Value{23: ""}},
			{"duplicate-capture", "SELECT a.job_id,a.task_id,a.attempt_no", map[int]driver.Value{23: "same", 24: "same"}},
			{"helper-lease", "SELECT count(*) FROM prepare_artifact_leases", map[int]driver.Value{0: int64(0)}},
			{"missing-clone", "SELECT a.job_id,a.task_id,a.attempt_no", map[int]driver.Value{14: "other-clone"}},
			{"missing-runtime", "SELECT a.job_id,a.task_id,a.attempt_no", map[int]driver.Value{21: nil, 22: "active"}},
			{"wrong-protocol", "SELECT a.job_id,a.task_id,a.attempt_no", map[int]driver.Value{28: "unknown"}},
			{"legacy-unbound", "SELECT a.job_id,a.task_id,a.attempt_no", map[int]driver.Value{13: int64(1)}},
		}},
		{name: "result", style: "plan", action: "projection", call: func(t *testing.T, q *queue.SQLiteStore, p *planningDBFixture) (any, bool, error) {
			return q.LoadPlanningResult(t.Context(), p.attempt.JobID)
		}, cases: []scenario{
			{"missing-attempt", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{2: nil}},
			{"missing-count", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{4: nil}},
			{"missing-output", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{5: nil}},
			{"missing-digest", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{3: nil}},
			{"negative-count", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{4: int64(-1)}},
			{"count-mismatch", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{4: int64(4)}},
			{"unknown-codec", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{0: "unknown"}},
			{"output-digest", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{5: "invalid"}},
			{"changed-digest", "SELECT plan_codec_revision,execution_digest,result_attempt_no", map[int]driver.Value{3: pgDigest("a")}},
			{"changeset-order", "SELECT ordinal,id,author,path,sql_hash", map[int]driver.Value{0: int64(7)}},
			{"changeset-conversion", "SELECT ordinal,id,author,path,sql_hash", map[int]driver.Value{0: "not-an-ordinal"}},
			{"changeset-content", "SELECT ordinal,id,author,path,sql_hash", map[int]driver.Value{1: "other-change"}},
		}},
		{name: "projection", style: "plan", action: "projection", call: func(t *testing.T, q *queue.SQLiteStore, p *planningDBFixture) (any, bool, error) {
			return q.LoadPlanningProjection(t.Context(), p.attempt.JobID)
		}, cases: []scenario{
			{"missing-payload", "SELECT plan_projection_json,plan_projection_digest,plan_projection_saved_at", map[int]driver.Value{0: nil}},
			{"missing-digest", "SELECT plan_projection_json,plan_projection_digest,plan_projection_saved_at", map[int]driver.Value{1: nil}},
			{"missing-time", "SELECT plan_projection_json,plan_projection_digest,plan_projection_saved_at", map[int]driver.Value{2: nil}},
			{"malformed-json", "SELECT plan_projection_json,plan_projection_digest,plan_projection_saved_at", map[int]driver.Value{0: "{"}},
			{"changed-digest", "SELECT plan_projection_json,plan_projection_digest,plan_projection_saved_at", map[int]driver.Value{1: pgDigest("a")}},
		}},
		{name: "decision", style: "explain", action: "decision", call: func(t *testing.T, q *queue.SQLiteStore, p *planningDBFixture) (any, bool, error) {
			return q.LoadPlanningDecision(t.Context(), p.attempt.JobID)
		}, cases: []scenario{
			{"missing-payload", "SELECT cache_decision_json,cache_decision_digest,decision_saved_at", map[int]driver.Value{0: nil}},
			{"missing-digest", "SELECT cache_decision_json,cache_decision_digest,decision_saved_at", map[int]driver.Value{1: nil}},
			{"malformed-json", "SELECT cache_decision_json,cache_decision_digest,decision_saved_at", map[int]driver.Value{0: "{"}},
			{"changed-digest", "SELECT cache_decision_json,cache_decision_digest,decision_saved_at", map[int]driver.Value{1: pgDigest("a")}},
		}},
	}
	for _, group := range families {
		t.Run(group.name, func(t *testing.T) {
			seed, _ := issue174RepeatedPlanningSeed(t, group.style, group.action)
			p, f, _ := seed.copy(t)
			original := issue174ConsumerInventory(t, f.peer)
			want, found, err := group.call(t, p.q, p)
			handoffCheck(t, err)
			if !found || reflect.ValueOf(want).IsZero() {
				t.Fatal("normal reader control lost complete result")
			}
			issue174ConsumerUnchanged(t, f.peer, original)
			for _, tc := range group.cases {
				t.Run(tc.name, func(t *testing.T) {
					p, f, c := seed.copy(t)
					before := issue174ConsumerInventory(t, f.peer)
					q, observation := issue174ObserveFields(t, f, c.native, tc.prefix, tc.fields)
					got, found, err := group.call(t, q, p)
					if err == nil || found || !reflect.ValueOf(got).IsZero() || observation.hits != 1 || observation.badShape {
						t.Fatalf("inconsistent read granted result: found=%v err=%v hits=%d value=%#v", found, err, observation.hits, got)
					}
					// Reuse the same single-connection observer pool after disabling the
					// one returned-field fault. A leaked read transaction prevents recovery.
					observation.prefix = ""
					recoveryCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
					defer cancel()
					// LoadPlanningAttempt owns a short read transaction, so this public read
					// also proves its lease was returned to that exact observer pool.
					recovered, recoveredFound, recoveryErr := q.LoadPlanningAttempt(recoveryCtx, p.attempt.JobID, 1)
					handoffCheck(t, recoveryErr)
					if !recoveredFound || recovered.Attempt.JobID != p.attempt.JobID {
						t.Fatal("reader refusal did not release its observer borrower")
					}
					// The independent connection must still read the complete original value.
					after, ok, readErr := group.call(t, p.q, p)
					handoffCheck(t, readErr)
					if !ok || !reflect.DeepEqual(after, want) {
						t.Fatal("refusal changed original planning authority")
					}
					issue174ConsumerUnchanged(t, f.peer, before)
				})
			}
		})
	}
}
