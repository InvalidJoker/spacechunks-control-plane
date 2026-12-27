package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oras-project/oras-go/v3/registry/remote"
	orasauth "github.com/oras-project/oras-go/v3/registry/remote/auth"
	orascredentials "github.com/oras-project/oras-go/v3/registry/remote/credentials"
	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/job/job"
	endpointv1alpha1 "github.com/spacechunks/control-plane/internal/service/server/endpoint/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/postgres"
	"github.com/spacechunks/control-plane/internal/service/server/postgres/migrations"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/spacechunks/control-plane/internal/service/server/worker"
)

type Config struct {
	DBURL                  string          `env:"DB_URL,required"`
	Namespace              string          `env:"NAMESPACE,required"`
	Clusters               kube.ClusterSet `env:"CLUSTERS,required"`
	QueueConfig            queue.Config    `envPrefix:"QUEUE_CONFIG_"`
	MaxServerWorkers       int             `env:"MAX_SERVER_WORKERS,required"`
	ImagePullSecretName    string          `env:"IMAGE_PULL_SECRET_NAME"`
	MonServiceAccountName  string          `env:"MON_SERVICE_ACCOUNT_NAME,required"`
	MonPlayerCheckInterval time.Duration   `env:"MON_PLAYER_CHECK_INTERVAL,required"`
	MonImage               string          `env:"MON_IMAGE,required"`
	ImageS3Bucket          string          `env:"IMAGE_S3_BUCKET,required"`
	ImageS3Region          string          `env:"IMAGE_S3_REGION"`
	ImageS3Endpoint        string          `env:"IMAGE_S3_ENDPOINT"`
	ImageS3AccessKey       string          `env:"IMAGE_S3_ACCESS_KEY"`
	ImageS3SecretKey       string          `env:"IMAGE_S3_SECRET_KEY"`
	ImageS3UsePathStyle    bool            `env:"IMAGE_S3_USE_PATH_STYLE"`
	ImageRegistryURL       string          `env:"IMAGE_REGISTRY_URL,required"`
	ImageRegistryInsecure  bool            `env:"IMAGE_REGISTRY_INSECURE"`
	ImageRegistryUsername  string          `env:"IMAGE_REGISTRY_USERNAME"`
	ImageRegistryPassword  string          `env:"IMAGE_REGISTRY_PASSWORD"`
	MaxImageWorkers        int             `env:"MAX_IMAGE_WORKERS,required"`
}

var (
	q   *queue.RiverClient
	lis *server.PodDeletionListener
)

func Init(
	ctx context.Context,
	logger *slog.Logger,
	mux *http.ServeMux,
	jobService job.Service,
	cfg Config,
) error {
	pgxCfg, err := pgxpool.ParseConfig(cfg.DBURL)
	if err != nil {
		return fmt.Errorf("parse db config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, pgxCfg)
	if err != nil {
		return fmt.Errorf("create pool: %w", err)
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(cfg.ImageS3Region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.ImageS3AccessKey, cfg.ImageS3SecretKey, "",
		)),
	)
	if err != nil {
		return fmt.Errorf("load aws config: %w", err)
	}

	s3Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.ImageS3Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.ImageS3Endpoint)
		}
		o.UsePathStyle = cfg.ImageS3UsePathStyle
	})

	imgRegistry, err := remote.NewRegistry(cfg.ImageRegistryURL)
	if err != nil {
		return fmt.Errorf("new registry: %w", err)
	}

	imgRegistry.PlainHTTP = cfg.ImageRegistryInsecure

	if cfg.ImageRegistryUsername != "" {
		imgRegistry.Client = &orasauth.Client{
			Cache: orasauth.NewCache(),
			CredentialFunc: orascredentials.StaticCredentialFunc(cfg.ImageRegistryURL, orascredentials.Credential{
				Username: cfg.ImageRegistryUsername,
				Password: cfg.ImageRegistryPassword,
			}),
		}
	}

	var (
		pg = postgres.NewDB(logger.With("module", "server-postgres"), pool)
		qs = map[string]river.QueueConfig{
			"create_minigame_server_v1": {
				MaxWorkers: cfg.MaxServerWorkers,
			},
			"delete_minigame_server_v1": {
				MaxWorkers: cfg.MaxServerWorkers,
			},
			"push_image_v1": {
				MaxWorkers: cfg.MaxImageWorkers,
			},
		}
		workers = river.NewWorkers()

		createMinigame = worker.NewCreateMinigameServerWorker(
			logger.With("component", "create-minigame-server-worker"),
			pg,
			jobService,
			5*time.Minute, // TODO: configurable
			5*time.Minute, // TODO: configurable
			cfg.Clusters,
			cfg.Namespace,
			cfg.ImagePullSecretName,
			cfg.MonServiceAccountName,
			cfg.MonPlayerCheckInterval,
			cfg.MonImage,
		)

		deleteMinigame = worker.NewDeleteMinigameServerWorker(
			logger.With("component", "delete-minigame-server-worker"),
			pg,
			jobService,
			cfg.Clusters,
			cfg.Namespace,
			cfg.ImagePullSecretName,
		)

		pushImage = worker.NewPushImageWorker(
			logger.With("component", "push-image-worker"),
			pg,
			s3Client,
			cfg.ImageS3Bucket,
			imgRegistry,
		)
	)

	if err := river.AddWorkerSafely(workers, createMinigame); err != nil {
		return fmt.Errorf("add create server worker: %w", err)
	}

	if err := river.AddWorkerSafely(workers, deleteMinigame); err != nil {
		return fmt.Errorf("add delete server worker: %w", err)
	}

	if err := river.AddWorkerSafely(workers, pushImage); err != nil {
		return fmt.Errorf("add push image worker: %w", err)
	}

	q, err = queue.NewRiverClient(logger.With("component", "server-river"), cfg.QueueConfig, pool, qs, workers)
	if err != nil {
		return fmt.Errorf("queue client: %w", err)
	}

	if err := migrations.Migrate(cfg.DBURL); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	if err := q.Migrate(ctx); err != nil {
		return fmt.Errorf("migrate riverqueue: %w", err)
	}

	var (
		serverService = server.NewService(
			logger.With("component", "server-service"),
			pg,
			pg,
			cfg.Clusters,
			cfg.Namespace,
			q,
			jobService,
		)

		imgService = image.NewService(
			logger.With("component", "image-service"),
			pg,
			s3Client,
			cfg.ImageS3Bucket,
			q,
		)

		serverHandler = endpointv1alpha1.NewHandler(serverService, imgService)
		lis           = server.NewPodDeletionListener(
			logger.With("component", "pod-deletion-listener"),
			serverService,
			cfg.Clusters,
			cfg.Namespace,
		)
	)

	if err := endpointv1alpha1.AddToMux(logger, serverHandler, mux); err != nil {
		return fmt.Errorf("add handlers: %w", err)
	}

	if err := q.Start(ctx); err != nil {
		return fmt.Errorf("start queue: %w", err)
	}

	if err := lis.Start(ctx); err != nil {
		return fmt.Errorf("start pod deletion listener: %w", err)
	}

	return nil
}

func Stop(ctx context.Context) error {
	lis.Stop()
	return q.Stop(ctx)
}
