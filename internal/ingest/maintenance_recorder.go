package ingest

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kazemisoroush/pitstop/internal/lake"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// MaintenanceRecorder lands the maintenance history that supervises every model the platform trains.
type MaintenanceRecorder struct {
	store  objectstore.Store
	logger *slog.Logger
	clock  func() time.Time
}

// NewMaintenanceRecorder builds the path from a maintenance event to an object.
func NewMaintenanceRecorder(store objectstore.Store, logger *slog.Logger) *MaintenanceRecorder {
	return &MaintenanceRecorder{store: store, logger: logger, clock: time.Now}
}

// Record validates every event and lands them grouped by the device they belong to.
func (recorder *MaintenanceRecorder) Record(ctx context.Context, events []telemetry.MaintenanceEvent) (AcceptResult, error) {
	if len(events) == 0 {
		return AcceptResult{}, fmt.Errorf("record maintenance events: %w", telemetry.ErrEmptyBatch)
	}

	deviceIdentifier := events[0].DeviceIdentifier

	for index, event := range events {
		if err := event.Validate(); err != nil {
			return AcceptResult{}, fmt.Errorf("record maintenance event %d: %w", index, err)
		}

		if event.DeviceIdentifier != deviceIdentifier {
			return AcceptResult{}, fmt.Errorf("record maintenance event %d for %q: %w", index, event.DeviceIdentifier, telemetry.ErrMixedDevices)
		}
	}

	partition := lake.NewPartition(events[0].OccurredAt, deviceIdentifier)

	encoded, err := lake.EncodeEvents(events)
	if err != nil {
		return AcceptResult{}, fmt.Errorf("record maintenance events for %q: %w", deviceIdentifier, err)
	}

	uploadToken, err := lake.NewUploadToken()
	if err != nil {
		return AcceptResult{}, fmt.Errorf("record maintenance events for %q: %w", deviceIdentifier, err)
	}

	key := lake.EventObjectKey(partition, recorder.clock(), uploadToken)

	if err := recorder.store.Put(ctx, key, encoded, lake.EventContentType); err != nil {
		return AcceptResult{}, fmt.Errorf("record maintenance events for %q: %w", deviceIdentifier, err)
	}

	recorder.logger.Info("recorded maintenance events",
		slog.String("device", deviceIdentifier),
		slog.String("key", key),
		slog.Int("events", len(events)),
	)

	return AcceptResult{
		ObjectKey:       key,
		ReadingCount:    len(events),
		CompressedBytes: len(encoded),
		Partition:       partition.String(),
	}, nil
}
