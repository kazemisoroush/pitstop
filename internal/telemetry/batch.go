package telemetry

import (
	"fmt"
	"time"
)

// MaximumBatchReadings caps how many readings a single upload may carry.
const MaximumBatchReadings = 10000

// Batch is one upload from a single device.
type Batch struct {
	DeviceIdentifier string    `json:"device_identifier"`
	Readings         []Reading `json:"readings"`
}

// Validate reports the first reason the batch cannot be accepted.
func (batch Batch) Validate() error {
	if batch.DeviceIdentifier == "" {
		return fmt.Errorf("validate batch: %w", ErrMissingDeviceIdentifier)
	}

	if len(batch.Readings) == 0 {
		return fmt.Errorf("validate batch %q: %w", batch.DeviceIdentifier, ErrEmptyBatch)
	}

	if len(batch.Readings) > MaximumBatchReadings {
		return fmt.Errorf("validate batch %q: %d readings: %w", batch.DeviceIdentifier, len(batch.Readings), ErrBatchTooLarge)
	}

	for index, reading := range batch.Readings {
		if reading.DeviceIdentifier != batch.DeviceIdentifier {
			return fmt.Errorf("validate batch %q: reading %d belongs to %q: %w", batch.DeviceIdentifier, index, reading.DeviceIdentifier, ErrMixedDevices)
		}

		if err := reading.Validate(); err != nil {
			return fmt.Errorf("validate batch %q: reading %d: %w", batch.DeviceIdentifier, index, err)
		}
	}

	return nil
}

// EarliestRecordedAt returns the oldest timestamp in the batch.
func (batch Batch) EarliestRecordedAt() time.Time {
	earliest := batch.Readings[0].RecordedAt

	for _, reading := range batch.Readings[1:] {
		if reading.RecordedAt.Before(earliest) {
			earliest = reading.RecordedAt
		}
	}

	return earliest
}
