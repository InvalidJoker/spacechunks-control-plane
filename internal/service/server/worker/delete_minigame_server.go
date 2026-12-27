package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	jobsvc "github.com/spacechunks/control-plane/internal/service/job/job"
	"github.com/spacechunks/control-plane/internal/service/server/job"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

type DeleteMinigameServerWorker struct {
	river.WorkerDefaults[job.DeleteMinigameServer]
	logger              *slog.Logger
	serverRepo          server.MinigameRepository
	jobService          jobsvc.Service
	clusterSet          kube.ClusterSet
	namespace           string
	imagePullSecretName string
}

func NewDeleteMinigameServerWorker(
	logger *slog.Logger,
	serverRepo server.MinigameRepository,
	jobService jobsvc.Service,
	clusterSet kube.ClusterSet,
	namespace string,
	imagePullSecretName string,
) *DeleteMinigameServerWorker {
	return &DeleteMinigameServerWorker{
		logger:              logger,
		serverRepo:          serverRepo,
		jobService:          jobService,
		clusterSet:          clusterSet,
		namespace:           namespace,
		imagePullSecretName: imagePullSecretName,
	}
}

func (w DeleteMinigameServerWorker) Work(ctx context.Context, riverJob *river.Job[job.DeleteMinigameServer]) error {
	tracker := jobTracker{logger: w.logger, jobService: w.jobService}
	tracker.start(ctx, riverJob.Args.JobID)

	err := w.doWork(ctx, riverJob)
	tracker.finish(ctx, riverJob.Args.JobID, riverJob.Attempt, riverJob.MaxAttempts, err, "server deletion failed")

	if err != nil && riverJob.Attempt >= riverJob.MaxAttempts {
		update := server.UpdateMinigameServerDBArgs{
			ID:        riverJob.Args.ServerID,
			State:     new(server.ServerStateError),
			UpdatedAt: time.Now(),
		}

		if _, err := w.serverRepo.UpdateMinigameServer(ctx, update, nil); err != nil {
			w.logger.ErrorContext(
				ctx,
				"error updating server state",
				"server_id", riverJob.Args.ServerID,
				"err", err,
			)
		}
		return err
	}
	return err
}

func (w DeleteMinigameServerWorker) doWork(ctx context.Context, riverJob *river.Job[job.DeleteMinigameServer]) error {
	serv, err := w.serverRepo.MinigameServerByID(ctx, riverJob.Args.ServerID)
	if err != nil {
		if errors.Is(err, server.ErrServerNotFound) {
			return river.JobCancel(server.ErrServerNotFound)
		}
		return fmt.Errorf("server by id: %w", err)
	}

	w.logger.InfoContext(ctx, "deleting minigame server", "server_id", serv.ID)

	var (
		labels = map[string]string{
			"server.chunks.cloud/minigame-server-id": serv.ID,
		}
	)

	clientset, ok := w.clusterSet[serv.Cluster.Name]
	if !ok {
		return fmt.Errorf("cluster %s not found in cluster set", serv.Cluster.Name)
	}

	kubeSvc := kube.NewClient(clientset, w.namespace, w.imagePullSecretName)

	if err := kubeSvc.DeleteJob(ctx, labels); err != nil {
		return fmt.Errorf("delete job: %w", err)
	}

	if err := kubeSvc.DeleteNodePortService(ctx, labels); err != nil {
		return fmt.Errorf("delete node port: %w", err)
	}

	if _, err := w.serverRepo.DeleteMinigameServer(ctx, serv.ID); err != nil {
		return fmt.Errorf("delete server: %w", err)
	}

	return nil
}
