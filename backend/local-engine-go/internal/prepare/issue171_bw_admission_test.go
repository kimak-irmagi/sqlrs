package prepare

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/store"
)

type bwSource struct {
	store.Store
	id      string
	reads   int
	observe func() (bool, error)
}

func (s *bwSource) GetState(ctx context.Context, id string) (store.StateEntry, bool, error) {
	entry, ok, err := s.Store.GetState(ctx, id)
	if id == s.id && ok && err == nil {
		s.reads++
		if s.reads == 2 {
			if ok, err = s.observe(); !ok || err != nil {
				return store.StateEntry{}, ok, err
			}
		}
	}
	return entry, ok, err
}

// BW1, issue171-b-coverage-2026-12-25. A normal psql donor wins after
// planning or immediately before build locking. A prediction cannot survive
// a missing source or replace a failed durable task admission.
func TestIssue171BW1Admission(t *testing.T) {
	for _, route := range []string{"executor", "build"} {
		for _, cut := range []string{"control", "missing", "read-error", "write-error"} {
			t.Run(route+"/"+cut, func(t *testing.T) {
				m, p, _, _, r := newIssue174Workflow(t)
				m.dbms = &issue171CheckpointDBObserver{Connector: m.dbms, runtime: r, stopped: map[string]bool{}}
				m.async = false
				seq := 0
				m.idGen = func() (string, error) { seq++; return fmt.Sprintf("bw1-%d", seq), nil }
				sql := &fakePsqlRunner{output: "SELECT 1\n"}
				m.psql = sql
				req := Request{PrepareKind: "psql", ImageID: p.request.ImageID, PsqlArgs: []string{"-c", "SELECT 1"}}
				journal := &issue171LateCacheJournal{SQLiteStore: m.queue.(*queue.SQLiteStore)}
				m.queue = journal
				var target string
				checked, writes := 0, 0
				publish := func() {
					donor, err := m.Submit(t.Context(), req)
					if err != nil {
						t.Fatal(err)
					}
					status, ok := m.Get(donor.JobID)
					if !ok || status.Result == nil || status.Result.StateID != target || len(sql.runs) != 1 {
						t.Fatal("donor", status.Error)
					}
					m.store = &bwSource{Store: m.store, id: target, observe: func() (bool, error) {
						checked++
						probe, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
						defer cancel()
						if err := withEvictLock(probe, m.stateStoreRoot, func() error { return nil }); !errors.Is(err, context.DeadlineExceeded) {
							t.Fatal("unlocked recheck", err)
						}
						switch cut {
						case "missing":
							return false, nil
						case "read-error":
							return false, bwUnavailable
						}
						return true, nil
					}}
					journal.beforeSuccess = func() error {
						writes++
						if cut == "write-error" {
							return bwUnavailable
						}
						return nil
					}
				}
				journal.afterPlan = func(tasks []queue.TaskRecord) {
					for _, task := range tasks {
						if task.Type == "state_execute" && task.Cached != nil && !*task.Cached {
							target = *task.OutputStateID
						}
					}
					if target == "" {
						t.Fatal("need cache miss")
					}
					if route == "executor" {
						publish()
						return
					}
					dir, err := m.statefs.StateDir(m.stateStoreRoot, req.ImageID, target)
					if err != nil {
						t.Fatal(err)
					}
					m.statefs = &issue171LateCacheFS{StateFS: m.statefs, target: dir, afterEnsure: publish}
				}
				first, err := m.Submit(t.Context(), req)
				if err != nil {
					t.Fatal(err)
				}
				st, ok := m.Get(first.JobID)
				if !ok || checked != 1 || len(sql.runs) != 1 {
					t.Fatal("no recheck or repeated SQL", checked, len(sql.runs), st.Error)
				}
				if cut == "control" {
					if st.Status != StatusSucceeded || st.Result == nil || st.Result.StateID != target || writes != 1 || journal.writes != 1 {
						t.Fatal("admission", st.Error)
					}
				} else if st.Status != StatusFailed || st.Error == nil || st.Result != nil || journal.writes != 0 || (writes == 1) != (cut == "write-error") {
					t.Fatal("unproved admission", st.Status, writes, st.Error)
				}
				entry, found, err := m.store.GetState(t.Context(), target)
				if err != nil || !found || cut != "control" && entry.RefCount != 1 {
					t.Fatal("donor lost", err)
				}
				dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, target)
				if err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join(dir, "workflow-data"))
				if err != nil || string(data) != "owned baseline\n" {
					t.Fatal("donor changed", err)
				}
			})
		}
	}
}
