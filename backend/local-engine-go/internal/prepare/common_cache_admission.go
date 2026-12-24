package prepare

import (
	"context"
	"fmt"

	"github.com/sqlrs/engine-local/internal/prepare/queue"
)

// admitCachedCommonTask turns an exact prediction into durable unfinished-job
// ownership before releasing the same descriptor used by deletion/eviction.
// No native work or application-lock acquisition belongs inside this callback.
// Requirements: issue171 delivery plan section 4A, A02/A04/CC09/DF02.
func (m *PrepareService) admitCachedCommonTask(ctx context.Context, jobID string, p preparedRequest, task taskState) *ErrorResponse {
	at := m.normalTimestamp()
	var problem *ErrorResponse
	err := withEvictLock(ctx, m.stateStoreRoot, func() error {
		if _, found, err := m.loadManagedState(ctx, task.OutputStateID, p); err != nil {
			return err
		} else if !found {
			return fmt.Errorf("cached source disappeared before admission")
		}
		job, found, err := m.queue.GetJob(ctx, jobID)
		if err != nil {
			return err
		}
		// The current common GetJob projection predates Purpose and returns an
		// empty field. The installed catalog permits cache_explain only for LB,
		// so an exact psql row is necessarily ordinary prepare, not explanation.
		if !found || job.Status != StatusRunning || job.PrepareKind != "psql" || (job.Purpose != "" && job.Purpose != "prepare") || job.PlanOnly || job.LineageRef != p.managed.LineageRef || job.IdentityDigest != p.managed.IdentityDigest {
			return fmt.Errorf("cached source admission has no exact unfinished owner")
		}
		tasks, err := m.queue.ListTasks(ctx, jobID)
		if err != nil {
			return err
		}
		for _, saved := range tasks {
			if saved.TaskID != task.TaskID {
				continue
			}
			if saved.Type != "state_execute" || (saved.Status != StatusQueued && saved.Status != StatusRunning) ||
				valueOrEmpty(saved.OutputStateID) != task.OutputStateID || valueOrEmpty(saved.TaskHash) != task.TaskHash || task.Input == nil ||
				valueOrEmpty(saved.InputKind) != task.Input.Kind || valueOrEmpty(saved.InputID) != task.Input.ID {
				return fmt.Errorf("cached source admission has a changed task")
			}
			cached := true
			if err := m.queue.UpdateTask(ctx, jobID, task.TaskID, queue.TaskUpdate{Status: strPtr(StatusSucceeded), FinishedAt: &at, Cached: &cached}); err != nil {
				problem = errorResponse("internal_error", "cannot update task status", err.Error())
				return err
			}
			return nil
		}
		return fmt.Errorf("cached source admission task is missing")
	})
	if err != nil {
		if problem != nil {
			return problem
		}
		return errorResponse("internal_error", "cannot check state cache", err.Error())
	}
	// Events follow the committed pin and run outside the descriptor. Failure
	// does not erase the task's already committed ownership.
	m.logTask(jobID, task.TaskID, "status=%s", StatusSucceeded)
	if err := m.appendEvent(jobID, Event{Type: "task", TaskID: task.TaskID, Status: StatusSucceeded, Ts: at}); err != nil {
		return errorResponse("internal_error", "cannot update task status", err.Error())
	}
	return nil
}

// commonTaskCompletionCommitted lets the coordinator observe an executor's
// actual cached completion without a transient synthetic receipt or a duplicate
// task/event write. A cold execution still owns a running task here. #171 §4A.
func (m *PrepareService) commonTaskCompletionCommitted(ctx context.Context, jobID, taskID, output string) (bool, error) {
	tasks, err := m.queue.ListTasks(ctx, jobID)
	if err != nil {
		return false, err
	}
	for _, saved := range tasks {
		if saved.TaskID != taskID {
			continue
		}
		if saved.Type != "state_execute" || valueOrEmpty(saved.OutputStateID) != output {
			return false, fmt.Errorf("completed common task has changed provenance")
		}
		if saved.Status == StatusSucceeded {
			if valueOrEmpty(saved.FinishedAt) == "" {
				return false, fmt.Errorf("completed common task has no original finish time")
			}
			return true, nil
		}
		if saved.Status != StatusRunning {
			return false, fmt.Errorf("completed common task has no live execution owner")
		}
		return false, nil
	}
	return false, fmt.Errorf("completed common task is missing")
}
