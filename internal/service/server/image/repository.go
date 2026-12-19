package image

import (
	"context"
	"time"
)

type CreateImageDBArgs struct {
	ID        string
	Name      string
	Labels    map[string]string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UpdateImageArgs struct {
	ID        string
	Uploaded  bool
	UpdatedAt time.Time
}

type Repository interface {
	CreateImage(ctx context.Context, args CreateImageDBArgs) (Image, error)
	DeleteImage(ctx context.Context, id string) (Image, error)
	ListImages(ctx context.Context) ([]Image, error)
	GetImage(ctx context.Context, id string) (Image, error)
	UpdateImage(ctx context.Context, args UpdateImageArgs) (Image, error)
}
