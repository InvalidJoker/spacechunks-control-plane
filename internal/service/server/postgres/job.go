package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/spacechunks/control-plane/internal/service/server/postgres/query"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func (db DB) JobByID(ctx context.Context, projectID string, id string) (server.Job, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return server.Job{}, fmt.Errorf("queries: %w", err)
	}
	defer release()

	row, err := q.JobByID(ctx, query.JobByIDParams{
		ID:        id,
		ProjectID: projectID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return server.Job{}, server.ErrJobNotFound
		}
		return server.Job{}, fmt.Errorf("get: %w", err)
	}

	return toDomainJob(row)
}

func (db DB) UpdateJob(ctx context.Context, args server.UpdateJobDBArgs) error {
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
		return server.ErrJobNotFound
	}

	return nil
}

func createJob(ctx context.Context, q *query.Queries, j server.Job) error {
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
		return fmt.Errorf("create job: %w", err)
	}

	return nil
}

func toDomainJob(row query.Job) (server.Job, error) {
	ret := server.Job{
		ID:         row.ID,
		ProjectID:  row.ProjectID,
		ResourceID: row.ResourceID,
		State:      server.JobState(strings.ToLower(string(row.State))),
		CreatedAt:  row.CreatedAt.UTC(),
		UpdatedAt:  row.UpdatedAt.UTC(),
	}

	if row.Error != nil {
		ret.Error = &server.JobError{}
		if err := json.Unmarshal(row.Error, ret.Error); err != nil {
			return server.Job{}, fmt.Errorf("unmarshal error: %w", err)
		}
	}

	return ret, nil
}

func marshalJobError(jobErr *server.JobError) ([]byte, error) {
	if jobErr == nil {
		return nil, nil
	}

	raw, err := json.Marshal(jobErr)
	if err != nil {
		return nil, fmt.Errorf("marshal job error: %w", err)
	}

	return raw, nil
}
