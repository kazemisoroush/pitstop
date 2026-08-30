package compaction

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"time"

	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/lake"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/observability"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// UploadGracePeriod keeps a pass from folding an object that may still be landing.
const UploadGracePeriod = time.Minute

// Compactor folds many small raw uploads into few large Parquet shards.
type Compactor struct {
	store         objectstore.Store
	metrics       *observability.Metrics
	logger        *slog.Logger
	configuration config.CompactorConfig
}

// NewCompactor builds the job that keeps the lake readable by a training run.
func NewCompactor(store objectstore.Store, metrics *observability.Metrics, logger *slog.Logger, configuration config.CompactorConfig) *Compactor {
	return &Compactor{store: store, metrics: metrics, logger: logger, configuration: configuration}
}

// RunOnce compacts every partition that has eligible raw objects inside the lookback window.
func (compactor *Compactor) RunOnce(ctx context.Context, now time.Time) (PassResult, error) {
	startedAt := now
	result := PassResult{}

	grouped, skipped, err := compactor.eligibleObjectsByPartition(ctx, now)
	if err != nil {
		compactor.metrics.CompactionRunsTotal.WithLabelValues("failed").Inc()

		return result, fmt.Errorf("plan compaction pass: %w", err)
	}

	result.SkippedTooRecent = skipped
	result.PartitionsVisited = len(grouped)

	for partitionKey, objects := range grouped {
		partition, parseErr := lake.ParsePartition(objects[0].Key)
		if parseErr != nil {
			compactor.logger.Warn("skipping unparseable partition", slog.String("partition", partitionKey), slog.String("error", parseErr.Error()))
			continue
		}

		partitionResult, compactErr := compactor.compactPartition(ctx, partition, objects)
		if compactErr != nil {
			compactor.metrics.CompactionRunsTotal.WithLabelValues("failed").Inc()

			return result, fmt.Errorf("compact partition %s: %w", partition, compactErr)
		}

		result.ShardsWritten += partitionResult.ShardsWritten
		result.RawObjectsFolded += partitionResult.RawObjectsFolded
		result.ReadingsWritten += partitionResult.ReadingsWritten
		result.ShardBytesWritten += partitionResult.ShardBytesWritten
	}

	result.Duration = time.Since(startedAt)

	compactor.metrics.CompactionRunsTotal.WithLabelValues("succeeded").Inc()
	compactor.metrics.CompactionDuration.Observe(result.Duration.Seconds())

	return result, nil
}

func (compactor *Compactor) eligibleObjectsByPartition(ctx context.Context, now time.Time) (map[string][]objectstore.ObjectInfo, int, error) {
	grouped := make(map[string][]objectstore.ObjectInfo)
	cutoff := now.Add(-UploadGracePeriod)
	skipped := 0

	for _, date := range compactor.datesInLookback(now) {
		objects, err := compactor.store.List(ctx, lake.RawDatePrefix(date))
		if err != nil {
			return nil, 0, fmt.Errorf("list raw objects for %s: %w", date.Format(time.DateOnly), err)
		}

		for _, object := range objects {
			if object.LastModified.After(cutoff) {
				skipped++
				continue
			}

			partition, parseErr := lake.ParsePartition(object.Key)
			if parseErr != nil {
				compactor.logger.Warn("ignoring object outside the lake layout", slog.String("key", object.Key))
				continue
			}

			grouped[partition.String()] = append(grouped[partition.String()], object)
		}
	}

	return grouped, skipped, nil
}

func (compactor *Compactor) datesInLookback(now time.Time) []time.Time {
	dayCount := int(compactor.configuration.Lookback.Hours()/24) + 1
	dates := make([]time.Time, 0, dayCount)

	for offset := range dayCount {
		dates = append(dates, now.UTC().AddDate(0, 0, -offset))
	}

	return dates
}

func (compactor *Compactor) compactPartition(ctx context.Context, partition lake.Partition, objects []objectstore.ObjectInfo) (PassResult, error) {
	result := PassResult{}

	sort.Slice(objects, func(first int, second int) bool {
		return objects[first].Key < objects[second].Key
	})

	for _, group := range compactor.groupToTargetSize(objects) {
		groupResult, err := compactor.writeShard(ctx, partition, group)
		if err != nil {
			return result, fmt.Errorf("write shard for %s: %w", partition, err)
		}

		result.ShardsWritten++
		result.RawObjectsFolded += groupResult.RawObjectsFolded
		result.ReadingsWritten += groupResult.ReadingsWritten
		result.ShardBytesWritten += groupResult.ShardBytesWritten
	}

	return result, nil
}

func (compactor *Compactor) groupToTargetSize(objects []objectstore.ObjectInfo) [][]objectstore.ObjectInfo {
	groups := make([][]objectstore.ObjectInfo, 0)
	current := make([]objectstore.ObjectInfo, 0)
	currentBytes := int64(0)

	for _, object := range objects {
		current = append(current, object)
		currentBytes += object.SizeBytes

		if currentBytes >= compactor.configuration.TargetShardBytes {
			groups = append(groups, current)
			current = make([]objectstore.ObjectInfo, 0)
			currentBytes = 0
		}
	}

	if len(current) > 0 {
		groups = append(groups, current)
	}

	return groups
}

func (compactor *Compactor) writeShard(ctx context.Context, partition lake.Partition, group []objectstore.ObjectInfo) (PassResult, error) {
	result := PassResult{}
	readings := make([]telemetry.Reading, 0)
	sourceKeys := make([]string, 0, len(group))

	for _, object := range group {
		decoded, err := compactor.readRawObject(ctx, object.Key)
		if err != nil {
			return result, fmt.Errorf("read raw object %q: %w", object.Key, err)
		}

		readings = append(readings, decoded...)
		sourceKeys = append(sourceKeys, object.Key)
	}

	if len(readings) == 0 {
		return result, fmt.Errorf("compact %s: %w", partition, ErrNothingToCompact)
	}

	sort.Slice(readings, func(first int, second int) bool {
		return readings[first].RecordedAt.Before(readings[second].RecordedAt)
	})

	encoded, err := lake.EncodeShard(readings)
	if err != nil {
		return result, fmt.Errorf("encode shard for %s: %w", partition, err)
	}

	key := lake.ShardObjectKey(partition, readings[0].RecordedAt, sourceKeys)

	if err := compactor.store.Put(ctx, key, encoded, lake.ShardContentType); err != nil {
		return result, fmt.Errorf("put shard %q: %w", key, err)
	}

	if compactor.configuration.DeleteRawAfterShard {
		if err := compactor.store.Delete(ctx, sourceKeys); err != nil {
			return result, fmt.Errorf("delete %d folded raw objects: %w", len(sourceKeys), err)
		}
	}

	compactor.metrics.ShardBytesWritten.Add(float64(len(encoded)))
	compactor.metrics.ShardReadingsWritten.Add(float64(len(readings)))
	compactor.metrics.RawObjectsCompacted.Add(float64(len(sourceKeys)))
	compactor.metrics.PartitionFreshnessSecs.WithLabelValues(partition.String()).Set(0)

	compactor.logger.Info("wrote shard",
		slog.String("partition", partition.String()),
		slog.String("key", key),
		slog.Int("readings", len(readings)),
		slog.Int("sources", len(sourceKeys)),
		slog.Int("bytes", len(encoded)),
	)

	result.RawObjectsFolded = len(sourceKeys)
	result.ReadingsWritten = len(readings)
	result.ShardBytesWritten = int64(len(encoded))

	return result, nil
}

func (compactor *Compactor) readRawObject(ctx context.Context, key string) ([]telemetry.Reading, error) {
	body, err := compactor.store.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("open raw object: %w", err)
	}
	defer func() { _ = body.Close() }()

	decoded, err := lake.DecodeRawBatch(body)
	if err != nil {
		return nil, fmt.Errorf("decode raw object: %w", err)
	}

	if _, err := io.Copy(io.Discard, body); err != nil {
		return nil, fmt.Errorf("drain raw object: %w", err)
	}

	return decoded, nil
}
