package prepare

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

type unmaterializedFailureJournal interface {
	LoadLiquibaseFailureOwners(context.Context, queue.FinalizationSnapshot) (queue.LiquibaseFailureOwners, error)
	RetireUnmaterializedLiquibaseFailureSession(context.Context, queue.FinalizationSnapshot, queue.LiquibaseSessionRecord, func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error, string) error
}

// retireUnmaterializedFailureOwners handles only actual admitted owners whose
// creation never began. It never stops/deletes a discovered resource. Existing
// finalization still checks every other owner before projection retirement.
// Requirements: issue171 delivery section 4B, B06/JF05.
func (m *PrepareService) retireUnmaterializedFailureOwners(ctx context.Context, q normalLiquibaseJournal, runtime normalLiquibaseRuntime, intent queue.FinalizationSnapshot) error {
	journal, ok := q.(unmaterializedFailureJournal)
	if !ok {
		return queue.ErrLiquibaseFinalization
	}
	owners, err := journal.LoadLiquibaseFailureOwners(ctx, intent)
	if err != nil {
		return err
	}
	for _, session := range owners.Sessions {
		if session.RetiredAt != nil {
			continue
		}
		if err := journal.RetireUnmaterializedLiquibaseFailureSession(ctx, intent, session, m.verifyUnmaterializedSession(runtime), m.normalTimestamp()); err != nil {
			return err
		}
	}
	return nil
}

// An absent final entry is meaningful only beneath intact real directories.
// Reject traversal and linked ancestors; no filesystem mutation is performed.
func absentUnmaterializedCloneDirectory(root, job, ref string) error {
	parts := strings.Split(ref, "/")
	if len(parts) != 3 || parts[0] != "jobs" || parts[1] != job || !strings.HasPrefix(parts[2], "runtime_") || strings.ContainsAny(ref, `\:`) || filepath.IsAbs(ref) {
		return queue.ErrLiquibaseFinalization
	}
	current := filepath.Clean(root)
	for index := 0; index <= len(parts); index++ {
		info, err := os.Lstat(current)
		if index == len(parts) {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			return queue.ErrLiquibaseFinalization
		}
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return queue.ErrLiquibaseFinalization
		}
		current = filepath.Join(current, parts[index])
	}
	return queue.ErrLiquibaseFinalization
}

// BC3 and B06 require the same independent physical observations.
func (m *PrepareService) verifyUnmaterializedSession(runtime normalLiquibaseRuntime) func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error {
	return func(ctx context.Context, s queue.LiquibaseSessionRecord, c queue.ClonePlan) error {
		// B06 requires two different Docker namespaces. An executor lookup
		// cannot establish absence of the planned database.
		db, ok := runtime.(interface {
			InspectNamedDatabaseContainer(context.Context, string) (engineRuntime.ContainerInspection, bool, error)
		})
		if !ok || s.PlannedRunnerName == "" || c.PlannedRuntimeName == "" {
			return queue.ErrLiquibaseFinalization
		}
		if _, found, err := runtime.InspectNamedContainer(ctx, s.PlannedRunnerName); err != nil {
			return err
		} else if found {
			return queue.ErrLiquibaseFinalization
		}
		if _, found, err := db.InspectNamedDatabaseContainer(ctx, c.PlannedRuntimeName); err != nil {
			return err
		} else if found {
			return queue.ErrLiquibaseFinalization
		}
		return absentUnmaterializedCloneDirectory(m.stateStoreRoot, s.JobID, c.Ref)
	}
}
