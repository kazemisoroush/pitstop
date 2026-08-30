package compaction_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/compaction"
	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/lake"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/observability"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

var referenceNow = time.Date(2026, time.August, 30, 12, 0, 0, 0, time.UTC)

func discardLogger(t *testing.T) *slogLogger {
	t.Helper()

	return newDiscardLogger()
}

func compactorConfiguration(targetShardBytes int64) config.CompactorConfig {
	return config.CompactorConfig{
		Lookback:            24 * time.Hour,
		TargetShardBytes:    targetShardBytes,
		DeleteRawAfterShard: true,
	}
}

func landRawUpload(t *testing.T, store objectstore.Store, deviceIdentifier string, recordedAt time.Time, readingCount int) {
	t.Helper()

	readings := make([]telemetry.Reading, 0, readingCount)
	for index := range readingCount {
		readings = append(readings, telemetry.Reading{
			DeviceIdentifier:           deviceIdentifier,
			RecordedAt:                 recordedAt.Add(time.Duration(index) * time.Second),
			EngineRevolutionsPerMinute: 1400 + float64(index),
			Latitude:                   -33.8688,
			Longitude:                  151.2093,
		})
	}

	batch := telemetry.Batch{DeviceIdentifier: deviceIdentifier, Readings: readings}

	encoded, err := lake.EncodeRawBatch(batch)
	require.NoError(t, err)

	token, err := lake.NewUploadToken()
	require.NoError(t, err)

	partition := lake.NewPartition(recordedAt, deviceIdentifier)
	key := lake.RawObjectKey(partition, recordedAt, token)

	require.NoError(t, store.Put(context.Background(), key, encoded, lake.RawContentType))
}

func TestRunOnceFoldsRawUploadsIntoOneShardAndRemovesTheSources(t *testing.T) {
	// Arrange
	landedAt := referenceNow.Add(-2 * time.Hour)
	store := objectstore.NewMemoryStoreWithClock(func() time.Time { return landedAt })
	compactor := compaction.NewCompactor(store, observability.NewMetrics(), discardLogger(t).Logger, compactorConfiguration(128<<20))

	for index := range 5 {
		landRawUpload(t, store, "fleet-0001", landedAt.Add(time.Duration(index)*time.Minute), 20)
	}

	// Act
	result, err := compactor.RunOnce(context.Background(), referenceNow)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 1, result.ShardsWritten)
	assert.Equal(t, 5, result.RawObjectsFolded)
	assert.Equal(t, 100, result.ReadingsWritten)

	remaining, err := store.List(context.Background(), "raw/")
	require.NoError(t, err)
	assert.Empty(t, remaining)

	shards, err := store.List(context.Background(), "shards/")
	require.NoError(t, err)
	require.Len(t, shards, 1)
	assert.True(t, strings.HasSuffix(shards[0].Key, ".parquet"))
}

func TestRunOnceSortsReadingsByTimeInsideTheShard(t *testing.T) {
	// Arrange
	landedAt := referenceNow.Add(-2 * time.Hour)
	store := objectstore.NewMemoryStoreWithClock(func() time.Time { return landedAt })
	compactor := compaction.NewCompactor(store, observability.NewMetrics(), discardLogger(t).Logger, compactorConfiguration(128<<20))

	landRawUpload(t, store, "fleet-0001", landedAt.Add(30*time.Minute), 10)
	landRawUpload(t, store, "fleet-0001", landedAt, 10)

	// Act
	_, err := compactor.RunOnce(context.Background(), referenceNow)
	require.NoError(t, err)

	shards, err := store.List(context.Background(), "shards/")
	require.NoError(t, err)
	require.Len(t, shards, 1)

	body, err := store.Get(context.Background(), shards[0].Key)
	require.NoError(t, err)
	defer func() { _ = body.Close() }()

	decoded := readAllShard(t, body)

	// Assert
	require.Len(t, decoded, 20)
	for index := 1; index < len(decoded); index++ {
		assert.False(t, decoded[index].RecordedAt.Before(decoded[index-1].RecordedAt))
	}
}

func TestRunOnceLeavesUploadsInsideTheGracePeriodAlone(t *testing.T) {
	// Arrange
	justLanded := referenceNow.Add(-10 * time.Second)
	store := objectstore.NewMemoryStoreWithClock(func() time.Time { return justLanded })
	compactor := compaction.NewCompactor(store, observability.NewMetrics(), discardLogger(t).Logger, compactorConfiguration(128<<20))

	landRawUpload(t, store, "fleet-0001", justLanded, 10)

	// Act
	result, err := compactor.RunOnce(context.Background(), referenceNow)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 0, result.ShardsWritten)
	assert.Equal(t, 1, result.SkippedTooRecent)

	remaining, err := store.List(context.Background(), "raw/")
	require.NoError(t, err)
	assert.Len(t, remaining, 1)
}

func TestRunOnceSplitsPartitionsThatExceedTheTargetShardSize(t *testing.T) {
	// Arrange
	landedAt := referenceNow.Add(-2 * time.Hour)
	store := objectstore.NewMemoryStoreWithClock(func() time.Time { return landedAt })
	compactor := compaction.NewCompactor(store, observability.NewMetrics(), discardLogger(t).Logger, compactorConfiguration(1))

	for index := range 4 {
		landRawUpload(t, store, "fleet-0001", landedAt.Add(time.Duration(index)*time.Minute), 5)
	}

	// Act
	result, err := compactor.RunOnce(context.Background(), referenceNow)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 4, result.ShardsWritten)
}

func TestRunOnceKeepsPartitionsSeparate(t *testing.T) {
	// Arrange
	landedAt := referenceNow.Add(-2 * time.Hour)
	store := objectstore.NewMemoryStoreWithClock(func() time.Time { return landedAt })
	compactor := compaction.NewCompactor(store, observability.NewMetrics(), discardLogger(t).Logger, compactorConfiguration(128<<20))

	landRawUpload(t, store, "fleet-0001", landedAt, 10)
	landRawUpload(t, store, "fleet-0002", landedAt, 10)

	// Act
	result, err := compactor.RunOnce(context.Background(), referenceNow)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 2, result.PartitionsVisited)
	assert.Equal(t, 2, result.ShardsWritten)
}

func TestRunOnceRewritesTheSameShardWhenAPassIsRetried(t *testing.T) {
	// Arrange
	landedAt := referenceNow.Add(-2 * time.Hour)
	store := objectstore.NewMemoryStoreWithClock(func() time.Time { return landedAt })
	configuration := compactorConfiguration(128 << 20)
	configuration.DeleteRawAfterShard = false
	compactor := compaction.NewCompactor(store, observability.NewMetrics(), discardLogger(t).Logger, configuration)

	landRawUpload(t, store, "fleet-0001", landedAt, 10)

	// Act
	_, err := compactor.RunOnce(context.Background(), referenceNow)
	require.NoError(t, err)
	_, err = compactor.RunOnce(context.Background(), referenceNow)
	require.NoError(t, err)

	// Assert
	shards, err := store.List(context.Background(), "shards/")
	require.NoError(t, err)
	assert.Len(t, shards, 1)
}
