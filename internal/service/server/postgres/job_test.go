package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/spacechunks/control-plane/internal/service/server/test"
	"github.com/spacechunks/control-plane/internal/service/server/test/fixture"
	"github.com/stretchr/testify/require"
)

func TestCreateServerCreatesJob(t *testing.T) {
	t.Parallel()

	var (
		ctx  = context.Background()
		pg   = runDB(t)
		serv = fixture.Server()
		job  = fixture.Job()
	)

	test.InsertClusters(t, fixture.Cluster())

	_, err := pg.CreateServer(ctx, createServerArgs(serv, &job), nil)
	require.NoError(t, err)

	actual, err := pg.JobByID(ctx, job.ProjectID, job.ID)
	require.NoError(t, err)

	if d := cmp.Diff(job, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestCreateServerRollsBackJob(t *testing.T) {
	t.Parallel()

	var (
		ctx  = context.Background()
		pg   = runDB(t)
		serv = fixture.Server()
		job  = fixture.Job()
	)

	test.InsertClusters(t, fixture.Cluster())

	jobCfg := queue.JobInsertConfig{
		Fn: func(context.Context, pgx.Tx, river.JobArgs, *river.InsertOpts) (*rivertype.JobInsertResult, error) {
			return nil, errors.New("insert failed")
		},
	}

	_, err := pg.CreateServer(ctx, createServerArgs(serv, &job), &jobCfg)
	require.Error(t, err)

	_, err = pg.JobByID(ctx, job.ProjectID, job.ID)
	require.ErrorIs(t, err, server.ErrJobNotFound)
}

func TestJobByIDWrongProject(t *testing.T) {
	t.Parallel()

	var (
		ctx  = context.Background()
		pg   = runDB(t)
		serv = fixture.Server()
		job  = fixture.Job()
	)

	test.InsertClusters(t, fixture.Cluster())

	_, err := pg.CreateServer(ctx, createServerArgs(serv, &job), nil)
	require.NoError(t, err)

	_, err = pg.JobByID(ctx, "019ad0c4-0000-7000-8000-000000000000", job.ID)
	require.ErrorIs(t, err, server.ErrJobNotFound)
}

func TestUpdateJob(t *testing.T) {
	t.Parallel()

	var (
		ctx  = context.Background()
		pg   = runDB(t)
		serv = fixture.Server()
		job  = fixture.Job()
	)

	test.InsertClusters(t, fixture.Cluster())

	_, err := pg.CreateServer(ctx, createServerArgs(serv, &job), nil)
	require.NoError(t, err)

	expected := fixture.Job(func(j *server.Job) {
		j.State = server.JobStateFailed
		j.Error = &server.JobError{Type: "internal", Message: "boom"}
		j.UpdatedAt = time.Date(2025, 2, 24, 8, 0, 0, 0, time.UTC)
	})

	err = pg.UpdateJob(ctx, server.UpdateJobDBArgs{
		ID:        job.ID,
		State:     expected.State,
		Error:     expected.Error,
		UpdatedAt: expected.UpdatedAt,
	})
	require.NoError(t, err)

	actual, err := pg.JobByID(ctx, job.ProjectID, job.ID)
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

	err := pg.UpdateJob(ctx, server.UpdateJobDBArgs{
		ID:        fixture.Job().ID,
		State:     server.JobStateRunning,
		UpdatedAt: time.Now(),
	})
	require.ErrorIs(t, err, server.ErrJobNotFound)
}

func createServerArgs(s server.Server, j *server.Job) server.CreateServerDBArgs {
	return server.CreateServerDBArgs{
		ID:        s.ID,
		Name:      s.Name,
		Type:      s.Type,
		State:     s.State,
		Labels:    s.Labels,
		ClusterID: s.Cluster.ID,
		ImageURL:  s.ImageURL,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
		Job:       j,
	}
}
