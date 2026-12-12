// Audited normal-history reuse: issue173-completion-program-2026-12-07.md F01/F02/F03.
package queue_test

import (
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
)

// P02/J02: repeats preserve ordered plan metadata and capture byte counts.
// Missing/contradictory observations return no usable evidence. All persisted
// rows come from normal writers; observers change only returned metadata.
func TestIssue174PlanningMetadataRepeatContract(t *testing.T) {
	t.Run("unsaved-result", func(t *testing.T) {
		seed := newIssue174PlanningMatrix(t, "save")
		f, _ := seed.seed.copy(t)
		before := issue174ConsumerInventory(t, f.peer)
		got, found, err := f.q.LoadPlanningResult(t.Context(), seed.p.attempt.JobID)
		handoffCheck(t, err)
		if found || !reflect.ValueOf(got).IsZero() {
			t.Fatal("unsaved plan returned metadata authority")
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
	seed := newIssue174PlanningLifecycleSeed(t, "plan", "projection")
	t.Run("saved-result-repeat", func(t *testing.T) {
		p, f, _ := seed.copy(t)
		before := issue174ConsumerInventory(t, f.peer)
		digest, err := p.q.SavePlanningResult(t.Context(), p.attempt.JobID, 1, pgDigest("2"), p.changes, issue174Later)
		handoffCheck(t, err)
		if digest != p.planDigest {
			t.Fatal("repeat changed original ordered plan digest")
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
	for _, mode := range []string{"output", "attempt", "order", "metadata", "invalid-utf8"} {
		t.Run("changed-result/"+mode, func(t *testing.T) {
			p, f, _ := seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			output, attempt := pgDigest("2"), 1
			changes := append([]planningcodec.Changeset(nil), p.changes...)
			switch mode {
			case "output":
				output = pgDigest("4")
			case "attempt":
				attempt = 2
			case "order":
				changes[0], changes[1] = changes[1], changes[0]
			case "metadata":
				changes[0].ID = "different"
			case "invalid-utf8":
				changes[0].Author = string([]byte{255})
			}
			if digest, err := p.q.SavePlanningResult(t.Context(), p.attempt.JobID, attempt, output, changes, issue174Later); err == nil || digest != "" {
				t.Fatal("changed plan repeat returned a replacement digest", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
	capture := newIssue174PlanningMatrix(t, "output-read")
	t.Run("capture-control", func(t *testing.T) {
		f, _ := capture.seed.copy(t)
		before := issue174ConsumerInventory(t, f.peer)
		id, err := f.q.RecordVerifiedPlanningCapture(t.Context(), capture.p.attempt, 1, capture.proof(), issue174Later)
		handoffCheck(t, err)
		if id != capture.output {
			t.Fatal("repeat changed original output evidence ID")
		}
		issue174ConsumerUnchanged(t, f.peer, before)
	})
	for _, mode := range []string{"negative-stdout", "negative-stderr", "manifest", "changed-bytes"} {
		t.Run("capture/"+mode, func(t *testing.T) {
			f, _ := capture.seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			proof := capture.proof()
			switch mode {
			case "negative-stdout":
				proof.StdoutBytes = -1
			case "negative-stderr":
				proof.StderrBytes = -1
			case "manifest":
				proof.ManifestRef = "other-manifest"
			case "changed-bytes":
				proof.StdoutBytes++
			}
			if id, err := f.q.RecordVerifiedPlanningCapture(t.Context(), capture.p.attempt, 1, proof, issue174Later); err == nil || id != 0 {
				t.Fatal("contradictory output proof granted evidence", err)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
	const prefix = "SELECT e.evidence_id,\njson_extract(e.facts_json,'$.observation.stderr_digest')"
	for _, tc := range []struct {
		name  string
		index int
		value any
	}{
		{"unscannable-id", 0, struct{}{}}, {"nonpositive-id", 0, int64(0)}, {"invalid-stderr-digest", 1, "invalid"}, {"negative-stderr-bytes", 2, int64(-1)},
	} {
		t.Run("evidence/"+tc.name, func(t *testing.T) {
			f, c := capture.seed.copy(t)
			before := issue174ConsumerInventory(t, f.peer)
			// Qualify the exact read before refusing its returned conversion/metadata.
			id, err := f.q.ReadPlanningOutputEvidence(t.Context(), capture.p.attempt, 1, pgDigest("2"))
			handoffCheck(t, err)
			if id != capture.output {
				t.Fatal("output reader lost normal evidence")
			}
			q, observer := issue174FinalizationObserver(t, f, c.native, prefix, tc.index, tc.value)
			if id, err := q.ReadPlanningOutputEvidence(t.Context(), capture.p.attempt, 1, pgDigest("2")); err == nil || id != 0 || observer.hits != 1 {
				t.Fatal("malformed output observation granted evidence", err, observer.hits)
			}
			issue174ConsumerUnchanged(t, f.peer, before)
		})
	}
}
