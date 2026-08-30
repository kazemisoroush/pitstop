package telemetry

import (
	"fmt"
	"time"
)

const (
	minimumLatitude  = -90.0
	maximumLatitude  = 90.0
	minimumLongitude = -180.0
	maximumLongitude = 180.0
)

// Reading is one sample of every signal a device reports at a single instant.
type Reading struct {
	DeviceIdentifier           string    `json:"device_identifier" parquet:"device_identifier,dict"`
	RecordedAt                 time.Time `json:"recorded_at"       parquet:"recorded_at,timestamp(millisecond)"`
	EngineRevolutionsPerMinute float64   `json:"engine_rpm"        parquet:"engine_rpm"`
	CoolantTemperatureCelsius  float64   `json:"coolant_celsius"   parquet:"coolant_celsius"`
	OilPressureKilopascal      float64   `json:"oil_pressure_kpa"  parquet:"oil_pressure_kpa"`
	VibrationRootMeanSquare    float64   `json:"vibration_rms"     parquet:"vibration_rms"`
	BatteryVoltage             float64   `json:"battery_voltage"   parquet:"battery_voltage"`
	FuelRateLitresPerHour      float64   `json:"fuel_rate_lph"     parquet:"fuel_rate_lph"`
	SpeedKilometresPerHour     float64   `json:"speed_kph"         parquet:"speed_kph"`
	OdometerKilometres         float64   `json:"odometer_km"       parquet:"odometer_km"`
	AmbientTemperatureCelsius  float64   `json:"ambient_celsius"   parquet:"ambient_celsius"`
	Latitude                   float64   `json:"latitude"          parquet:"latitude"`
	Longitude                  float64   `json:"longitude"         parquet:"longitude"`
}

// Validate reports the first reason the reading cannot be trusted.
func (reading Reading) Validate() error {
	if reading.DeviceIdentifier == "" {
		return fmt.Errorf("validate reading: %w", ErrMissingDeviceIdentifier)
	}

	if reading.RecordedAt.IsZero() {
		return fmt.Errorf("validate reading %q: %w", reading.DeviceIdentifier, ErrMissingTimestamp)
	}

	if reading.Latitude < minimumLatitude || reading.Latitude > maximumLatitude {
		return fmt.Errorf("validate reading %q: latitude %.4f: %w", reading.DeviceIdentifier, reading.Latitude, ErrCoordinateOutOfRange)
	}

	if reading.Longitude < minimumLongitude || reading.Longitude > maximumLongitude {
		return fmt.Errorf("validate reading %q: longitude %.4f: %w", reading.DeviceIdentifier, reading.Longitude, ErrCoordinateOutOfRange)
	}

	return nil
}
