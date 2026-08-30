package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/httpapi"
	"github.com/kazemisoroush/pitstop/internal/ingest"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/observability"
)

const serviceName = "gateway"

var version = "development"

func main() {
	if err := run(); err != nil {
		slog.Error("gateway stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	reader := config.NewEnvironmentReader()
	logger := observability.NewLogger(serviceName, reader.String("PITSTOP_LOG_LEVEL", "info"))

	configuration, err := config.LoadGatewayConfig(reader)
	if err != nil {
		return fmt.Errorf("load gateway configuration: %w", err)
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

	router := httpapi.NewRouter(
		[]httpapi.Middleware{
			httpapi.NewErrorHandlingMiddleware(logger),
			httpapi.NewRequestLoggingMiddleware(logger),
			httpapi.NewMetricsMiddleware(metrics),
			httpapi.NewBodyLimitMiddleware(configuration.MaximumBodyBytes),
			httpapi.NewAPIKeyAuthenticationMiddleware(logger, configuration.APIKeys, httpapi.DefaultPublicPaths()),
		},
		ingest.NewTelemetryController(ingest.NewBatchRecorder(store, metrics, logger), logger),
		ingest.NewMaintenanceController(ingest.NewMaintenanceRecorder(store, logger), logger),
		httpapi.NewHealthController(logger, version, map[string]httpapi.ReadinessProbe{
			"object_store": func(probeContext context.Context) error {
				if _, listErr := store.List(probeContext, "raw/"); listErr != nil {
					return fmt.Errorf("probe object store: %w", listErr)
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
		return fmt.Errorf("run gateway: %w", err)
	}

	return nil
}
