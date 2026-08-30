package scoring

import (
	"fmt"
	"math"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// FeatureExtractor turns a window of readings into the named features a model consumes.
type FeatureExtractor struct{}

// NewFeatureExtractor builds the feature extractor shared by training and serving.
func NewFeatureExtractor() *FeatureExtractor {
	return &FeatureExtractor{}
}

// Extract computes every feature the platform knows how to compute for one device window.
func (extractor *FeatureExtractor) Extract(readings []telemetry.Reading) (map[string]float64, error) {
	if len(readings) == 0 {
		return nil, fmt.Errorf("extract features: %w", ErrEmptyWindow)
	}

	deviceIdentifier := readings[0].DeviceIdentifier
	for _, reading := range readings {
		if reading.DeviceIdentifier != deviceIdentifier {
			return nil, fmt.Errorf("extract features for %q: %w", deviceIdentifier, ErrMixedDevices)
		}
	}

	vibration := collect(readings, func(reading telemetry.Reading) float64 { return reading.VibrationRootMeanSquare })
	coolant := collect(readings, func(reading telemetry.Reading) float64 { return reading.CoolantTemperatureCelsius })
	oilPressure := collect(readings, func(reading telemetry.Reading) float64 { return reading.OilPressureKilopascal })
	batteryVoltage := collect(readings, func(reading telemetry.Reading) float64 { return reading.BatteryVoltage })
	fuelRate := collect(readings, func(reading telemetry.Reading) float64 { return reading.FuelRateLitresPerHour })
	engineSpeed := collect(readings, func(reading telemetry.Reading) float64 { return reading.EngineRevolutionsPerMinute })
	roadSpeed := collect(readings, func(reading telemetry.Reading) float64 { return reading.SpeedKilometresPerHour })
	ambient := collect(readings, func(reading telemetry.Reading) float64 { return reading.AmbientTemperatureCelsius })

	return map[string]float64{
		"vibration_rms_mean":     mean(vibration),
		"vibration_rms_max":      maximum(vibration),
		"vibration_rms_slope":    slope(vibration),
		"coolant_celsius_mean":   mean(coolant),
		"coolant_celsius_max":    maximum(coolant),
		"coolant_celsius_slope":  slope(coolant),
		"oil_pressure_kpa_mean":  mean(oilPressure),
		"oil_pressure_kpa_min":   minimum(oilPressure),
		"oil_pressure_kpa_slope": slope(oilPressure),
		"battery_voltage_mean":   mean(batteryVoltage),
		"battery_voltage_min":    minimum(batteryVoltage),
		"battery_voltage_slope":  slope(batteryVoltage),
		"fuel_rate_lph_mean":     mean(fuelRate),
		"engine_rpm_mean":        mean(engineSpeed),
		"speed_kph_mean":         mean(roadSpeed),
		"ambient_celsius_mean":   mean(ambient),
		"odometer_km_last":       readings[len(readings)-1].OdometerKilometres,
	}, nil
}

func collect(readings []telemetry.Reading, pick func(telemetry.Reading) float64) []float64 {
	values := make([]float64, 0, len(readings))
	for _, reading := range readings {
		values = append(values, pick(reading))
	}

	return values
}

func mean(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}

	return total / float64(len(values))
}

func maximum(values []float64) float64 {
	highest := values[0]
	for _, value := range values[1:] {
		highest = math.Max(highest, value)
	}

	return highest
}

func minimum(values []float64) float64 {
	lowest := values[0]
	for _, value := range values[1:] {
		lowest = math.Min(lowest, value)
	}

	return lowest
}

func slope(values []float64) float64 {
	count := float64(len(values))
	if count < 2 {
		return 0
	}

	indexMean := (count - 1) / 2
	valueMean := mean(values)
	numerator := 0.0
	denominator := 0.0

	for index, value := range values {
		indexDelta := float64(index) - indexMean
		numerator += indexDelta * (value - valueMean)
		denominator += indexDelta * indexDelta
	}

	if denominator == 0 {
		return 0
	}

	return numerator / denominator
}
