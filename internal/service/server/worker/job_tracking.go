package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

// jobTracker keeps the user facing job in sync with the river job processing it.
type jobTracker struct {
	logger     *slog.Logger
	serverRepo server.Repository
}

// Errors are only logged, so a tracking failure doesn't block the actual work.
func (t jobTracker) start(ctx context.Context, jobID string) {
	t.update(ctx, jobID, server.JobStateRunning, nil)
}

// Does nothing if the river job will be retried.
func (t jobTracker) finish(ctx context.Context, jobID string, attempt int, maxAttempts int, workErr error, failMsg string) {
	if workErr == nil {
		t.update(ctx, jobID, server.JobStateCompleted, nil)
		return
	}

	canceled := errors.Is(workErr, &rivertype.JobCancelError{})
	if !canceled && attempt < maxAttempts {
		return
	}

	t.update(ctx, jobID, server.JobStateFailed, &server.JobError{
		Type:    "internal",
		Message: failMsg,
	})
}

func (t jobTracker) update(ctx context.Context, jobID string, state server.JobState, jobErr *server.JobError) {
	if jobID == "" {
		return
	}

	if err := t.serverRepo.UpdateJob(ctx, server.UpdateJobDBArgs{
		ID:        jobID,
		State:     state,
		Error:     jobErr,
		UpdatedAt: time.Now(),
	}); err != nil {
		t.logger.ErrorContext(
			ctx,
			"error updating job state",
			"job_id", jobID,
			"state", state,
			"err", err,
		)
	}
}
