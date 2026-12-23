package job

import (
	"context"
	"fmt"
	"time"
	"uuid"
)

type CreateJobArgs struct {
	ProjectID  string
	ResourceID string
}

type UpdateJobArgs struct {
	ID    string
	State JobState
	// Error should only be set if State is JobStateFailed.
	Error *JobError
}

type Service interface {
	CreateJob(ctx context.Context, args CreateJobArgs) (Job, error)
	JobByID(ctx context.Context, projectID string, id string) (Job, error)
	UpdateJob(ctx context.Context, args UpdateJobArgs) error
}

type Backend struct {
	repo Repository
}

func NewService(repo Repository) *Backend {
	return &Backend{
		repo: repo,
	}
}

func (b Backend) CreateJob(ctx context.Context, args CreateJobArgs) (Job, error) {
	now := time.Now()
	j := Job{
		ID:         uuid.NewV7().String(),
		ProjectID:  args.ProjectID,
		ResourceID: args.ResourceID,
		State:      JobStatePending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := b.repo.CreateJob(ctx, j); err != nil {
		return Job{}, fmt.Errorf("create: %w", err)
	}

	return j, nil
}

func (b Backend) JobByID(ctx context.Context, projectID string, id string) (Job, error) {
	return b.repo.JobByID(ctx, projectID, id)
}

func (b Backend) UpdateJob(ctx context.Context, args UpdateJobArgs) error {
	return b.repo.UpdateJob(ctx, UpdateJobDBArgs{
		ID:        args.ID,
		State:     args.State,
		Error:     args.Error,
		UpdatedAt: time.Now(),
	})
}
