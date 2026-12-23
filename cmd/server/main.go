package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/spacechunks/control-plane/internal/service/job"
	"github.com/spacechunks/control-plane/internal/service/server"
)

type config struct {
	JobConfig    job.Config    `envPrefix:"JOB_"`
	ServerConfig server.Config `envPrefix:"SERVER_"`
}

const maxUploadSize = 1 << 30 // 1 GiB

func main() {
	var (
		ctx    = context.Background()
		logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
		mux    = http.NewServeMux()
	)

	cfg, err := env.ParseAs[config]()
	if err != nil {
		die(logger, "failed to read config", err)
	}

	// service inits

	jobService, err := job.Init(ctx, logger, mux, cfg.JobConfig)
	if err != nil {
		die(logger, "failed to initialize job service", err)
	}

	if err := server.Init(ctx, logger, mux, jobService, cfg.ServerConfig); err != nil {
		die(logger, "failed to initialize server service", err)
	}

	serv := http.Server{
		Addr:              ":8080",
		Handler:           limitBody(mux, maxUploadSize),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		<-c
		_ = serv.Shutdown(ctx)

		if err := server.Stop(ctx); err != nil {
			logger.ErrorContext(ctx, "error stopping server module", "err", err)
		}
	}()

	if err := serv.ListenAndServe(); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			die(logger, "failed to stop server", err)
		}
	}
}

func die(logger *slog.Logger, msg string, err error) {
	logger.Error(msg, "err", err)
	os.Exit(1)
}

func limitBody(next http.Handler, n int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, n)
		next.ServeHTTP(w, r)
	})
}
