package scoring_test

import (
	"encoding/json"
	"flag"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/scoring"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

var updateFeatureContract = flag.Bool("update-feature-contract", false, "rewrite the shared feature contract fixture")

const featureContractPath = "../../testdata/feature_contract.json"

type featureContract struct {
	Window   []telemetry.Reading `json:"window"`
	Features map[string]float64  `json:"features"`
}

func contractWindow() []telemetry.Reading {
	random := rand.New(rand.NewSource(20260830))
	base := time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC)
	readings := make([]telemetry.Reading, 0, 32)

	for index := range 32 {
		progress := float64(index) / 32
		readings = append(readings, telemetry.Reading{
			DeviceIdentifier:           "fleet-0001",
			RecordedAt:                 base.Add(time.Duration(index) * time.Second),
			EngineRevolutionsPerMinute: math.Round((1450+progress*180+random.NormFloat64()*20)*1000) / 1000,
			CoolantTemperatureCelsius:  math.Round((86+progress*4+random.NormFloat64())*1000) / 1000,
			OilPressureKilopascal:      math.Round((410-progress*40+random.NormFloat64()*5)*1000) / 1000,
			VibrationRootMeanSquare:    math.Round((0.31+progress*0.42+random.NormFloat64()*0.01)*1000) / 1000,
			BatteryVoltage:             math.Round((13.9-progress*0.35+random.NormFloat64()*0.02)*1000) / 1000,
			FuelRateLitresPerHour:      math.Round((29+progress*3+random.NormFloat64()*0.4)*1000) / 1000,
			SpeedKilometresPerHour:     math.Round((88+random.NormFloat64()*3)*1000) / 1000,
			OdometerKilometres:         math.Round((418233+progress*7)*1000) / 1000,
			AmbientTemperatureCelsius:  math.Round((22+random.NormFloat64()*0.5)*1000) / 1000,
			Latitude:                   -33.8688,
			Longitude:                  151.2093,
		})
	}

	return readings
}

func TestFeatureContractMatchesTheFixtureThePythonTrainerReads(t *testing.T) {
	// Arrange
	window := contractWindow()
	extractor := scoring.NewFeatureExtractor()

	// Act
	features, err := extractor.Extract(window)
	require.NoError(t, err)

	if *updateFeatureContract {
		payload, marshalErr := json.MarshalIndent(featureContract{Window: window, Features: features}, "", "  ")
		require.NoError(t, marshalErr)
		require.NoError(t, os.MkdirAll(filepath.Dir(featureContractPath), 0o755))
		require.NoError(t, os.WriteFile(featureContractPath, append(payload, '\n'), 0o644))
	}

	committed, err := os.ReadFile(featureContractPath)
	require.NoError(t, err, "run: make feature-contract")

	var expected featureContract
	require.NoError(t, json.Unmarshal(committed, &expected))

	// Assert
	require.Len(t, features, len(expected.Features))
	for name, value := range expected.Features {
		assert.InDelta(t, value, features[name], 1e-9, name)
	}
}
