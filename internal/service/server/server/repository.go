package server

import (
	"context"
	"time"

	"github.com/spacechunks/control-plane/internal/queue"
)

type CreateServerDBArgs struct {
	ID        string
	Name      string
	Labels    map[string]string
	Type      ServerType
	State     ServerState
	ClusterID string
	ImageURL  string
	CreatedAt time.Time
	UpdatedAt time.Time
	// Job, if set, is created in the same transaction as the server.
	Job *Job
}

type UpdateServerDBArgs struct {
	ID        string
	Name      *string
	Labels    map[string]string
	Network   *Network
	State     *ServerState
	UpdatedAt time.Time
	// Job, if set, is created in the same transaction as the update.
	Job *Job
}

type UpdateJobDBArgs struct {
	ID        string
	State     JobState
	Error     *JobError
	UpdatedAt time.Time
}

type Repository interface {
	CreateServer(ctx context.Context, args CreateServerDBArgs, jobCfg *queue.JobInsertConfig) (Server, error)
	ServerByID(ctx context.Context, id string) (Server, error)
	UpdateServer(ctx context.Context, args UpdateServerDBArgs, jobCfg *queue.JobInsertConfig) (Server, error)
	DeleteServer(ctx context.Context, id string) (Server, error)
	JobByID(ctx context.Context, projectID string, id string) (Job, error)
	UpdateJob(ctx context.Context, args UpdateJobDBArgs) error
}
