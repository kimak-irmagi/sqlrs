// Audited reuse: issue173-completion-program-2026-12-07.md F04/F05.
package prepare

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// C01/O03: forwarding observers refuse only existing binding ports. The saved
// row always remains the actual original; contradictory read observations do
// not introduce a producer, replay path, or native authentication claim.
type issue174BindingPortsQueue struct {
	*queue.SQLiteStore
	mode  string
	trace *[]string
}

func (q *issue174BindingPortsQueue) GetLiquibaseJobBinding(ctx context.Context, id string) (queue.LiquibaseJobBinding, bool, error) {
	*q.trace = append(*q.trace, "admitted")
	got, found, err := q.SQLiteStore.GetLiquibaseJobBinding(ctx, id)
	if q.mode == "admitted" && err == nil {
		return queue.LiquibaseJobBinding{}, false, errIssue174WorkflowRefused
	}
	return got, found, err
}
func (q *issue174BindingPortsQueue) GetLiquibaseExecutionForJob(ctx context.Context, id string) (queue.LiquibaseExecutionRecord, bool, error) {
	*q.trace = append(*q.trace, "execution")
	got, found, err := q.SQLiteStore.GetLiquibaseExecutionForJob(ctx, id)
	if q.mode == "execution" && err == nil {
		return queue.LiquibaseExecutionRecord{}, false, errIssue174WorkflowRefused
	}
	if q.mode == "saved-effective" && found {
		got.EffectiveConfigDigest = pgBindingPortDigest("1")
	}
	return got, found, err
}
func pgBindingPortDigest(c string) string { return "sha256:" + strings.Repeat(c, 64) }

type issue174BindingPortsResolver struct {
	LiquibaseImageResolver
	mode  string
	trace *[]string
}

func (r *issue174BindingPortsResolver) Resolve(ctx context.Context, tag string, p engineRuntime.RunnerPlatform) (engineRuntime.RunnerImageBinding, error) {
	*r.trace = append(*r.trace, "resolve")
	got, err := r.LiquibaseImageResolver.Resolve(ctx, tag, p)
	if err != nil {
		return got, err
	}
	switch r.mode {
	case "resolve":
		return engineRuntime.RunnerImageBinding{}, errIssue174WorkflowRefused
	case "resolved-platform":
		got.Platform.Architecture = "arm64"
	case "resolved-tag":
		got.RequestedTag = "different"
	case "resolved-digest":
		got.ManifestDigest = "invalid"
	case "resolved-reference":
		got.DigestRef = "unrelated/image@" + got.ManifestDigest
	}
	return got, nil
}

type issue174BindingPortsRuntime struct {
	LiquibaseImageRuntime
	mode  string
	trace *[]string
}

func (r *issue174BindingPortsRuntime) RunnerPlatform(ctx context.Context) (engineRuntime.RunnerPlatform, error) {
	*r.trace = append(*r.trace, "platform")
	got, err := r.LiquibaseImageRuntime.RunnerPlatform(ctx)
	if r.mode == "platform" && err == nil {
		return engineRuntime.RunnerPlatform{}, errIssue174WorkflowRefused
	}
	return got, err
}

func TestIssue174BindingConsumerPortAuthority(t *testing.T) {
	for _, saved := range []bool{false, true} {
		modes := []string{"control", "admitted", "execution", "platform"}
		if saved {
			modes = append(modes, "saved-effective")
		} else {
			modes = append(modes, "resolve", "resolved-platform", "resolved-tag", "resolved-digest", "resolved-reference")
		}
		for _, mode := range modes {
			state := "fresh"
			if saved {
				state = "saved"
			}
			t.Run(state+"/"+mode, func(t *testing.T) {
				m, p, job, _, _ := costTrimBindingFixture(t)
				original := m.queue.(*queue.SQLiteStore)
				if saved {
					_, cleanup, err := m.bindContainerLiquibase(t.Context(), job.JobID, p)
					if err != nil {
						t.Fatal("saved binding prerequisite failed", err)
					}
					if err := cleanup(); err != nil {
						t.Fatal(err)
					}
				}
				peer, openErr := sql.Open("sqlite", filepath.Join(m.stateStoreRoot, "state.db"))
				if openErr != nil {
					t.Fatal(openErr)
				}
				t.Cleanup(func() { _ = peer.Close() })
				before := issue174ManagerInventory(t, peer)
				trace := []string{}
				m.queue = &issue174BindingPortsQueue{SQLiteStore: original, mode: mode, trace: &trace}
				m.containerLiquibase.Images = &issue174BindingPortsResolver{LiquibaseImageResolver: m.containerLiquibase.Images, mode: mode, trace: &trace}
				m.containerLiquibase.Runtime = &issue174BindingPortsRuntime{LiquibaseImageRuntime: m.containerLiquibase.Runtime, mode: mode, trace: &trace}
				bound, cleanup, err := m.bindContainerLiquibase(t.Context(), job.JobID, p)
				if mode == "control" {
					if err != nil || bound.liquibaseFingerprint == "" || cleanup == nil {
						t.Fatal("binding port control failed", err)
					}
				} else {
					if err == nil || bound.liquibaseFingerprint != "" || bound.liquibaseImageID != "" {
						t.Fatal("refused binding consumer returned usable authority", err)
					}
					if !reflect.DeepEqual(before, issue174ManagerInventory(t, peer)) {
						t.Fatal("refused binding changed durable authority")
					}
				}
				want := []string{"admitted"}
				if mode != "admitted" {
					want = append(want, "platform")
					if mode != "platform" {
						want = append(want, "execution")
						if !saved && mode != "execution" {
							want = append(want, "resolve")
						}
					}
				}
				if !reflect.DeepEqual(trace, want) {
					t.Fatal("binding refusal repeated or advanced a resolution port", trace, want)
				}
				if cleanup != nil {
					if err := cleanup(); err != nil {
						t.Fatal("owned binding cleanup failed", err)
					}
				}
				// Per-copy cleanup must leave no live materialization and must keep CAS.
				if bound.liquibaseProjection != nil {
					if _, err := os.Stat(bound.liquibaseProjection.Sources); !os.IsNotExist(err) {
						t.Fatal("cleanup retained its owned materialization", err)
					}
				}
				if _, err := os.Stat(m.containerLiquibase.Sources.Root); err != nil {
					t.Fatal("binding cleanup removed admitted CAS", err)
				}
			})
		}
	}
}
