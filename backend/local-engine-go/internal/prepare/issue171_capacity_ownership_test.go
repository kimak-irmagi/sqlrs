package prepare

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/preparecost"
	"github.com/sqlrs/engine-local/internal/statefs"
	"github.com/sqlrs/engine-local/internal/store"
)

// Observe the actual normal publication, then set the real byte budget from
// measured filesystem usage. Accounting, SQL history and snapshot bytes are not
// stubbed. The first snapshot fits; the second crosses the high watermark.
type issue171PublishedCapacityBudget struct {
	*queue.SQLiteStore
	m         *PrepareService
	t         *testing.T
	published int
}

func (q *issue171PublishedCapacityBudget) PublishLiquibaseSessionState(ctx context.Context, session queue.LiquibaseSessionRecord, invocation queue.LiquibaseInvocationRecord, entry store.StateCreate, path, kind string, complete, quiet int64, at string) error {
	if err := q.SQLiteStore.PublishLiquibaseSessionState(ctx, session, invocation, entry, path, kind, complete, quiet, at); err != nil {
		return err
	}
	q.published++
	if q.published == 1 {
		usage, err := measureCacheUsage(q.m.stateStoreRoot)
		if err != nil || usage <= 0 {
			q.t.Fatal("real first snapshot byte accounting prerequisite", usage, err)
		}
		q.m.config.(*fakeConfigStore).values["cache.capacity.maxBytes"] = usage * 3 / 2
	}
	return nil
}

// A11/CC12 permits snapshot overshoot but checks the committed checkpoint before
// another SQL child or instance admission. Both real published outputs remain
// protected by their own unfinished task owner. Runtime observations here are
// ordinary doubles; native PostgreSQL qualification is separate.
// Requirements: issue171-delivery-plan-2026-12-13.md section 4C metadata_commit.
func TestIssue171A11CapacityOwnership(t *testing.T) {
	t.Run("two-snapshots-cross-watermark", func(t *testing.T) {
		m, p, job, db, r := newIssue174Workflow(t)
		m.config = &fakeConfigStore{values: map[string]any{
			"cache.capacity.maxBytes": int64(0), "cache.capacity.reserveBytes": int64(0),
			"cache.capacity.highWatermark": 0.90, "cache.capacity.lowWatermark": 0.80,
			"cache.capacity.minStateAge": "0s",
		}}
		base := m.queue.(*queue.SQLiteStore)
		observed := &issue171PublishedCapacityBudget{SQLiteStore: base, m: m, t: t}
		m.queue = observed
		outcome := runIssue174Workflow(t, m, p, job)
		status, found := m.Get(job)
		if outcome != preparecost.Failed || !found || status.Status != "recovery_required" || observed.published != 2 || r.invocations != 2 || r.passwords != 0 {
			t.Fatal("capacity was checked after starting more work", outcome, status.Status, observed.published, r.invocations, r.passwords)
		}
		var instances, published int
		if err := db.QueryRow("SELECT count(*) FROM instances").Scan(&instances); err != nil || instances != 0 {
			t.Fatal("pressure admitted a user instance", instances, err)
		}
		if err := db.QueryRow(`SELECT count(*) FROM prepare_tasks WHERE job_id=? AND type='state_execute' AND status='succeeded'`, job).Scan(&published); err != nil || published != 2 {
			t.Fatal("pressure erased committed outputs", published, err)
		}
		states, err := m.store.ListStates(t.Context(), store.StateFilters{})
		if err != nil || len(states) != 2 {
			t.Fatal("two actual snapshots were not retained", len(states), err)
		}
		for _, entry := range states {
			path, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, entry.StateID)
			if err != nil {
				t.Fatal(err)
			}
			if err := statefs.VerifyPublishedMarker(path, "copy"); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(path, "workflow-data")); err != nil || string(data) != "owned baseline\n" {
				t.Fatal("pressure changed published bytes", err)
			}
			if held, err := base.IsStatePinnedForPrepare(t.Context(), entry.StateID); err != nil || !held {
				t.Fatal("pressure lost independent output ownership", held, err)
			}
		}
		if _, found, err := base.LoadFinalization(t.Context(), job); err != nil || found {
			t.Fatal("capacity pause fabricated a terminal outcome", found, err)
		}
		if len(r.databases) != 1 || len(r.containers) != 1 {
			t.Fatal("capacity pause discarded healthy retained resources")
		}
	})
}
