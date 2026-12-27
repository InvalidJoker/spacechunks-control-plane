package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/postgres/query"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/speakeasy-api/openapi/errors"
)

type serverRelationsRow struct {
	Server  query.Server
	Cluster query.Cluster
	Image   *query.Image
}

func toServerRelationsRow(r query.ServerByIDRow) serverRelationsRow {
	rel := serverRelationsRow{
		Server:  r.Server,
		Cluster: r.Cluster,
	}

	if r.ImageID != nil {
		rel.Image = &query.Image{
			ID:         *r.ImageID,
			Name:       r.ImageName.String,
			Labels:     r.ImageLabels,
			UploadedAt: r.ImageUploadedAt,
			PushedAt:   r.ImagePushedAt,
			CreatedAt:  *r.ImageCreatedAt,
			UpdatedAt:  *r.ImageUpdatedAt,
		}
	}

	return rel
}

func (db DB) CreateServer(
	ctx context.Context,
	args server.CreateServerDBArgs,
	jobCfg *queue.JobInsertConfig,
) (server.Server, error) {
	var ret server.Server

	err := db.doTX(ctx, func(tx pgx.Tx, q *query.Queries) error {
		var labels []byte
		labels, err := json.Marshal(args.Labels)
		if err != nil {
			return fmt.Errorf("marshal labels: %w", err)
		}

		params := query.CreateServerParams{
			ID:        args.ID,
			Type:      query.ServerType(strings.ToUpper(args.Type.String())),
			Name:      args.Name,
			State:     query.ServerState(strings.ToUpper(args.State.String())),
			Labels:    labels,
			CreatedAt: args.CreatedAt,
			UpdatedAt: args.UpdatedAt,
			ClusterID: new(args.ClusterID),
			ImageUrl:  args.ImageURL,
			ImageID:   args.ImageID,
		}

		if err := q.CreateServer(ctx, params); err != nil {
			return fmt.Errorf("create: %w", err)
		}

		r, err := q.ServerByID(ctx, args.ID)
		if err != nil {
			return fmt.Errorf("server by id: %w", err)
		}

		// FIXME: unit-of-work
		if jobCfg != nil {
			if _, err := jobCfg.Fn(ctx, tx, jobCfg.Args, jobCfg.InsertOpts); err != nil {
				return fmt.Errorf("insert job: %w", err)
			}
		}

		ret, err = toDomainServer(toServerRelationsRow(r))
		if err != nil {
			return fmt.Errorf("to domain: %w", err)
		}

		return nil
	})
	if err != nil {
		return server.Server{}, err
	}

	return ret, nil
}

func (db DB) ServerByID(ctx context.Context, id string) (server.Server, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return server.Server{}, fmt.Errorf("queries: %w", err)
	}
	defer release()

	r, err := q.ServerByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return server.Server{}, server.ErrServerNotFound
		}
		return server.Server{}, fmt.Errorf("get: %w", err)
	}

	ret, err := toDomainServer(toServerRelationsRow(r))
	if err != nil {
		return server.Server{}, fmt.Errorf("to domain: %w", err)
	}

	return ret, nil
}

func (db DB) UpdateServer(
	ctx context.Context,
	args server.UpdateServerDBArgs,
	jobCfg *queue.JobInsertConfig,
) (server.Server, error) {
	var ret server.Server

	if err := db.doTX(ctx, func(tx pgx.Tx, q *query.Queries) error {
		old, err := q.ServerByID(ctx, args.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return server.ErrServerNotFound
			}
			return fmt.Errorf("server by id: %w", err)
		}

		update := query.UpdateServerParams{
			Name:      old.Server.Name,
			Labels:    old.Server.Labels,
			Address:   old.Server.Address,
			Port:      old.Server.Port,
			UpdatedAt: args.UpdatedAt,
			ID:        old.Server.ID,
			State:     old.Server.State,
		}

		if args.State != nil {
			update.State = query.ServerState(strings.ToUpper(args.State.String()))
		}

		if args.Name != nil {
			update.Name = *args.Name
		}

		if args.Network != nil {
			update.Address = &args.Network.Addr
			update.Port = pgtype.Int4{
				Int32: int32(args.Network.Port),
				Valid: true,
			}
		}

		if args.Labels != nil {
			labels, err := json.Marshal(args.Labels)
			if err != nil {
				return fmt.Errorf("marshal labels: %w", err)
			}
			update.Labels = labels
		}

		if err := q.UpdateServer(ctx, update); err != nil {
			return fmt.Errorf("update: %w", err)
		}

		r, err := q.ServerByID(ctx, args.ID)
		if err != nil {
			return fmt.Errorf("server by id after update: %w", err)
		}

		// FIXME: unit-of-work
		if jobCfg != nil {
			if _, err := jobCfg.Fn(ctx, tx, jobCfg.Args, jobCfg.InsertOpts); err != nil {
				return fmt.Errorf("insert job: %w", err)
			}
		}

		ret, err = toDomainServer(toServerRelationsRow(r))
		if err != nil {
			return fmt.Errorf("to domain: %w", err)
		}

		return nil
	}); err != nil {
		return server.Server{}, err
	}

	return ret, nil
}

func (db DB) DeleteServer(ctx context.Context, id string) (server.Server, error) {
	var ret server.Server
	if err := db.doTX(ctx, func(tx pgx.Tx, q *query.Queries) error {
		r, err := q.ServerByID(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return server.ErrServerNotFound
			}
			return fmt.Errorf("server by id: %w", err)
		}

		if err := q.DeleteServer(ctx, id); err != nil {
			return fmt.Errorf("update: %w", err)
		}

		ret, err = toDomainServer(toServerRelationsRow(r))
		if err != nil {
			return fmt.Errorf("to domain: %w", err)
		}

		return nil
	}); err != nil {
		return server.Server{}, err
	}

	return ret, nil
}
