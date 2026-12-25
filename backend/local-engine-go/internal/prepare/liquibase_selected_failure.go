package prepare

import (
	"context"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/finalizationcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// closedFinalizationJournal is a read/terminal-completion capability, never
// permission to start a planner, create a runtime, execute SQL or select replay.
type closedFinalizationJournal interface {
	normalLiquibaseJournal
	LoadFinalization(context.Context, string) (queue.FinalizationSnapshot, bool, error)
}

// finishNormalSelectedLiquibaseFailure observes an independently committed
// failure before considering more work or a different outcome. It reuses exact
// existing private-disposal/finalization writers, never interpreting the old
// child's zero exit as failure or granting cleanup of an unknown successor.
// Requirement: issue171 delivery plan section 4B, B05/CS07/LC13.
func (m *PrepareService) finishNormalSelectedLiquibaseFailure(ctx context.Context, q normalLiquibaseJournal, runtime normalLiquibaseRuntime, w *normalLiquibaseWorking) (bool, error) {
	reader, ok := q.(closedFinalizationJournal)
	if !ok {
		return false, nil
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
	defer cancel()
	intent, found, err := reader.LoadFinalization(cleanup, w.session.JobID)
	if err != nil {
		return true, err
	}
	if !found {
		return false, nil
	}
	if intent.Outcome.Kind != finalizationcodec.Failure {
		return true, queue.ErrLiquibaseFinalization
	}
	return true, m.finishNormalLiquibaseFailureSession(cleanup, q, runtime, w, intent)
}

// recoverSelectedLiquibaseFailure closes only a durable failure (B06, JF05).
// No new session, SQL invocation or planning is authorized by this read.
func (m *PrepareService) recoverSelectedLiquibaseFailure(ctx context.Context, jobID string) (bool, error) {
	q, ok := m.queue.(closedFinalizationJournal)
	if !ok {
		return false, nil
	}
	saved, found, err := q.LoadFinalization(ctx, jobID)
	if err != nil {
		return true, err
	}
	if !found || saved.Outcome.Kind != finalizationcodec.Failure {
		return false, nil
	}
	return true, m.withLiquibaseProjectionGate(ctx, jobID, func() error {
		intent, found, err := q.LoadFinalization(ctx, jobID)
		if err != nil {
			return err
		}
		if !found || intent.Digest != saved.Digest || m.getRunner(jobID) != nil {
			return queue.ErrLiquibaseFinalization
		}
		job, found, err := q.GetJob(ctx, jobID)
		if err != nil {
			return err
		}
		if !found {
			return queue.ErrLiquibaseFinalization
		}
		if job.Status == StatusFailed {
			return nil
		}
		if err := q.CheckLiquibaseProjectionCleanup(ctx, intent); err != nil {
			runtime, ok := m.runtime.(normalLiquibaseRuntime)
			if !ok {
				return err
			}
			if err := m.retireUnmaterializedFailureOwners(ctx, q, runtime, intent); err != nil {
				return err
			}
			if err := q.CheckLiquibaseProjectionCleanup(ctx, intent); err != nil {
				return err
			}
		}
		return m.finishNormalLiquibaseUnderProjectionGate(ctx, q, intent)
	})
}
