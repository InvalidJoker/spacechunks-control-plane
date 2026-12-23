package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spacechunks/control-plane/internal/service/job/job"
	"github.com/spacechunks/control-plane/internal/service/job/postgres/query"
)

var _ job.Repository = (*DB)(nil)

type DB struct {
	pool *pgxpool.Pool
}

func NewDB(pool *pgxpool.Pool) *DB {
	return &DB{
		pool: pool,
	}
}

func (db DB) queries(ctx context.Context) (func(), *query.Queries, error) {
	conn, err := db.pool.Acquire(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("acquire conn: %w", err)
	}

	return conn.Release, query.New(conn), nil
}
