// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// J02/T02: readiness observations run outside the writer transaction. Losing
// the caller or borrower after a valid observation must not persist readiness.
// The observer checks real metadata and makes no native Docker readiness claim.
type issue174ReadinessAdmissionProbe struct {
	mainPathJournalReady
	cancel context.CancelFunc
	calls  int
	digest string
	bytes  int64
}

func (v *issue174ReadinessAdmissionProbe) VerifyLiquibaseSessionReady(ctx context.Context, s queue.LiquibaseSessionRecord) (string, int64, error) {
	v.calls++
	digest, size, err := v.mainPathJournalReady.VerifyLiquibaseSessionReady(ctx, s)
	if v.cancel != nil {
		v.cancel()
	}
	if v.digest != "" {
		digest = v.digest
	}
	if v.bytes != 0 {
		size = v.bytes
	}
	return digest, size, err
}

func TestIssue174ReadinessCallerAndBorrowerLoss(t *testing.T) {
	seed := newIssue174LifecycleSeed(t, "ready")
	for _, mode := range []string{"cancelled", "cancel-after-observation", "exhausted-pool"} {
		t.Run(mode, func(t *testing.T) {
			f, c := seed.issue174MatrixSeed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			v := &issue174ReadinessAdmissionProbe{mainPathJournalReady: mainPathJournalReady{db: f.peer, want: f.session}}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if mode == "cancelled" {
				cancel()
			}
			if mode == "cancel-after-observation" {
				v.cancel = cancel
			}
			var release func()
			waits := f.db.Stats().WaitCount
			if mode == "exhausted-pool" {
				conn, err := f.db.Conn(t.Context())
				handoffCheck(t, err)
				t.Cleanup(func() { _ = conn.Close() })
				release = func() { handoffCheck(t, conn.Close()) }
				var deadlineCancel context.CancelFunc
				ctx, deadlineCancel = context.WithTimeout(t.Context(), 500*time.Millisecond)
				defer deadlineCancel()
			}
			c.record = true
			got, err := f.q.RecordLiquibaseSessionReadiness(ctx, f.session, v, mainPathJournalUTC)
			c.record = false
			if release != nil {
				release()
			}
			want, calls := error(context.Canceled), 1
			if mode == "cancelled" {
				calls = 0
			}
			if mode == "exhausted-pool" {
				want = context.DeadlineExceeded
			}
			if !errors.Is(err, want) || !reflect.ValueOf(got).IsZero() || v.calls != calls || len(c.reads) != 0 || len(c.writes) != 0 || f.db.Stats().InUse != 0 {
				t.Fatal("caller/borrower loss persisted readiness or lost its cause", err, v.calls)
			}
			if mode == "exhausted-pool" && f.db.Stats().WaitCount <= waits {
				t.Fatal("valid peer observation did not reach actual writer-pool exhaustion")
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			v.cancel = nil
			ready, err := f.q.RecordLiquibaseSessionReadiness(t.Context(), f.session, v, mainPathJournalUTC)
			handoffCheck(t, err)
			if ready.SessionID != f.session.SessionID || ready.RunnerID != f.session.RunnerID || ready.VerifiedAt != mainPathJournalUTC {
				t.Fatal("same-pool continuation lost exact readiness owner or first time")
			}
		})
	}
}

func TestIssue174ReadinessRepeatObservationAgreement(t *testing.T) {
	seed := newIssue174LifecycleSeed(t, "ready")
	for _, mode := range []string{"digest", "size"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := seed.issue174MatrixSeed.copy(t)
			v := &issue174ReadinessAdmissionProbe{mainPathJournalReady: mainPathJournalReady{db: f.peer, want: f.session}}
			original, err := f.q.RecordLiquibaseSessionReadiness(t.Context(), f.session, v, mainPathJournalUTC)
			handoffCheck(t, err)
			before := issue174ConsumerInventory(t, f.peer)
			if mode == "digest" {
				v.digest = pgDigest("8")
			}
			if mode == "size" {
				v.bytes = original.ReadyBytes + 1
			}
			got, err := f.q.RecordLiquibaseSessionReadiness(t.Context(), f.session, v, issue174Later)
			if !errors.Is(err, queue.ErrCommonAttempt) || !reflect.ValueOf(got).IsZero() || v.calls != 2 || f.db.Stats().InUse != 0 {
				t.Fatal("changed repeat observation replaced immutable readiness", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
			v.digest, v.bytes = "", 0
			got, err = f.q.RecordLiquibaseSessionReadiness(t.Context(), f.session, v, issue174Later)
			handoffCheck(t, err)
			if !reflect.DeepEqual(got, original) {
				t.Fatal("repeat replaced first readiness time or bytes")
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}
