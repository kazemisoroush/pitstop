package telemetry

import (
	"fmt"
	"time"
)

// MaintenanceKind separates a part that failed in service from one replaced on schedule.
type MaintenanceKind string

// The reasons a component leaves service.
const (
	MaintenanceKindFailure          MaintenanceKind = "failure"
	MaintenanceKindScheduledService MaintenanceKind = "scheduled_service"
)

// MaintenanceEvent records that a component was replaced, and why.
type MaintenanceEvent struct {
	DeviceIdentifier   string          `json:"device_identifier"`
	Component          Component       `json:"component"`
	Kind               MaintenanceKind `json:"kind"`
	OccurredAt         time.Time       `json:"occurred_at"`
	OdometerKilometres float64         `json:"odometer_km"`
}

// Validate reports the first reason the event cannot be accepted.
func (event MaintenanceEvent) Validate() error {
	if event.DeviceIdentifier == "" {
		return fmt.Errorf("validate maintenance event: %w", ErrMissingDeviceIdentifier)
	}

	if event.OccurredAt.IsZero() {
		return fmt.Errorf("validate maintenance event for %q: %w", event.DeviceIdentifier, ErrMissingTimestamp)
	}

	if !event.Component.Valid() {
		return fmt.Errorf("validate maintenance event for %q: component %q: %w", event.DeviceIdentifier, event.Component, ErrUnknownMaintenanceComponent)
	}

	if event.Kind != MaintenanceKindFailure && event.Kind != MaintenanceKindScheduledService {
		return fmt.Errorf("validate maintenance event for %q: kind %q: %w", event.DeviceIdentifier, event.Kind, ErrUnknownMaintenanceKind)
	}

	return nil
}
