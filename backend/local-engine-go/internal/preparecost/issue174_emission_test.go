package preparecost

import (
	"errors"
	"strings"
	"testing"
)

type s01EmissionWriter struct {
	call, fail int
	short      bool
	frames     []string
}

func (w *s01EmissionWriter) Write(p []byte) (int, error) {
	w.call++
	w.frames = append(w.frames, string(p))
	if w.call == w.fail {
		if w.short {
			return len(p) - 1, nil
		}
		return 0, errors.New("private-writer-diagnostic")
	}
	return len(p), nil
}

// S01/C01: one root's complete data precedes its observer marker, and failed
// delivery never leaks arbitrary writer text or certifies a complete emission.
func TestS01EmissionFailureFrames(t *testing.T) {
	r := NewRecorder(true, 73)
	_, end := Start(WithRecorder(t.Context(), r), Request)
	end(Succeeded)
	report := r.Finish()
	for _, fail := range []int{1, 2} {
		for _, short := range []bool{false, true} {
			w := &s01EmissionWriter{fail: fail, short: short}
			e := NewEmitter(w).Emit(report)
			if e == nil || e.Error() != "invalid prepare cost evidence" || w.call != fail {
				t.Fatal("failed delivery qualified", e, w.call)
			}
			if strings.Contains(e.Error(), "private-writer-diagnostic") {
				t.Fatal("writer diagnostic escaped")
			}
		}
	}
	w := &s01EmissionWriter{}
	if e := NewEmitter(w).Emit(report); e != nil || len(w.frames) != 2 || !strings.Contains(w.frames[1], "observer 73 ") {
		t.Fatal("root framing changed", e, w.frames)
	}
}
