package fleet

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// Runner drives a simulated fleet and uploads what it produces.
type Runner struct {
	fleet         *Fleet
	client        GatewayClient
	logger        *slog.Logger
	configuration config.SimulatorConfig
}

// NewRunner builds the loop that keeps the lake fed.
func NewRunner(simulatedFleet *Fleet, client GatewayClient, logger *slog.Logger, configuration config.SimulatorConfig) *Runner {
	return &Runner{fleet: simulatedFleet, client: client, logger: logger, configuration: configuration}
}

// Run advances the fleet until the context is cancelled, flushing on the batch interval.
func (runner *Runner) Run(ctx context.Context) error {
	sampleTicker := time.NewTicker(runner.configuration.SampleInterval)
	defer sampleTicker.Stop()

	flushTicker := time.NewTicker(runner.configuration.BatchInterval)
	defer flushTicker.Stop()

	pending := make(map[string][]telemetry.Reading, len(runner.fleet.Vehicles()))
	simulatedStep := time.Duration(float64(runner.configuration.SampleInterval) * runner.configuration.TimeAcceleration)

	for {
		select {
		case <-ctx.Done():
			return runner.flush(context.WithoutCancel(ctx), pending)

		case <-sampleTicker.C:
			readings, events := runner.fleet.Advance(simulatedStep)

			for _, reading := range readings {
				pending[reading.DeviceIdentifier] = append(pending[reading.DeviceIdentifier], reading)
			}

			runner.reportMaintenance(ctx, events)

		case <-flushTicker.C:
			if err := runner.flush(ctx, pending); err != nil {
				runner.logger.Error("flush failed", slog.String("error", err.Error()))
			}

			pending = make(map[string][]telemetry.Reading, len(runner.fleet.Vehicles()))
		}
	}
}

func (runner *Runner) flush(ctx context.Context, pending map[string][]telemetry.Reading) error {
	uploaded := 0

	for deviceIdentifier, readings := range pending {
		if len(readings) == 0 {
			continue
		}

		batch := telemetry.Batch{DeviceIdentifier: deviceIdentifier, Readings: readings}

		if err := runner.client.SendTelemetry(ctx, batch); err != nil {
			return fmt.Errorf("flush %d devices: %w", len(pending), err)
		}

		uploaded += len(readings)
	}

	if uploaded > 0 {
		runner.logger.Info("uploaded batches", slog.Int("devices", len(pending)), slog.Int("readings", uploaded))
	}

	return nil
}

func (runner *Runner) reportMaintenance(ctx context.Context, events []telemetry.MaintenanceEvent) {
	byDevice := make(map[string][]telemetry.MaintenanceEvent)

	for _, event := range events {
		byDevice[event.DeviceIdentifier] = append(byDevice[event.DeviceIdentifier], event)
	}

	for deviceIdentifier, deviceEvents := range byDevice {
		if err := runner.client.SendMaintenance(ctx, deviceEvents); err != nil {
			runner.logger.Error("maintenance upload failed",
				slog.String("device", deviceIdentifier),
				slog.String("error", err.Error()),
			)

			continue
		}

		runner.logger.Info("reported maintenance",
			slog.String("device", deviceIdentifier),
			slog.Int("events", len(deviceEvents)),
		)
	}
}
