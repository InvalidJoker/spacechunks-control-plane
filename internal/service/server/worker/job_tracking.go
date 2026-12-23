package worker

import (
	"context"
	"errors"
	"log/slog"

	"github.com/riverqueue/river/rivertype"
	"github.com/spacechunks/control-plane/internal/service/job/job"
)

// jobTracker keeps the user facing job in sync with the river job processing it.
type jobTracker struct {
	logger     *slog.Logger
	jobService job.Service
}

// Errors are only logged, so a tracking failure doesn't block the actual work.
func (t jobTracker) start(ctx context.Context, jobID string) {
	t.update(ctx, jobID, job.JobStateRunning, nil)
}

// Does nothing if the river job will be retried.
func (t jobTracker) finish(ctx context.Context, jobID string, attempt int, maxAttempts int, workErr error, failMsg string) {
	if workErr == nil {
		t.update(ctx, jobID, job.JobStateCompleted, nil)
		return
	}

	canceled := errors.Is(workErr, &rivertype.JobCancelError{})
	if !canceled && attempt < maxAttempts {
		return
	}

	t.update(ctx, jobID, job.JobStateFailed, &job.JobError{
		Type:    "internal",
		Message: failMsg,
	})
}

func (t jobTracker) update(ctx context.Context, jobID string, state job.JobState, jobErr *job.JobError) {
	if jobID == "" {
		return
	}

	if err := t.jobService.UpdateJob(ctx, job.UpdateJobArgs{
		ID:    jobID,
		State: state,
		Error: jobErr,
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
