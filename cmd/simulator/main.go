package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/fleet"
	"github.com/kazemisoroush/pitstop/internal/observability"
)

const serviceName = "simulator"

func main() {
	if err := run(); err != nil {
		slog.Error("simulator stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	reader := config.NewEnvironmentReader()
	logger := observability.NewLogger(serviceName, reader.String("PITSTOP_LOG_LEVEL", "info"))

	configuration, err := config.LoadSimulatorConfig(reader)
	if err != nil {
		return fmt.Errorf("load simulator configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	simulatedFleet := fleet.NewFleet(configuration.DeviceCount, configuration.RandomSeed, time.Now().UTC())
	client := fleet.NewHTTPGatewayClient(configuration.GatewayBaseURL, configuration.APIKey, configuration.RequestTimeout)

	logger.Info("simulating fleet",
		slog.Int("devices", configuration.DeviceCount),
		slog.Float64("time_acceleration", configuration.TimeAcceleration),
		slog.String("gateway", configuration.GatewayBaseURL),
	)

	if err := fleet.NewRunner(simulatedFleet, client, logger, configuration).Run(ctx); err != nil {
		return fmt.Errorf("run simulator: %w", err)
	}

	return nil
}
