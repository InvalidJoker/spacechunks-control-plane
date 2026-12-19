package image

import (
	"context"
	"time"

	"github.com/spacechunks/control-plane/internal/queue"
)

type CreateImageDBArgs struct {
	ID        string
	Name      string
	Labels    map[string]string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UpdateImageArgs struct {
	ID         string
	UploadedAt *time.Time
	PushedAt   *time.Time
	UpdatedAt  time.Time
}

type Repository interface {
	CreateImage(ctx context.Context, args CreateImageDBArgs) (Image, error)
	DeleteImage(ctx context.Context, id string) (Image, error)
	ListImages(ctx context.Context) ([]Image, error)
	GetImage(ctx context.Context, id string) (Image, error)
	UpdateImage(ctx context.Context, args UpdateImageArgs, jobCfg *queue.JobInsertConfig) (Image, error)
}
