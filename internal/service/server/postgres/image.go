package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/postgres/query"
)

func (db DB) CreateImage(ctx context.Context, args image.CreateImageDBArgs) (image.Image, error) {
	var ret image.Image
	if err := db.doTX(ctx, func(tx pgx.Tx, q *query.Queries) error {
		var labels []byte
		labels, err := json.Marshal(args.Labels)
		if err != nil {
			return fmt.Errorf("marshal labels: %w", err)
		}

		if err := q.CreateImage(ctx, query.CreateImageParams{
			ID:        args.ID,
			Name:      args.Name,
			Labels:    labels,
			CreatedAt: args.CreatedAt,
			UpdatedAt: args.UpdatedAt,
		}); err != nil {
			return fmt.Errorf("create image: %w", err)
		}

		ret, err = db.imageByID(ctx, q, args.ID)
		if err != nil {
			return fmt.Errorf("image by id: %w", err)
		}

		return nil
	}); err != nil {
		return image.Image{}, err
	}

	return ret, nil
}

func (db DB) DeleteImage(ctx context.Context, id string) (image.Image, error) {
	// TODO: image can only be deleted if there are no servers using it anymore
	return image.Image{}, nil
}

func (db DB) ListImages(ctx context.Context) ([]image.Image, error) {
	return nil, nil
}

func (db DB) GetImage(ctx context.Context, id string) (image.Image, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return image.Image{}, fmt.Errorf("queries: %w", err)
	}
	defer release()

	img, err := db.imageByID(ctx, q, id)
	if err != nil {
		return image.Image{}, fmt.Errorf("image by id: %w", err)
	}

	return img, nil
}

func (db DB) UpdateImage(
	ctx context.Context,
	args image.UpdateImageArgs,
	jobCfg *queue.JobInsertConfig,
) (image.Image, error) {
	var ret image.Image
	if err := db.doTX(ctx, func(tx pgx.Tx, q *query.Queries) error {
		old, err := q.ImageByID(ctx, args.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return image.ErrImageNotFound
			}
			return fmt.Errorf("image by id: %w", err)
		}

		update := query.UpdateImageParams{
			ID:         args.ID,
			UploadedAt: old.UploadedAt,
			PushedAt:   old.PushedAt,
			UpdatedAt:  args.UpdatedAt,
		}

		if args.UploadedAt != nil {
			update.UploadedAt = args.UploadedAt
		}

		if args.PushedAt != nil {
			update.PushedAt = args.PushedAt
		}

		if err := q.UpdateImage(ctx, update); err != nil {
			return fmt.Errorf("update image: %w", err)
		}

		// FIXME: unit-of-work
		if jobCfg != nil {
			if _, err := jobCfg.Fn(ctx, tx, jobCfg.Args, jobCfg.InsertOpts); err != nil {
				return fmt.Errorf("insert job: %w", err)
			}
		}

		img, err := db.imageByID(ctx, q, args.ID)
		if err != nil {
			return fmt.Errorf("image by id: %w", err)
		}

		ret = img

		return nil
	}); err != nil {
		return image.Image{}, err
	}

	return ret, nil
}

func (db DB) imageByID(ctx context.Context, q *query.Queries, id string) (image.Image, error) {
	img, err := q.ImageByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return image.Image{}, image.ErrImageNotFound
		}
		return image.Image{}, fmt.Errorf("get image: %w", err)
	}

	var labels map[string]string
	if err := json.Unmarshal(img.Labels, &labels); err != nil {
		return image.Image{}, fmt.Errorf("unmarshal labels: %w", err)
	}

	return image.Image{
		ID:         img.ID,
		Name:       img.Name,
		Labels:     labels,
		UploadedAt: img.UploadedAt,
		PushedAt:   img.PushedAt,
		CreatedAt:  img.CreatedAt,
		UpdatedAt:  img.UpdatedAt,
	}, nil
}
