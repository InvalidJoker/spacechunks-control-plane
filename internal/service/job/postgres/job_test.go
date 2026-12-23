package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/spacechunks/control-plane/internal/service/job/job"
	"github.com/spacechunks/control-plane/internal/service/job/test/fixture"
	"github.com/stretchr/testify/require"
)

func TestCreateJob(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
		j   = fixture.Job()
	)

	err := pg.CreateJob(ctx, j)
	require.NoError(t, err)

	actual, err := pg.JobByID(ctx, j.ProjectID, j.ID)
	require.NoError(t, err)

	if d := cmp.Diff(j, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestJobByIDWrongProject(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
		j   = fixture.Job()
	)

	err := pg.CreateJob(ctx, j)
	require.NoError(t, err)

	_, err = pg.JobByID(ctx, "019ad0c4-0000-7000-8000-000000000000", j.ID)
	require.ErrorIs(t, err, job.ErrJobNotFound)
}

func TestUpdateJob(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
		j   = fixture.Job()
	)

	err := pg.CreateJob(ctx, j)
	require.NoError(t, err)

	expected := fixture.Job(func(j *job.Job) {
		j.State = job.JobStateFailed
		j.Error = &job.JobError{Type: "internal", Message: "boom"}
		j.UpdatedAt = time.Date(2025, 2, 24, 8, 0, 0, 0, time.UTC)
	})

	err = pg.UpdateJob(ctx, job.UpdateJobDBArgs{
		ID:        j.ID,
		State:     expected.State,
		Error:     expected.Error,
		UpdatedAt: expected.UpdatedAt,
	})
	require.NoError(t, err)

	actual, err := pg.JobByID(ctx, j.ProjectID, j.ID)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestUpdateJobNotFound(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
	)

	err := pg.UpdateJob(ctx, job.UpdateJobDBArgs{
		ID:        fixture.Job().ID,
		State:     job.JobStateRunning,
		UpdatedAt: time.Now(),
	})
	require.ErrorIs(t, err, job.ErrJobNotFound)
}
