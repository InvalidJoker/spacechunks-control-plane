package server

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/queue"
	jobsvc "github.com/spacechunks/control-plane/internal/service/job/job"
	"github.com/spacechunks/control-plane/internal/service/server/job"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
)

type CreateMinigameServerArgs struct {
	ProjectID string
	Name      string
	Labels    map[string]string
	Image     string
	ImageID   string
	// flavor
}

type DeleteMinigameServerArgs struct {
	// ProjectID is used to track the deletion as a job. If empty, no job is tracked.
	ProjectID string
	ID        string
}

type Service interface {
	CreateMinigameServer(ctx context.Context, args CreateMinigameServerArgs) (Minigame, jobsvc.Job, error)
	DeleteMinigameServer(ctx context.Context, args DeleteMinigameServerArgs) (Minigame, *jobsvc.Job, error)
	MinigameServerByID(ctx context.Context, id string) (Minigame, error)
}

type Backend struct {
	logger             *slog.Logger
	minigameServerRepo MinigameRepository
	clusterRepo        kube.ClusterRepository
	clusterSet         kube.ClusterSet
	namespace          string
	q                  *queue.RiverClient
	jobService         jobsvc.Service
}

func NewService(
	logger *slog.Logger,
	serverRepo MinigameRepository,
	clusterRepo kube.ClusterRepository,
	clusterSet kube.ClusterSet,
	namespace string,
	q *queue.RiverClient,
	jobService jobsvc.Service,
) *Backend {
	return &Backend{
		logger:             logger,
		minigameServerRepo: serverRepo,
		clusterRepo:        clusterRepo,
		clusterSet:         clusterSet,
		namespace:          namespace,
		q:                  q,
		jobService:         jobService,
	}
}

func (s Backend) CreateMinigameServer(ctx context.Context, args CreateMinigameServerArgs) (Minigame, jobsvc.Job, error) {
	cluster, err := s.clusterRepo.BestCluster(ctx)
	if err != nil {
		return Minigame{}, jobsvc.Job{}, fmt.Errorf("best cluster: %w", err)
	}

	serverID := uuid.NewV7().String()

	// has to exist before the river job does, because the worker updates its state.
	j, err := s.jobService.CreateJob(ctx, jobsvc.CreateJobArgs{
		ProjectID:  args.ProjectID,
		ResourceID: serverID,
	})
	if err != nil {
		return Minigame{}, jobsvc.Job{}, fmt.Errorf("create job: %w", err)
	}

	dbArgs := CreateMinigameServerDBArgs{
		ID:        serverID,
		Name:      args.Name,
		ClusterID: cluster.ID,
		Labels:    args.Labels,
		State:     ServerStateCreating,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ImageURL:  args.Image,
		ImageID:   args.ImageID,
	}

	server, err := s.minigameServerRepo.CreateMinigameServer(ctx, dbArgs, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "create_minigame_server_v1",
		},
		Args: job.CreateMinigameServer{
			ServerID: dbArgs.ID,
			JobID:    j.ID,
		},
		Fn: s.q.InsertJobTX,
	})
	if err != nil {
		s.failJob(ctx, j.ID, "server creation failed")
		return Minigame{}, jobsvc.Job{}, fmt.Errorf("create: %w", err)
	}

	return server, j, nil
}

func (s Backend) DeleteMinigameServer(ctx context.Context, args DeleteMinigameServerArgs) (Minigame, *jobsvc.Job, error) {
	var (
		j       *jobsvc.Job
		jobArgs = job.DeleteMinigameServer{
			ServerID: args.ID,
		}
	)

	if args.ProjectID != "" {
		// has to exist before the river job does, because the worker updates its state.
		created, err := s.jobService.CreateJob(ctx, jobsvc.CreateJobArgs{
			ProjectID:  args.ProjectID,
			ResourceID: args.ID,
		})
		if err != nil {
			return Minigame{}, nil, fmt.Errorf("create job: %w", err)
		}
		j = &created
		jobArgs.JobID = created.ID
	}

	serv, err := s.minigameServerRepo.UpdateMinigameServer(ctx, UpdateMinigameServerDBArgs{
		ID:        args.ID,
		State:     new(ServerStateDeleting),
		UpdatedAt: time.Now(),
	}, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "delete_minigame_server_v1",
		},
		Args: jobArgs,
		Fn:   s.q.InsertJobTX,
	})
	if err != nil {
		if j != nil {
			s.failJob(ctx, j.ID, "server deletion failed")
		}
		return Minigame{}, nil, err
	}

	return serv, j, nil
}

func (s Backend) MinigameServerByID(ctx context.Context, id string) (Minigame, error) {
	return s.minigameServerRepo.MinigameServerByID(ctx, id)
}

// failJob marks the job as failed if the operation it tracks could not be enqueued.
func (s Backend) failJob(ctx context.Context, jobID string, msg string) {
	// the request context might be the reason for the failure
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	if err := s.jobService.UpdateJob(ctx, jobsvc.UpdateJobArgs{
		ID:    jobID,
		State: jobsvc.JobStateFailed,
		Error: &jobsvc.JobError{
			Type:    "internal",
			Message: msg,
		},
	}); err != nil {
		s.logger.ErrorContext(ctx, "error updating job state", "job_id", jobID, "err", err)
	}
}
