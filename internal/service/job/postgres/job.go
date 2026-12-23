package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/spacechunks/control-plane/internal/service/job/job"
	"github.com/spacechunks/control-plane/internal/service/job/postgres/query"
)

func (db DB) JobByID(ctx context.Context, projectID string, id string) (job.Job, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return job.Job{}, fmt.Errorf("queries: %w", err)
	}
	defer release()

	row, err := q.JobByID(ctx, query.JobByIDParams{
		ID:        id,
		ProjectID: projectID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return job.Job{}, job.ErrJobNotFound
		}
		return job.Job{}, fmt.Errorf("get: %w", err)
	}

	return toDomainJob(row)
}

func (db DB) UpdateJob(ctx context.Context, args job.UpdateJobDBArgs) error {
	release, q, err := db.queries(ctx)
	if err != nil {
		return fmt.Errorf("queries: %w", err)
	}
	defer release()

	jobErr, err := marshalJobError(args.Error)
	if err != nil {
		return err
	}

	n, err := q.UpdateJob(ctx, query.UpdateJobParams{
		ID:        args.ID,
		State:     query.JobState(strings.ToUpper(args.State.String())),
		Error:     jobErr,
		UpdatedAt: args.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}

	if n == 0 {
		return job.ErrJobNotFound
	}

	return nil
}

func (db DB) CreateJob(ctx context.Context, j job.Job) error {
	release, q, err := db.queries(ctx)
	if err != nil {
		return fmt.Errorf("queries: %w", err)
	}
	defer release()

	jobErr, err := marshalJobError(j.Error)
	if err != nil {
		return err
	}

	if err := q.CreateJob(ctx, query.CreateJobParams{
		ID:         j.ID,
		ProjectID:  j.ProjectID,
		ResourceID: j.ResourceID,
		State:      query.JobState(strings.ToUpper(j.State.String())),
		Error:      jobErr,
		CreatedAt:  j.CreatedAt,
		UpdatedAt:  j.UpdatedAt,
	}); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

func toDomainJob(row query.Job) (job.Job, error) {
	ret := job.Job{
		ID:         row.ID,
		ProjectID:  row.ProjectID,
		ResourceID: row.ResourceID,
		State:      job.JobState(strings.ToLower(string(row.State))),
		CreatedAt:  row.CreatedAt.UTC(),
		UpdatedAt:  row.UpdatedAt.UTC(),
	}

	if row.Error != nil {
		ret.Error = &job.JobError{}
		if err := json.Unmarshal(row.Error, ret.Error); err != nil {
			return job.Job{}, fmt.Errorf("unmarshal error: %w", err)
		}
	}

	return ret, nil
}

func marshalJobError(jobErr *job.JobError) ([]byte, error) {
	if jobErr == nil {
		return nil, nil
	}

	raw, err := json.Marshal(jobErr)
	if err != nil {
		return nil, fmt.Errorf("marshal job error: %w", err)
	}

	return raw, nil
}
