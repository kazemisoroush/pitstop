package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/httpapi"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/observability"
	"github.com/kazemisoroush/pitstop/internal/registry"
	"github.com/kazemisoroush/pitstop/internal/scoring"
)

const serviceName = "scorer"

var version = "development"

func main() {
	if err := run(); err != nil {
		slog.Error("scorer stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	reader := config.NewEnvironmentReader()
	logger := observability.NewLogger(serviceName, reader.String("PITSTOP_LOG_LEVEL", "info"))

	configuration, err := config.LoadScorerConfig(reader)
	if err != nil {
		return fmt.Errorf("load scorer configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := objectstore.NewS3Store(ctx, configuration.ObjectStore)
	if err != nil {
		return fmt.Errorf("build object store: %w", err)
	}

	metrics := observability.NewMetrics()
	scorer := scoring.NewHealthScorer(registry.NewModelStore(store), metrics, logger)

	if err := scorer.Refresh(ctx); err != nil {
		logger.Warn("starting without a model", slog.String("error", err.Error()))
	}

	go refreshModelUntilDone(ctx, scorer, logger, configuration.ModelRefreshInterval)

	router := httpapi.NewRouter(
		[]httpapi.Middleware{
			httpapi.NewErrorHandlingMiddleware(logger),
			httpapi.NewRequestLoggingMiddleware(logger),
			httpapi.NewMetricsMiddleware(metrics),
			httpapi.NewAPIKeyAuthenticationMiddleware(logger, configuration.APIKeys, httpapi.DefaultPublicPaths()),
		},
		scoring.NewScoreController(scorer, logger),
		httpapi.NewHealthController(logger, version, map[string]httpapi.ReadinessProbe{
			"model": func(_ context.Context) error {
				if scorer.LoadedVersion() == "" {
					return scoring.ErrModelNotLoaded
				}

				return nil
			},
		}),
	)

	router.Handle("/metrics", promhttp.HandlerFor(metrics.Registry(), promhttp.HandlerOpts{}))

	server := httpapi.NewServer(
		configuration.ListenAddress,
		router,
		logger,
		configuration.ReadTimeout,
		configuration.WriteTimeout,
		configuration.ShutdownTimeout,
	)

	if err := server.Run(ctx); err != nil {
		return fmt.Errorf("run scorer: %w", err)
	}

	return nil
}

func refreshModelUntilDone(ctx context.Context, scorer *scoring.HealthScorer, logger *slog.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := scorer.Refresh(ctx); err != nil {
				logger.Warn("model refresh failed, still serving the previous version", slog.String("error", err.Error()))
			}
		}
	}
}
