package prepare

import (
	"context"
	"errors"

	"github.com/sqlrs/engine-local/internal/prepare/planningcodec"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// ErrPlanningCaptureUnavailable never includes raw updateSQL or diagnostic
// bytes. The caller decides whether a safe retry or recovery pause is allowed.
var ErrPlanningCaptureUnavailable = errors.New("complete Liquibase planning output is unavailable")

type planningCaptureReader interface {
	ReadCompleteLiquibaseOutput(context.Context, string, string, string, engineRuntime.CaptureIdentity, int64) (engineRuntime.CompleteCapture, error)
}

type planningCaptureJournal interface {
	LoadPlanningResult(context.Context, string) (queue.PlanningResult, bool, error)
	ReadAttemptObservation(context.Context, queue.BoundAttempt) (queue.AttemptObservation, error)
	ReadPlanningOutputEvidence(context.Context, queue.AttemptRecord, int, string) (int64, error)
	RecordVerifiedPlanningCapture(context.Context, queue.AttemptRecord, int, queue.PlanningCaptureProof, string) (int64, error)
	SavePlanningResult(context.Context, string, int, string, []planningcodec.Changeset, string) (string, error)
	CompletePlanning(context.Context, queue.AttemptRecord, int, int64, int64, int64, string) error
}
