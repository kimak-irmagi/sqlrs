package prepare

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/preparecost"
)

type issue174ManagerReportWriter struct{ frames chan []byte }

func (w issue174ManagerReportWriter) Write(data []byte) (int, error) {
	w.frames <- append([]byte(nil), data...)
	return len(data), nil
}

// O01/S01 observer compatibility: an explicitly unavailable common clock must
// not alter real Submit success/cancellation or retain an unfinished root. This
// is an unavailable-clock control, not native common-clock/timeline evidence.
func TestIssue174ManagerObservedAdmission(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		name := "plan-success"
		if cancelled {
			name = "cancelled"
		}
		t.Run(name, func(t *testing.T) {
			m, prepared, _, db, runtime := newIssue174Workflow(t)
			m.async = false
			m.idGen = func() (string, error) { return "issue174-observed-admission", nil }
			writer := issue174ManagerReportWriter{frames: make(chan []byte, 4)}
			m.costTimeline, m.costClock = true, nil
			m.costEmitter = preparecost.NewEmitter(writer)
			request := prepared.request
			request.PlanOnly = true
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if cancelled {
				cancel()
			}
			peer := issue174ManagerPeer(t, db)
			before := issue174ManagerInventory(t, peer)
			accepted, err := m.Submit(ctx, request)
			if cancelled {
				if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(accepted, Accepted{}) || !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) || runtime.starts != 0 {
					t.Fatal("unavailable observation clock changed cancelled admission")
				}
			} else {
				if err != nil || accepted.JobID != "issue174-observed-admission" {
					t.Fatal("unavailable observation clock changed valid admission", err)
				}
				if status, found := m.Get(accepted.JobID); !found || status.Status != StatusSucceeded || status.Result != nil || runtime.starts != 1 || runtime.invocations != 0 {
					t.Fatal("observed plan did not finish its real planner-only control")
				}
			}
			deadline, done := context.WithTimeout(t.Context(), 5*time.Second)
			defer done()
			var report []byte
			select {
			case report = <-writer.frames:
			case <-deadline.Done():
				t.Fatal("admission/worker retained an unfinished observation root")
			}
			text := string(report)
			if strings.Count(text, preparecost.WirePrefix+"begin ") != 1 || strings.Count(text, preparecost.WirePrefix+"end ") != 1 ||
				strings.Contains(text, "span ") || strings.Contains(text, "clock ") || strings.Contains(text, "issue174-") || strings.Contains(text, request.WorkDir) {
				t.Fatal("unavailable clock produced fabricated or private timeline evidence")
			}
			select {
			case frame := <-writer.frames:
				if !strings.HasPrefix(string(frame), preparecost.WirePrefix+"observer ") {
					t.Fatal("unexpected extra observation root")
				}
			case <-deadline.Done():
				t.Fatal("diagnostic delivery did not finish")
			}
			if len(m.running) != 0 || m.costSequence.Load() != 1 {
				t.Fatal("observed admission leaked its worker or emitted a second root")
			}
		})
	}
}
