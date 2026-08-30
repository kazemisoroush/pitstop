package fleet_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/fleet"
	"github.com/kazemisoroush/pitstop/internal/fleet/mocks"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

func TestRunnerUploadsOneBatchPerDeviceOnTheFlushInterval(t *testing.T) {
	// Arrange
	controller := gomock.NewController(t)
	client := mocks.NewMockGatewayClient(controller)

	uploaded := make(map[string]int)
	client.EXPECT().
		SendTelemetry(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, batch telemetry.Batch) error {
			uploaded[batch.DeviceIdentifier] += len(batch.Readings)

			return nil
		}).
		MinTimes(3)
	client.EXPECT().SendMaintenance(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	configuration := config.SimulatorConfig{
		DeviceCount:      3,
		SampleInterval:   5 * time.Millisecond,
		BatchInterval:    40 * time.Millisecond,
		TimeAcceleration: 3600,
	}

	runner := fleet.NewRunner(
		fleet.NewFleet(3, 20260830, simulationStart),
		client,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		configuration,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	// Act
	err := runner.Run(ctx)

	// Assert
	require.NoError(t, err)
	assert.Len(t, uploaded, 3)
	for device, readingCount := range uploaded {
		assert.Positive(t, readingCount, device)
	}
}

func TestRunnerFlushesWhatIsPendingWhenItIsToldToStop(t *testing.T) {
	// Arrange
	controller := gomock.NewController(t)
	client := mocks.NewMockGatewayClient(controller)
	client.EXPECT().SendTelemetry(gomock.Any(), gomock.Any()).Return(nil).MinTimes(1)
	client.EXPECT().SendMaintenance(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	configuration := config.SimulatorConfig{
		DeviceCount:      2,
		SampleInterval:   5 * time.Millisecond,
		BatchInterval:    time.Hour,
		TimeAcceleration: 3600,
	}

	runner := fleet.NewRunner(
		fleet.NewFleet(2, 1, simulationStart),
		client,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		configuration,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	// Act
	err := runner.Run(ctx)

	// Assert
	require.NoError(t, err)
}
