package lake_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/lake"
)

func TestNewPartitionTruncatesToTheUTCDay(t *testing.T) {
	// Arrange
	sydney := time.FixedZone("AEST", 10*60*60)
	recordedAt := time.Date(2026, time.August, 31, 8, 30, 0, 0, sydney)

	// Act
	partition := lake.NewPartition(recordedAt, "fleet-0001")

	// Assert
	assert.Equal(t, time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC), partition.Date)
	assert.Equal(t, "raw/date=2026-08-30/device=fleet-0001/", partition.RawPrefix())
	assert.Equal(t, "shards/date=2026-08-30/device=fleet-0001/", partition.ShardPrefix())
}

func TestParsePartitionRecoversTheParitionFromARawKey(t *testing.T) {
	// Arrange
	key := "raw/date=2026-08-30/device=fleet-0007/20260830T090012Z-a1b2c3d4e5f6.ndjson.gz"

	// Act
	partition, err := lake.ParsePartition(key)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "fleet-0007", partition.DeviceIdentifier)
	assert.Equal(t, time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC), partition.Date)
}

func TestParsePartitionRejectsKeysOutsideTheLayout(t *testing.T) {
	// Arrange
	cases := []string{
		"raw/fleet-0001/file.ndjson.gz",
		"raw/date=not-a-date/device=fleet-0001/file.ndjson.gz",
		"raw/date=2026-08-30/device=/file.ndjson.gz",
		"models/current.json",
	}

	for _, key := range cases {
		t.Run(key, func(t *testing.T) {
			// Act
			_, err := lake.ParsePartition(key)

			// Assert
			require.ErrorIs(t, err, lake.ErrMalformedKey)
		})
	}
}

func TestObjectKeysSortChronologicallyWithinAPartition(t *testing.T) {
	// Arrange
	partition := lake.NewPartition(time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC), "fleet-0001")
	earlier := time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC)
	later := time.Date(2026, time.August, 30, 10, 0, 0, 0, time.UTC)

	sources := []string{"raw/date=2026-08-30/device=fleet-0001/a.ndjson.gz"}

	// Act
	first := lake.ShardObjectKey(partition, earlier, sources)
	second := lake.ShardObjectKey(partition, later, sources)

	// Assert
	assert.Less(t, first, second)
	assert.Contains(t, first, "part-20260830T090000Z-")
}

func TestShardObjectKeyIsStableRegardlessOfSourceOrder(t *testing.T) {
	// Arrange
	partition := lake.NewPartition(time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC), "fleet-0001")
	writtenAt := time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC)
	ascending := []string{"raw/a.ndjson.gz", "raw/b.ndjson.gz", "raw/c.ndjson.gz"}
	descending := []string{"raw/c.ndjson.gz", "raw/b.ndjson.gz", "raw/a.ndjson.gz"}

	// Act
	first := lake.ShardObjectKey(partition, writtenAt, ascending)
	second := lake.ShardObjectKey(partition, writtenAt, descending)

	// Assert
	assert.Equal(t, first, second)
	assert.NotEqual(t, first, lake.ShardObjectKey(partition, writtenAt, ascending[:2]))
}

func TestNewUploadTokenReturnsDistinctTokens(t *testing.T) {
	// Arrange
	seen := make(map[string]struct{})

	// Act
	for range 128 {
		token, err := lake.NewUploadToken()
		require.NoError(t, err)
		seen[token] = struct{}{}
	}

	// Assert
	assert.Len(t, seen, 128)
}
