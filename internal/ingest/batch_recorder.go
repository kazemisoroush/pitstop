package ingest

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kazemisoroush/pitstop/internal/lake"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/observability"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// BatchRecorder writes accepted uploads straight into the raw landing zone.
type BatchRecorder struct {
	store   objectstore.Store
	metrics *observability.Metrics
	logger  *slog.Logger
	clock   func() time.Time
}

// NewBatchRecorder builds the ingest path from an upload to an object.
func NewBatchRecorder(store objectstore.Store, metrics *observability.Metrics, logger *slog.Logger) *BatchRecorder {
	return &BatchRecorder{store: store, metrics: metrics, logger: logger, clock: time.Now}
}

// Record validates the batch and lands it as one compressed object.
func (recorder *BatchRecorder) Record(ctx context.Context, batch telemetry.Batch) (AcceptResult, error) {
	if err := batch.Validate(); err != nil {
		recorder.metrics.ReadingsRejectedTotal.WithLabelValues("invalid_batch").Add(float64(len(batch.Readings)))

		return AcceptResult{}, fmt.Errorf("record batch: %w", err)
	}

	partition := lake.NewPartition(batch.EarliestRecordedAt(), batch.DeviceIdentifier)

	encoded, err := lake.EncodeRawBatch(batch)
	if err != nil {
		return AcceptResult{}, fmt.Errorf("record batch for %q: %w", batch.DeviceIdentifier, err)
	}

	uploadToken, err := lake.NewUploadToken()
	if err != nil {
		return AcceptResult{}, fmt.Errorf("record batch for %q: %w", batch.DeviceIdentifier, err)
	}

	key := lake.RawObjectKey(partition, recorder.clock(), uploadToken)

	if err := recorder.store.Put(ctx, key, encoded, lake.RawContentType); err != nil {
		return AcceptResult{}, fmt.Errorf("record batch for %q: %w", batch.DeviceIdentifier, err)
	}

	recorder.metrics.ReadingsAcceptedTotal.WithLabelValues(batch.DeviceIdentifier).Add(float64(len(batch.Readings)))
	recorder.metrics.RawUploadBytes.Observe(float64(len(encoded)))

	recorder.logger.Debug("recorded upload",
		slog.String("device", batch.DeviceIdentifier),
		slog.String("key", key),
		slog.Int("readings", len(batch.Readings)),
	)

	return AcceptResult{
		ObjectKey:       key,
		ReadingCount:    len(batch.Readings),
		CompressedBytes: len(encoded),
		Partition:       partition.String(),
	}, nil
}
