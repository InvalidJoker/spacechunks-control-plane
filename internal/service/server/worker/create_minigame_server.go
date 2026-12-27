package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/eventually"
	jobsvc "github.com/spacechunks/control-plane/internal/service/job/job"
	"github.com/spacechunks/control-plane/internal/service/server/job"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	corev1 "k8s.io/api/core/v1"
)

type CreateMinigameServerWorker struct {
	river.WorkerDefaults[job.CreateMinigameServer]
	logger                       *slog.Logger
	serverRepo                   server.MinigameRepository
	jobService                   jobsvc.Service
	logTailTimeout               time.Duration
	podPollTimeout               time.Duration
	clusterSet                   kube.ClusterSet
	namespace                    string
	imagePullSecretName          string
	serverMonServiceAccountName  string
	serverMonPlayerCheckInterval time.Duration
	serverMonImage               string
}

func NewCreateMinigameServerWorker(
	logger *slog.Logger,
	serverRepo server.MinigameRepository,
	jobService jobsvc.Service,
	logTailTimeout time.Duration,
	podPollTimeout time.Duration,
	clusterSet kube.ClusterSet,
	namespace string,
	imagePullSecretName string,
	serverMonServiceAccountName string,
	serverMonPlayerCheckInterval time.Duration,
	serverMonImage string,
) *CreateMinigameServerWorker {
	return &CreateMinigameServerWorker{
		logger:                       logger,
		serverRepo:                   serverRepo,
		jobService:                   jobService,
		logTailTimeout:               logTailTimeout,
		podPollTimeout:               podPollTimeout,
		clusterSet:                   clusterSet,
		namespace:                    namespace,
		imagePullSecretName:          imagePullSecretName,
		serverMonServiceAccountName:  serverMonServiceAccountName,
		serverMonPlayerCheckInterval: serverMonPlayerCheckInterval,
		serverMonImage:               serverMonImage,
	}
}

func (w CreateMinigameServerWorker) Work(ctx context.Context, riverJob *river.Job[job.CreateMinigameServer]) error {
	tracker := jobTracker{logger: w.logger, jobService: w.jobService}
	tracker.start(ctx, riverJob.Args.JobID)

	err := w.doWork(ctx, riverJob)
	tracker.finish(ctx, riverJob.Args.JobID, riverJob.Attempt, riverJob.MaxAttempts, err, "server creation failed")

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

func (w CreateMinigameServerWorker) doWork(ctx context.Context, riverJob *river.Job[job.CreateMinigameServer]) error {
	serv, err := w.serverRepo.MinigameServerByID(ctx, riverJob.Args.ServerID)
	if err != nil {
		if errors.Is(err, server.ErrServerNotFound) {
			return river.JobCancel(server.ErrServerNotFound)
		}
		return fmt.Errorf("server by id: %w", err)
	}

	w.logger.InfoContext(ctx, "creating minigame server", "server_id", serv.ID)

	var (
		labels = map[string]string{
			"server.chunks.cloud/minigame-server-id": serv.ID,
		}
		jobArgs = riverJob.Args
	)

	clientset, ok := w.clusterSet[serv.Cluster.Name]
	if !ok {
		return fmt.Errorf("cluster %s not found in cluster set", serv.Cluster.Name)
	}

	kubeSvc := kube.NewClient(clientset, w.namespace, w.imagePullSecretName)

	createJobArgs := kube.CreateJobArgs{
		Name:               serv.Name,
		Image:              serv.ImageURL,
		Labels:             labels,
		ServiceAccountName: w.serverMonServiceAccountName,
		// FIXME: at some point these should be dynamically retrieved.
		MCMgmtToken:                  "Q7fL9x2aVbW4nK8tYp3ZcR6mH1sJd5uE0qTgA8wB",
		MCMgmtEndpoint:               "ws://localhost:26656",
		ServerMonPlayerCheckInterval: w.serverMonPlayerCheckInterval,
		ServerMonImage:               w.serverMonImage,
	}

	if err := kubeSvc.CreateJob(ctx, createJobArgs); err != nil {
		return fmt.Errorf("create job: %w", err)
	}

	svc, err := kubeSvc.CreateNodePortService(ctx, serv.ID, labels, 25565, map[string]string{
		"server.chunks.cloud/minigame-server-id": serv.ID,
	})
	if err != nil {
		return fmt.Errorf("create node port: %w", err)
	}

	var pod corev1.Pod
	err = eventually.Run(ctx, w.podPollTimeout, 200*time.Millisecond, func(eCtx context.Context) error {
		pods, err := kubeSvc.PodByLabels(eCtx, map[string]string{
			"server.chunks.cloud/minigame-server-id": jobArgs.ServerID,
		})
		if err != nil {
			return fmt.Errorf("get pods: %w", err)
		}

		if len(pods.Items) == 0 {
			return fmt.Errorf("no pod found")
		}

		pod = pods.Items[0]

		// container statuses are not instantly available,
		// so backoff until they are.
		if len(pod.Status.ContainerStatuses) == 0 {
			return fmt.Errorf("no container statuses")
		}

		for _, cs := range pod.Status.ContainerStatuses {
			if cs.Ready {
				continue
			}
			w.logger.DebugContext(
				ctx,
				"container not ready",
				"pod_name", pod.Name,
				"container_name", cs.Name,
			)
			return fmt.Errorf("container not %s ready", cs.Name)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("eventually: %w", err)
	}

	if pod.Status.Phase == corev1.PodFailed {
		w.logger.ErrorContext(
			ctx,
			"canceling job, because pod is in failed state",
			"server_id", serv.ID,
			"pod_name", pod.Name,
		)
		if _, err := w.serverRepo.UpdateMinigameServer(ctx, server.UpdateMinigameServerDBArgs{
			ID:        serv.ID,
			State:     new(server.ServerStateError),
			UpdatedAt: time.Now(),
		}, nil); err != nil {
			return fmt.Errorf("update state: %w", err)
		}

		return river.JobCancel(fmt.Errorf("pod in failed state"))
	}

	w.logger.InfoContext(
		ctx,
		"pod found for minigame server",
		"pod_name", pod.Name,
		"namespace", pod.Namespace,
		"server_id", serv.ID,
		"cluster_name", serv.Cluster.Name,
	)

	err = eventually.Run(ctx, w.logTailTimeout, 200*time.Millisecond, func(eCtx context.Context) error {
		stream, err := kubeSvc.TailLogs(eCtx, pod.Name, "mc")
		if err != nil {
			return fmt.Errorf("tail logs: %w", err)
		}

		defer stream.Close()
		paperServerReadyRegex := regexp.MustCompile(`Done \(\d+\.\d+s\)! For help, type "help"`)

		r := server.NewLogWatcher(stream, paperServerReadyRegex)

		if err := r.Run(eCtx); err != nil {
			return fmt.Errorf("log watcher: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("watch logs: %w", err)
	}

	w.logger.InfoContext(ctx, "minigame server ready", "server_id", serv.ID)

	if _, err := w.serverRepo.UpdateMinigameServer(ctx, server.UpdateMinigameServerDBArgs{
		ID:        serv.ID,
		State:     new(server.ServerStateRunning),
		UpdatedAt: time.Now(),
		Network: &server.Network{
			Port: uint16(svc.Spec.Ports[0].NodePort),
			Addr: serv.Cluster.DataPlaneAddr,
		},
	}, nil); err != nil {
		return fmt.Errorf("update state: %w", err)
	}

	return nil
}
