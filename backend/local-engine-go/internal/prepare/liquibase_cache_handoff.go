package prepare

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// tryNormalLiquibaseCacheHandoff consumes a concurrent exact publication after
// this child's successful result, before taking another snapshot. Stop and all
// native disposal stay outside eviction exclusion; the saved selection bridges
// those phases. An uncertain admission/transfer pauses rather than guessing.
// Requirements: docs/architecture/issue171-delivery-plan-2026-12-13.md section 4B.
func (m *PrepareService) tryNormalLiquibaseCacheHandoff(ctx context.Context, q normalLiquibaseJournal, runtime normalLiquibaseRuntime, p preparedRequest, task taskState, w *normalLiquibaseWorking) (bool, error) {
	entry, found, err := m.loadManagedState(ctx, task.OutputStateID, p)
	if err != nil || !found {
		return false, err
	}
	if err := w.coordinator.stopRunner(ctx, w.session); err != nil {
		return false, err
	}
	saved, found, err := q.ReadLiquibaseSession(ctx, w.session.SessionID)
	if err != nil {
		return false, err
	}
	if !found || saved.RetiredAt != nil || !sameLiquibaseSessionIdentity(saved, w.session) {
		return false, queue.ErrCommonAttempt
	}
	w.session = saved
	dir, err := m.statefs.StateDir(m.stateStoreRoot, entry.ImageID, entry.StateID)
	if err != nil {
		return false, err
	}
	kind := snapshotKind(m.statefs)
	err = withEvictLock(ctx, m.stateStoreRoot, func() error {
		if _, found, err := m.loadManagedState(ctx, task.OutputStateID, p); err != nil {
			return err
		} else if !found {
			return fmt.Errorf("selected cache target disappeared before admission")
		}
		_, err := q.SelectLiquibaseCacheTarget(ctx, w.session, w.invocation, task.OutputStateID, dir, kind, m.normalTimestamp())
		return err
	})
	if err != nil {
		return false, err
	}
	if err := q.SaveLiquibaseSessionCacheDisposal(ctx, w.session, w.invocation, m.normalTimestamp()); err != nil {
		return false, err
	}
	// An independently committed outcome wins before cache-specific cleanup.
	// Let the normal worker consume its exact immutable failure authority rather
	// than partially disposing here and repeating physical effects in that route.
	reader, ok := q.(closedFinalizationJournal)
	if !ok {
		return false, queue.ErrLiquibaseFinalization
	}
	if _, selected, err := reader.LoadFinalization(ctx, w.session.JobID); err != nil {
		return false, err
	} else if selected {
		return false, queue.ErrLiquibaseFinalization
	}
	replacement, nextTask, err := m.normalCacheSuffixLaunch(ctx, q, p, w)
	if err != nil {
		return false, err
	}
	absence, err := m.disposeNormalLiquibaseSessionResources(ctx, q, runtime, w)
	if err != nil {
		return false, err
	}
	w.cacheDisposed = &absence
	// Obtain the exact fresh native observation before entering the shared gate.
	// The in-gate verifier below only compares this transient witness; it never
	// calls Docker, waits for another application lock or touches source bytes.
	if err := absence.VerifyReleasedLiquibaseSession(ctx, w.session, w.clone, w.rt.instance.ID); err != nil {
		return false, err
	}
	proof := normalCacheHandoffAbsence{session: w.session, clone: w.clone, database: w.rt.instance.ID}
	err = withEvictLock(ctx, m.stateStoreRoot, func() error {
		if _, found, err := m.loadManagedState(ctx, task.OutputStateID, p); err != nil {
			return err
		} else if !found {
			return fmt.Errorf("selected cache target unavailable at transfer")
		}
		return q.CommitLiquibaseSessionCacheSupersession(ctx, w.session, w.invocation, task.OutputStateID, replacement, dir, kind, proof, m.normalTimestamp())
	})
	if err != nil {
		return false, err
	}
	w.cacheTransferred = true
	w.cacheLaunch = replacement
	// An accepted cancellation may have cancelled the work context in the
	// COMMIT observer. Read durable outcome with bounded cleanup context so the
	// retired predecessor is not mistaken for an active session to stop again.
	observationCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
	defer cancel()
	_, selected, err := reader.LoadFinalization(observationCtx, w.session.JobID)
	if err != nil {
		return true, err
	} else if selected {
		return true, queue.ErrLiquibaseFinalization
	}
	if err := w.observeCacheCancellation(observationCtx, q); err != nil {
		return true, err
	}
	if w.cacheCancellation != nil {
		if err := m.appendEvent(w.session.JobID, Event{Type: "task", TaskID: task.TaskID, Status: StatusSucceeded, Ts: m.normalTimestamp()}); err != nil {
			return true, err
		}
		return true, context.Canceled
	}
	if replacement != nil {
		w.successor, err = m.materializeNormalLiquibaseSession(ctx, q, runtime, w.session.JobID, p, nextTask, *replacement, nil)
		if err != nil {
			return true, err
		}
	}
	return true, m.appendEvent(w.session.JobID, Event{Type: "task", TaskID: task.TaskID, Status: StatusSucceeded, Ts: m.normalTimestamp()})
}

// normalCacheSuffixLaunch binds the next task from the saved plan. It does not
// allocate a row or runtime: the atomic handoff is its only admission writer.
func (m *PrepareService) normalCacheSuffixLaunch(ctx context.Context, q normalLiquibaseJournal, p preparedRequest, w *normalLiquibaseWorking) (*queue.LiquibaseSessionLaunch, taskState, error) {
	tasks, err := q.ListTasks(ctx, w.session.JobID)
	if err != nil {
		return nil, taskState{}, err
	}
	var next *queue.TaskRecord
	for index := range tasks {
		task := &tasks[index]
		if task.Type == "state_execute" && task.Position > w.session.CursorPosition && (next == nil || task.Position < next.Position) {
			next = task
		}
	}
	if next == nil {
		return nil, taskState{}, nil
	}
	if next.Position != w.session.CursorPosition+1 || next.Status != "queued" {
		return nil, taskState{}, queue.ErrCommonAttempt
	}
	task := taskStatesFromRecords([]queue.TaskRecord{*next})[0]
	record, found, err := q.GetLiquibaseExecutionForJob(ctx, w.session.JobID)
	if err != nil {
		return nil, taskState{}, err
	}
	if !found {
		return nil, taskState{}, queue.ErrLiquibaseBinding
	}
	command, _ := json.Marshal(canonicalLiquibaseDeclarationArgs(p.normalizedArgs))
	binding, err := queue.ProjectLiquibaseStepBinding(record, string(command), task.TaskHash, task.ChangesetID, task.ChangesetAuthor, task.ChangesetPath, task.OutputStateID)
	if err != nil {
		return nil, taskState{}, err
	}
	if err := q.BindStep(ctx, w.session.JobID, task.TaskID, binding, m.normalTimestamp()); err != nil {
		return nil, taskState{}, err
	}
	id, err := randomHex(12)
	if err != nil {
		return nil, taskState{}, err
	}
	cloneID, err := randomHex(12)
	if err != nil {
		return nil, taskState{}, err
	}
	generation, err := q.NextCloneGeneration(ctx, w.session.JobID)
	if err != nil {
		return nil, taskState{}, err
	}
	protectedRef, err := p.liquibaseProjection.protectedRef(id)
	if err != nil {
		return nil, taskState{}, err
	}
	_, helperDigest := engineRuntime.LiquibaseStepCaptureHelper()
	clone := queue.ClonePlan{ID: cloneID, Generation: generation, SourceKind: "state", SourceStateID: task.Input.ID, PlannedRuntimeName: "sqlrs-db-" + cloneID, Ref: filepath.ToSlash(filepath.Join("jobs", w.session.JobID, "runtime_"+managedOperationRef(m.stateStoreRoot, w.session.JobID, task.Input.Kind, task.Input.ID)))}
	session := queue.LiquibaseSessionRecord{JobID: w.session.JobID, SessionID: id, CloneID: cloneID, SessionNo: w.session.SessionNo + 1, WorkerGeneration: w.session.WorkerGeneration, ExecutionFingerprint: w.session.ExecutionFingerprint, StartKind: "state", StartID: task.Input.ID, StartPosition: next.Position, PlannedRunnerName: "sqlrs-lb-session-" + id, RunnerConfigDigest: digestLiquibaseValues("lb-session-config-v1", p.liquibaseFingerprint, p.effectiveImageID(), cloneID, helperDigest, protectedRef, p.argsNormalized), CaptureHelperDigest: helperDigest, ProtectedConfigRef: protectedRef, CreatedAt: m.normalTimestamp()}
	return &queue.LiquibaseSessionLaunch{Session: session, Clone: clone, FirstTaskID: task.TaskID, ExecutionDigest: binding.Digest, HelperLeaseID: "session-helper-" + id}, task, nil
}

// normalCacheHandoffAbsence is available only in the continuously owned normal
// worker after exact native absence and local cleanup succeeded. It cannot be
// reconstructed on restart; restart must inspect the original resources anew.
type normalCacheHandoffAbsence struct {
	session  queue.LiquibaseSessionRecord
	clone    queue.ClonePlan
	database string
}

func (v normalCacheHandoffAbsence) VerifyReleasedLiquibaseSession(ctx context.Context, s queue.LiquibaseSessionRecord, clone queue.ClonePlan, database string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !sameLiquibaseSessionIdentity(s, v.session) || s.RunnerID != v.session.RunnerID || clone != v.clone || database != v.database {
		return queue.ErrCommonAttempt
	}
	return nil
}

type cacheCancellationJournal interface {
	LoadJobCancellation(context.Context, string) (queue.JobCancellation, bool, error)
	RetireCancelledCacheSuccessor(context.Context, queue.JobCancellation, queue.LiquibaseInvocationRecord, queue.ClonePlan, queue.LiquibaseSessionRecord, func(context.Context, queue.LiquibaseSessionRecord, queue.ClonePlan) error, string) error
}

// Keep the first observed request for exact comparison inside the retirement
// transaction. Context cancellation alone conveys no durable authority.
func (w *normalLiquibaseWorking) observeCacheCancellation(ctx context.Context, q normalLiquibaseJournal) error {
	journal, ok := q.(cacheCancellationJournal)
	if !ok {
		return queue.ErrLiquibaseFinalization
	}
	read, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
	defer cancel()
	request, found, err := journal.LoadJobCancellation(read, w.session.JobID)
	if err == nil && found {
		w.cacheCancellation = &request
	}
	return err
}

// BC2: after transfer the closed predecessor is historical. Only a proven
// unstarted successor can be retired here, under the persisted request.
func (m *PrepareService) finishTransferredCancellation(ctx context.Context, q normalLiquibaseJournal, runtime normalLiquibaseRuntime, w *normalLiquibaseWorking) error {
	if next := w.cacheLaunch; next != nil {
		journal, ok := q.(cacheCancellationJournal)
		if !ok {
			return queue.ErrLiquibaseFinalization
		}
		if w.cacheCancellation == nil {
			return queue.ErrLiquibaseFinalization
		}
		session := next.Session
		session.CursorPosition = session.StartPosition
		if err := journal.RetireCancelledCacheSuccessor(ctx, *w.cacheCancellation, w.invocation, next.Clone, session, m.verifyUnmaterializedSession(runtime), m.normalTimestamp()); err != nil {
			return err
		}
	}
	return m.finishNormalLiquibaseCancellationOutcome(ctx, q, w.session.JobID)
}
