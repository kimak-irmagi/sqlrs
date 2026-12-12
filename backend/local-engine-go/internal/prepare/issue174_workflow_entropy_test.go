// Audited reuse: issue173-completion-program-2026-12-07.md F05.
package prepare

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/sqlrs/engine-local/internal/preparecost"
)

// W02/O02: the existing prepare entropy dependency may refuse an identifier.
// Trace complete cold/retained and fresh-working histories before refusing each
// reached allocation. This does not change crypto providers or add a product
// seam; native PostgreSQL evidence remains the separate W04 campaign.
type issue174EntropyPoint struct {
	Size, Starts, Invocations int
}

type issue174EntropyReader struct {
	reader       io.Reader
	runtime      *issue174WorkflowRuntime
	points       []issue174EntropyPoint
	failAt, hits int
}

var errIssue174Entropy = errors.New("private entropy provider unavailable")

func (r *issue174EntropyReader) Read(buf []byte) (int, error) {
	r.points = append(r.points, issue174EntropyPoint{Size: len(buf), Starts: r.runtime.starts, Invocations: r.runtime.invocations})
	if len(r.points) == r.failAt {
		r.hits++
		return 0, errIssue174Entropy
	}
	return r.reader.Read(buf)
}

func issue174WorkflowWithEntropy(t *testing.T, m *PrepareService, p preparedRequest, job string, reader *issue174EntropyReader) preparecost.Outcome {
	t.Helper()
	previous := randReader
	randReader = reader
	defer func() { randReader = previous }()
	return runIssue174Workflow(t, m, p, job)
}

func TestIssue174WorkflowEntropyRefusals(t *testing.T) {
	for _, fresh := range []bool{false, true} {
		t.Run(fmt.Sprintf("fresh_%t", fresh), func(t *testing.T) {
			factory := func(t *testing.T) (*PrepareService, preparedRequest, string, *sql.DB, *issue174WorkflowRuntime) {
				if fresh {
					return newIssue174FreshWorkflow(t)
				}
				return newIssue174Workflow(t)
			}
			m, p, job, _, runtime := factory(t)
			control := &issue174EntropyReader{reader: randReader, runtime: runtime}
			if issue174WorkflowWithEntropy(t, m, p, job, control) != preparecost.Succeeded || len(control.points) == 0 {
				t.Fatal("entropy control did not complete a connected successful workflow")
			}
			status, found := m.Get(job)
			if !found || status.Status != StatusSucceeded || status.Result == nil || len(runtime.databases) != 1 || len(runtime.containers) != 0 {
				t.Fatal("entropy control did not complete publication and cleanup")
			}
			for index, point := range control.points {
				t.Run(fmt.Sprintf("allocation_%03d", index+1), func(t *testing.T) {
					m, p, job, db, runtime := factory(t)
					reader := &issue174EntropyReader{reader: randReader, runtime: runtime, failAt: index + 1}
					outcome := issue174WorkflowWithEntropy(t, m, p, job, reader)
					status, found := m.Get(job)
					if outcome != preparecost.Failed || reader.hits != 1 || !reflect.DeepEqual(reader.points, control.points[:index+1]) {
						t.Fatal("entropy refusal missed its admitted control prefix or continued allocating", outcome, reader.points)
					}
					if runtime.invocations != point.Invocations || runtime.starts != point.Starts {
						t.Fatal("entropy refusal invoked more SQL or allocated another database")
					}
					if !found || status.Status != "recovery_required" || status.Result != nil || status.Error == nil || status.Error.Details != "" {
						t.Fatal("entropy refusal falsely finalized or exposed a private diagnostic", status.Error)
					}
					var terminal, instances int
					if err := db.QueryRow(`SELECT count(*) FROM prepare_jobs WHERE job_id=? AND (finished_at IS NOT NULL OR result_json IS NOT NULL)`, job).Scan(&terminal); err != nil {
						t.Fatal(err)
					}
					if err := db.QueryRow(`SELECT count(*) FROM instances`).Scan(&instances); err != nil {
						t.Fatal(err)
					}
					if terminal != 0 || instances != 0 {
						t.Fatal("entropy refusal published terminal or instance authority", terminal, instances)
					}
					if fresh {
						var prefixes int
						if err := db.QueryRow(`SELECT count(*) FROM states WHERE prepare_kind='lb'`).Scan(&prefixes); err != nil || prefixes < 2 {
							t.Fatal("entropy refusal lost the earlier real cache publications", prefixes, err)
						}
					}
				})
			}
		})
	}
}
