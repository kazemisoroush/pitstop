package telemetry_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

func TestReadingValidateAcceptsAWellFormedReading(t *testing.T) {
	// Arrange
	reading := telemetry.Reading{
		DeviceIdentifier: "fleet-0001",
		RecordedAt:       time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC),
		Latitude:         -33.8688,
		Longitude:        151.2093,
	}

	// Act
	err := reading.Validate()

	// Assert
	require.NoError(t, err)
}

func TestReadingValidateRejectsAMissingDeviceIdentifier(t *testing.T) {
	// Arrange
	reading := telemetry.Reading{RecordedAt: time.Now()}

	// Act
	err := reading.Validate()

	// Assert
	require.ErrorIs(t, err, telemetry.ErrMissingDeviceIdentifier)
}

func TestReadingValidateRejectsAMissingTimestamp(t *testing.T) {
	// Arrange
	reading := telemetry.Reading{DeviceIdentifier: "fleet-0001"}

	// Act
	err := reading.Validate()

	// Assert
	require.ErrorIs(t, err, telemetry.ErrMissingTimestamp)
}

func TestReadingValidateRejectsCoordinatesOffTheGlobe(t *testing.T) {
	// Arrange
	cases := map[string]telemetry.Reading{
		"latitude above the north pole": {DeviceIdentifier: "fleet-0001", RecordedAt: time.Now(), Latitude: 91},
		"latitude below the south pole": {DeviceIdentifier: "fleet-0001", RecordedAt: time.Now(), Latitude: -91},
		"longitude past the date line":  {DeviceIdentifier: "fleet-0001", RecordedAt: time.Now(), Longitude: 181},
		"longitude before the meridian": {DeviceIdentifier: "fleet-0001", RecordedAt: time.Now(), Longitude: -181},
	}

	for name, reading := range cases {
		t.Run(name, func(t *testing.T) {
			// Act
			err := reading.Validate()

			// Assert
			require.ErrorIs(t, err, telemetry.ErrCoordinateOutOfRange)
		})
	}
}

func TestComponentValidRejectsAnUnknownComponent(t *testing.T) {
	// Arrange
	component := telemetry.Component("gearbox")

	// Act
	valid := component.Valid()

	// Assert
	assert.False(t, valid)
	assert.Len(t, telemetry.AllComponents(), 3)
}
