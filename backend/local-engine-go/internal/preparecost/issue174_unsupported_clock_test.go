//go:build !linux

package preparecost

import (
	"bytes"
	"testing"
)

// S01/C01: an explicitly requested unsupported shared clock is closed
// diagnostic failure; ordinary work still returns its original result.
func TestS01UnsupportedClockEvidence(t *testing.T) {
	clock := &TimelineClock{reference: 1}
	if n, e := clock.Read(); e == nil || n != 0 {
		t.Fatal("unsupported clock became Linux evidence", n, e)
	}
	r := NewTimelineRecorder(clock, 71)
	_, end := Start(WithRecorder(t.Context(), r), Request)
	end(Succeeded)
	report := r.Finish()
	if report.Complete || report.Root != 71 {
		t.Fatal("unsupported evidence qualified")
	}
	// A retained shared-clock frame must also refuse its emission on this OS.
	var output bytes.Buffer
	report.Clock = &TimelineClockFrame{Domain: "linux-monotonic-relative-v1"}
	report.clock = clock
	if e := NewEmitter(&output).Emit(report); e == nil || output.Len() != 0 {
		t.Fatal("unsupported frame emitted")
	}
	r = NewRecorder(true, 72)
	r.clock = clock
	r.clockFrame = &TimelineClockFrame{}
	r.lastEnd = 7
	if n := r.relativeNow(); n != 7 || !r.invalid {
		t.Fatal("clock refusal changed observed work", n)
	}
}
