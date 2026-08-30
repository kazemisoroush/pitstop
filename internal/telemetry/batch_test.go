package telemetry_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

func readingAt(deviceIdentifier string, recordedAt time.Time) telemetry.Reading {
	return telemetry.Reading{DeviceIdentifier: deviceIdentifier, RecordedAt: recordedAt}
}

func TestBatchValidateAcceptsASingleDeviceBatch(t *testing.T) {
	// Arrange
	now := time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC)
	batch := telemetry.Batch{
		DeviceIdentifier: "fleet-0001",
		Readings:         []telemetry.Reading{readingAt("fleet-0001", now)},
	}

	// Act
	err := batch.Validate()

	// Assert
	require.NoError(t, err)
}

func TestBatchValidateRejectsAnEmptyBatch(t *testing.T) {
	// Arrange
	batch := telemetry.Batch{DeviceIdentifier: "fleet-0001"}

	// Act
	err := batch.Validate()

	// Assert
	require.ErrorIs(t, err, telemetry.ErrEmptyBatch)
}

func TestBatchValidateRejectsReadingsFromAnotherDevice(t *testing.T) {
	// Arrange
	now := time.Now()
	batch := telemetry.Batch{
		DeviceIdentifier: "fleet-0001",
		Readings: []telemetry.Reading{
			readingAt("fleet-0001", now),
			readingAt("fleet-0002", now),
		},
	}

	// Act
	err := batch.Validate()

	// Assert
	require.ErrorIs(t, err, telemetry.ErrMixedDevices)
}

func TestBatchValidateRejectsABatchOverTheReadingCap(t *testing.T) {
	// Arrange
	now := time.Now()
	readings := make([]telemetry.Reading, telemetry.MaximumBatchReadings+1)
	for index := range readings {
		readings[index] = readingAt("fleet-0001", now)
	}
	batch := telemetry.Batch{DeviceIdentifier: "fleet-0001", Readings: readings}

	// Act
	err := batch.Validate()

	// Assert
	require.ErrorIs(t, err, telemetry.ErrBatchTooLarge)
}

func TestBatchEarliestRecordedAtReturnsTheOldestReading(t *testing.T) {
	// Arrange
	base := time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC)
	batch := telemetry.Batch{
		DeviceIdentifier: "fleet-0001",
		Readings: []telemetry.Reading{
			readingAt("fleet-0001", base.Add(2*time.Minute)),
			readingAt("fleet-0001", base),
			readingAt("fleet-0001", base.Add(time.Minute)),
		},
	}

	// Act
	earliest := batch.EarliestRecordedAt()

	// Assert
	assert.Equal(t, base, earliest)
}
