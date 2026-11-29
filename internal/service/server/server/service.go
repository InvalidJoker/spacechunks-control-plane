package server

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/job"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
)

type CreateMinigameServerArgs struct {
	ProjectID string
	Name      string
	Labels    map[string]string
	Image     string
	// flavor
	// image
}

type DeleteMinigameServerArgs struct {
	// ProjectID is used to track the deletion as a job. If empty, no job is tracked.
	ProjectID string
	ID        string
}

type Service interface {
	CreateMinigameServer(ctx context.Context, args CreateMinigameServerArgs) (Server, Job, error)
	DeleteMinigameServer(ctx context.Context, args DeleteMinigameServerArgs) (Server, *Job, error)
	ServerByID(ctx context.Context, id string) (Server, error)
	JobByID(ctx context.Context, projectID string, id string) (Job, error)
}

type Backend struct {
	logger      *slog.Logger
	serverRepo  Repository
	clusterRepo kube.ClusterRepository
	clusterSet  kube.ClusterSet
	namespace   string
	q           *queue.RiverClient
}

func NewService(
	logger *slog.Logger,
	serverRepo Repository,
	clusterRepo kube.ClusterRepository,
	clusterSet kube.ClusterSet,
	namespace string,
	q *queue.RiverClient,
) *Backend {
	return &Backend{
		logger:      logger,
		serverRepo:  serverRepo,
		clusterRepo: clusterRepo,
		clusterSet:  clusterSet,
		namespace:   namespace,
		q:           q,
	}
}

func (s Backend) CreateMinigameServer(ctx context.Context, args CreateMinigameServerArgs) (Server, Job, error) {
	cluster, err := s.clusterRepo.BestCluster(ctx)
	if err != nil {
		return Server{}, Job{}, fmt.Errorf("best cluster: %w", err)
	}

	var (
		serverID = uuid.NewV7().String()
		j        = newJob(args.ProjectID, serverID)
	)

	dbArgs := CreateServerDBArgs{
		ID:        serverID,
		Name:      args.Name,
		ClusterID: cluster.ID,
		Labels:    args.Labels,
		Type:      ServerTypeMinigame,
		State:     ServerStateCreating,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ImageURL:  args.Image,
		Job:       &j,
	}

	server, err := s.serverRepo.CreateServer(ctx, dbArgs, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "minigame_server_v1",
		},
		Args: job.CreateMinigameServer{
			ServerID: dbArgs.ID,
			JobID:    j.ID,
		},
		Fn: s.q.InsertJobTX,
	})
	if err != nil {
		return Server{}, Job{}, fmt.Errorf("create: %w", err)
	}

	return server, j, nil
}

func (s Backend) DeleteMinigameServer(ctx context.Context, args DeleteMinigameServerArgs) (Server, *Job, error) {
	var j *Job
	if args.ProjectID != "" {
		j = new(newJob(args.ProjectID, args.ID))
	}

	jobArgs := job.DeleteMinigameServer{
		ServerID: args.ID,
	}
	if j != nil {
		jobArgs.JobID = j.ID
	}

	serv, err := s.serverRepo.UpdateServer(ctx, UpdateServerDBArgs{
		ID:        args.ID,
		State:     new(ServerStateDeleting),
		UpdatedAt: time.Now(),
		Job:       j,
	}, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "minigame_server_v1",
		},
		Args: jobArgs,
		Fn:   s.q.InsertJobTX,
	})
	if err != nil {
		return Server{}, nil, err
	}

	return serv, j, nil
}

func (s Backend) ServerByID(ctx context.Context, id string) (Server, error) {
	return s.serverRepo.ServerByID(ctx, id)
}

func (s Backend) JobByID(ctx context.Context, projectID string, id string) (Job, error) {
	return s.serverRepo.JobByID(ctx, projectID, id)
}

func newJob(projectID string, resourceID string) Job {
	now := time.Now()
	return Job{
		ID:         uuid.NewV7().String(),
		ProjectID:  projectID,
		ResourceID: resourceID,
		State:      JobStatePending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}
