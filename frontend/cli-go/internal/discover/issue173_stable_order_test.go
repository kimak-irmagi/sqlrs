package discover

import (
	"reflect"
	"testing"

	"github.com/sqlrs/cli/internal/alias"
)

// F11/F14: equal-score suggestions have a reproducible order, independent of
// filesystem enumeration. The literal expected output pins class/kind ties.
func TestIssue173DiscoveryStableSuggestionOrder(t *testing.T) {
	input := []Finding{
		{Score: 10, File: "b", Type: alias.ClassPrepare, Kind: "psql"},
		{Score: 10, File: "a", Type: alias.ClassRun, Kind: "psql"},
		{Score: 10, File: "a", Type: alias.ClassPrepare, Kind: "psql"},
		{Score: 10, File: "a", Type: alias.ClassPrepare, Kind: "lb"},
	}
	want := []Finding{input[3], input[2], input[1], input[0]}
	for _, reverse := range []bool{false, true} {
		got := append([]Finding(nil), input...)
		if reverse {
			for i, j := 0, len(got)-1; i < j; i, j = i+1, j-1 {
				got[i], got[j] = got[j], got[i]
			}
		}
		sortAliasFindings(got)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("unstable suggestion order: %+v", got)
		}
		candidates := make([]validatedCandidate, len(input))
		for i, item := range input {
			candidates[i] = validatedCandidate{candidateProposal: candidateProposal{fileRecord: fileRecord{WorkspaceRel: item.File}, Score: item.Score, Class: item.Type, Kind: item.Kind}}
		}
		rankValidatedCandidates(candidates)
		for i, item := range candidates {
			if item.WorkspaceRel != want[i].File || item.Class != want[i].Type || item.Kind != want[i].Kind {
				t.Fatal("candidate rank disagrees with literal ordering", candidates)
			}
		}
	}
}
