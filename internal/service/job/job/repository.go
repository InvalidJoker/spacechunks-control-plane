package job

import (
	"context"
	"time"
)

type UpdateJobDBArgs struct {
	ID        string
	State     JobState
	Error     *JobError
	UpdatedAt time.Time
}

type Repository interface {
	CreateJob(ctx context.Context, j Job) error
	JobByID(ctx context.Context, projectID string, id string) (Job, error)
	UpdateJob(ctx context.Context, args UpdateJobDBArgs) error
}
