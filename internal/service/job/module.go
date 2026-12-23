package job

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	endpointv1alpha1 "github.com/spacechunks/control-plane/internal/service/job/endpoint/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/job/job"
	"github.com/spacechunks/control-plane/internal/service/job/postgres"
	"github.com/spacechunks/control-plane/internal/service/job/postgres/migrations"
)

type Config struct {
	DBURL string `env:"DB_URL,required"`
}

// Init returns the job service, so other services can use it to track their async operations.
func Init(ctx context.Context, logger *slog.Logger, mux *http.ServeMux, cfg Config) (job.Service, error) {
	pool, err := pgxpool.New(ctx, cfg.DBURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := migrations.Migrate(cfg.DBURL); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	jobService := job.NewService(postgres.NewDB(pool))

	if err := endpointv1alpha1.AddToMux(logger, endpointv1alpha1.NewHandler(jobService), mux); err != nil {
		return nil, fmt.Errorf("add handlers: %w", err)
	}

	return jobService, nil
}
