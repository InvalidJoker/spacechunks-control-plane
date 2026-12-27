package server_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/job/job"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/stretchr/testify/require"
)

var errRepo = errors.New("repo failed")

type failingServerRepo struct {
	server.MinigameRepository
}

func (failingServerRepo) CreateMinigameServer(
	context.Context,
	server.CreateMinigameServerDBArgs,
	*queue.JobInsertConfig,
) (server.Minigame, error) {
	return server.Minigame{}, errRepo
}

func (failingServerRepo) UpdateMinigameServer(
	context.Context,
	server.UpdateMinigameServerDBArgs,
	*queue.JobInsertConfig,
) (server.Minigame, error) {
	return server.Minigame{}, errRepo
}

type clusterRepo struct {
	kube.ClusterRepository
}

func (clusterRepo) BestCluster(context.Context) (kube.Cluster, error) {
	return kube.Cluster{}, nil
}

type jobRecorder struct {
	job.Service
	updates []job.UpdateJobArgs
}

func (r *jobRecorder) CreateJob(_ context.Context, args job.CreateJobArgs) (job.Job, error) {
	return job.Job{ID: "job-id", ProjectID: args.ProjectID, ResourceID: args.ResourceID}, nil
}

func (r *jobRecorder) UpdateJob(ctx context.Context, args job.UpdateJobArgs) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.updates = append(r.updates, args)
	return nil
}

func TestJobFailsIfOperationCannotBeEnqueued(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context, svc server.Service) error
	}{
		{
			name: "create",
			call: func(ctx context.Context, svc server.Service) error {
				_, _, err := svc.CreateMinigameServer(ctx, server.CreateMinigameServerArgs{ProjectID: "project"})
				return err
			},
		},
		{
			name: "delete",
			call: func(ctx context.Context, svc server.Service) error {
				_, _, err := svc.DeleteMinigameServer(ctx, server.DeleteMinigameServerArgs{ProjectID: "project", ID: "id"})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				jobs   = &jobRecorder{}
				logger = slog.New(slog.NewTextHandler(io.Discard, nil))
				svc    = server.NewService(logger, failingServerRepo{}, clusterRepo{}, nil, "", &queue.RiverClient{}, jobs)
			)

			// the job has to be marked as failed, even if the request is already canceled
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			require.ErrorIs(t, tt.call(ctx, svc), errRepo)
			require.Len(t, jobs.updates, 1)
			require.Equal(t, "job-id", jobs.updates[0].ID)
			require.Equal(t, job.JobStateFailed, jobs.updates[0].State)
			require.NotNil(t, jobs.updates[0].Error)
		})
	}
}
