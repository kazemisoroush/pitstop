package lake_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/lake"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

func sampleReadings(count int) []telemetry.Reading {
	base := time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC)
	readings := make([]telemetry.Reading, 0, count)

	for index := range count {
		readings = append(readings, telemetry.Reading{
			DeviceIdentifier:           "fleet-0001",
			RecordedAt:                 base.Add(time.Duration(index) * time.Second),
			EngineRevolutionsPerMinute: 1500 + float64(index),
			CoolantTemperatureCelsius:  88.5,
			OilPressureKilopascal:      412,
			VibrationRootMeanSquare:    0.42,
			BatteryVoltage:             13.8,
			FuelRateLitresPerHour:      31.2,
			SpeedKilometresPerHour:     92,
			OdometerKilometres:         418_233,
			AmbientTemperatureCelsius:  21.5,
			Latitude:                   -33.8688,
			Longitude:                  151.2093,
		})
	}

	return readings
}

func TestRawCodecRoundTripsEveryReading(t *testing.T) {
	// Arrange
	readings := sampleReadings(50)
	batch := telemetry.Batch{DeviceIdentifier: "fleet-0001", Readings: readings}

	// Act
	encoded, err := lake.EncodeRawBatch(batch)
	require.NoError(t, err)
	decoded, err := lake.DecodeRawBatch(bytes.NewReader(encoded))

	// Assert
	require.NoError(t, err)
	require.Len(t, decoded, len(readings))
	assert.Equal(t, readings[0].EngineRevolutionsPerMinute, decoded[0].EngineRevolutionsPerMinute)
	assert.True(t, readings[49].RecordedAt.Equal(decoded[49].RecordedAt))
}

func TestParquetCodecRoundTripsEveryReading(t *testing.T) {
	// Arrange
	readings := sampleReadings(500)

	// Act
	encoded, err := lake.EncodeShard(readings)
	require.NoError(t, err)
	decoded, err := lake.DecodeShard(encoded)

	// Assert
	require.NoError(t, err)
	require.Len(t, decoded, len(readings))
	assert.Equal(t, readings[0].DeviceIdentifier, decoded[0].DeviceIdentifier)
	assert.InDelta(t, readings[499].EngineRevolutionsPerMinute, decoded[499].EngineRevolutionsPerMinute, 0.0001)
	assert.True(t, readings[499].RecordedAt.Equal(decoded[499].RecordedAt))
}

func TestParquetShardIsSmallerThanTheRawUpload(t *testing.T) {
	// Arrange
	readings := sampleReadings(5000)
	batch := telemetry.Batch{DeviceIdentifier: "fleet-0001", Readings: readings}

	// Act
	raw, err := lake.EncodeRawBatch(batch)
	require.NoError(t, err)
	compacted, err := lake.EncodeShard(readings)
	require.NoError(t, err)

	// Assert
	assert.Less(t, len(compacted), len(raw))
}

func TestEncodeShardRejectsAnEmptyShard(t *testing.T) {
	// Arrange
	var readings []telemetry.Reading

	// Act
	_, err := lake.EncodeShard(readings)

	// Assert
	require.ErrorIs(t, err, lake.ErrNoReadings)
}
