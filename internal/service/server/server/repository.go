package server

import (
	"context"
	"time"

	"github.com/spacechunks/control-plane/internal/queue"
)

type CreateMinigameServerDBArgs struct {
	ID        string
	Name      string
	Labels    map[string]string
	State     ServerState
	ClusterID string
	ImageID   string
	ImageURL  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UpdateMinigameServerDBArgs struct {
	ID        string
	State     *ServerState
	Network   *Network
	UpdatedAt time.Time
}

type MinigameRepository interface {
	CreateMinigameServer(ctx context.Context, args CreateMinigameServerDBArgs, jobCfg *queue.JobInsertConfig) (Minigame, error)
	MinigameServerByID(ctx context.Context, id string) (Minigame, error)
	UpdateMinigameServer(ctx context.Context, args UpdateMinigameServerDBArgs, jobCfg *queue.JobInsertConfig) (Minigame, error)
	DeleteMinigameServer(ctx context.Context, id string) (Minigame, error)
}
