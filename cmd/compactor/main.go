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

	"github.com/kazemisoroush/pitstop/internal/compaction"
	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/httpapi"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/observability"
)

const serviceName = "compactor"

var version = "development"

func main() {
	if err := run(); err != nil {
		slog.Error("compactor stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	reader := config.NewEnvironmentReader()
	logger := observability.NewLogger(serviceName, reader.String("PITSTOP_LOG_LEVEL", "info"))

	configuration, err := config.LoadCompactorConfig(reader)
	if err != nil {
		return fmt.Errorf("load compactor configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := objectstore.NewS3Store(ctx, configuration.ObjectStore)
	if err != nil {
		return fmt.Errorf("build object store: %w", err)
	}

	if err := store.EnsureBucket(ctx); err != nil {
		return fmt.Errorf("ensure bucket: %w", err)
	}

	metrics := observability.NewMetrics()
	compactor := compaction.NewCompactor(store, metrics, logger, configuration)

	go serveOperationalEndpoints(ctx, configuration.ListenAddress, metrics, logger)

	return compactUntilDone(ctx, compactor, logger, configuration.Interval)
}

func compactUntilDone(ctx context.Context, compactor *compaction.Compactor, logger *slog.Logger, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		result, err := compactor.RunOnce(ctx, time.Now().UTC())
		if err != nil {
			logger.Error("compaction pass failed", slog.String("error", err.Error()))
		} else {
			logger.Info("compaction pass finished",
				slog.Int("partitions", result.PartitionsVisited),
				slog.Int("shards", result.ShardsWritten),
				slog.Int("raw_folded", result.RawObjectsFolded),
				slog.Int("readings", result.ReadingsWritten),
				slog.Int("skipped_too_recent", result.SkippedTooRecent),
				slog.Duration("duration", result.Duration),
			)
		}

		select {
		case <-ctx.Done():
			logger.Info("compactor stopping")

			return nil
		case <-ticker.C:
		}
	}
}

func serveOperationalEndpoints(ctx context.Context, address string, metrics *observability.Metrics, logger *slog.Logger) {
	router := httpapi.NewRouter(
		[]httpapi.Middleware{httpapi.NewErrorHandlingMiddleware(logger)},
		httpapi.NewHealthController(logger, version, nil),
	)

	router.Handle("/metrics", promhttp.HandlerFor(metrics.Registry(), promhttp.HandlerOpts{}))

	server := httpapi.NewServer(address, router, logger, 10*time.Second, 10*time.Second, 5*time.Second)

	if err := server.Run(ctx); err != nil {
		logger.Error("operational endpoints stopped", slog.String("error", err.Error()))
	}
}
