package telemetry

import "errors"

var (
	// ErrMissingDeviceIdentifier is returned when a reading carries no device identifier.
	ErrMissingDeviceIdentifier = errors.New("device identifier is required")

	// ErrMissingTimestamp is returned when a reading carries no recorded timestamp.
	ErrMissingTimestamp = errors.New("recorded timestamp is required")

	// ErrCoordinateOutOfRange is returned when a latitude or longitude falls outside the globe.
	ErrCoordinateOutOfRange = errors.New("coordinate out of range")

	// ErrEmptyBatch is returned when a batch carries no readings.
	ErrEmptyBatch = errors.New("batch must carry at least one reading")

	// ErrBatchTooLarge is returned when a batch carries more readings than the platform accepts.
	ErrBatchTooLarge = errors.New("batch exceeds the maximum reading count")

	// ErrMixedDevices is returned when a batch mixes readings from more than one device.
	ErrMixedDevices = errors.New("batch must carry readings from a single device")

	// ErrUnknownMaintenanceComponent is returned when an event names a component the platform does not model.
	ErrUnknownMaintenanceComponent = errors.New("maintenance event names an unknown component")

	// ErrUnknownMaintenanceKind is returned when an event names a maintenance kind the platform does not model.
	ErrUnknownMaintenanceKind = errors.New("maintenance event names an unknown kind")
)
