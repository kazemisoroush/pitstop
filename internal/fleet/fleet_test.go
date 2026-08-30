package fleet_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/fleet"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

var simulationStart = time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC)

func TestFleetIsReproducibleFromItsSeed(t *testing.T) {
	// Arrange
	first := fleet.NewFleet(5, 20260830, simulationStart)
	second := fleet.NewFleet(5, 20260830, simulationStart)

	// Act
	firstReadings, _ := first.Advance(time.Hour)
	secondReadings, _ := second.Advance(time.Hour)

	// Assert
	require.Len(t, firstReadings, 5)
	assert.Equal(t, firstReadings, secondReadings)
}

func TestFleetProducesValidReadingsForEveryVehicle(t *testing.T) {
	// Arrange
	simulatedFleet := fleet.NewFleet(10, 7, simulationStart)

	// Act
	readings, _ := simulatedFleet.Advance(time.Hour)

	// Assert
	require.Len(t, readings, 10)
	for _, reading := range readings {
		require.NoError(t, reading.Validate())
	}
}

func TestWornBearingsVibrateMoreThanNewOnes(t *testing.T) {
	// Arrange
	simulatedFleet := fleet.NewFleet(40, 20260830, simulationStart)
	readings, _ := simulatedFleet.Advance(time.Hour)

	worn := 0.0
	fresh := 0.0
	wornCount := 0
	freshCount := 0

	// Act
	for index, vehicle := range simulatedFleet.Vehicles() {
		remaining := vehicle.RemainingLifeHours(telemetry.ComponentBearing)

		if remaining < 500 {
			worn += readings[index].VibrationRootMeanSquare
			wornCount++

			continue
		}

		if remaining > 3000 {
			fresh += readings[index].VibrationRootMeanSquare
			freshCount++
		}
	}

	// Assert
	require.Positive(t, wornCount)
	require.Positive(t, freshCount)
	assert.Greater(t, worn/float64(wornCount), fresh/float64(freshCount))
}

func TestAComponentReachingTheEndOfItsLifeRaisesAFailureEvent(t *testing.T) {
	// Arrange
	simulatedFleet := fleet.NewFleet(30, 20260830, simulationStart)
	collected := make([]telemetry.MaintenanceEvent, 0)

	// Act
	for range 60 {
		_, events := simulatedFleet.Advance(200 * time.Hour)
		collected = append(collected, events...)
	}

	// Assert
	require.NotEmpty(t, collected)
	for _, event := range collected {
		require.NoError(t, event.Validate())
		assert.Equal(t, telemetry.MaintenanceKindFailure, event.Kind)
	}
}

func TestAReplacedComponentStartsItsLifeAgain(t *testing.T) {
	// Arrange
	simulatedFleet := fleet.NewFleet(1, 3, simulationStart)
	vehicle := simulatedFleet.Vehicles()[0]

	// Act
	beforeFailure := vehicle.RemainingLifeHours(telemetry.ComponentBattery)

	events := make([]telemetry.MaintenanceEvent, 0)
	for range 40 {
		_, stepEvents := simulatedFleet.Advance(200 * time.Hour)
		events = append(events, stepEvents...)

		if len(events) > 0 {
			break
		}
	}

	// Assert
	require.NotEmpty(t, events)
	assert.Positive(t, beforeFailure)
	assert.Positive(t, vehicle.RemainingLifeHours(events[0].Component))
}
