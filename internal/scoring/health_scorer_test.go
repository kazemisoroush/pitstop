package scoring_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/observability"
	"github.com/kazemisoroush/pitstop/internal/registry"
	"github.com/kazemisoroush/pitstop/internal/scoring"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

const windowSize = 10

func modelFor(vibrationCoefficient float64) registry.Model {
	components := make(map[string]registry.ComponentModel)

	for _, component := range telemetry.AllComponents() {
		components[component.String()] = registry.ComponentModel{
			Component:                 component,
			FeatureNames:              []string{"vibration_rms_mean"},
			FeatureMeans:              []float64{0.5},
			FeatureStandardDeviations: []float64{0.2},
			Coefficients:              []float64{vibrationCoefficient},
			Intercept:                 2000,
			MaximumLifeHours:          6000,
		}
	}

	return registry.Model{
		Version:    "2026-08-30T03-00-00Z",
		TrainedAt:  time.Now().UTC(),
		WindowSize: windowSize,
		Components: components,
	}
}

func loadedScorer(t *testing.T, model registry.Model) *scoring.HealthScorer {
	t.Helper()

	store := objectstore.NewMemoryStore()
	modelStore := registry.NewModelStore(store)
	ctx := context.Background()

	require.NoError(t, modelStore.Publish(ctx, model))
	require.NoError(t, modelStore.Promote(ctx, model.Version, "test", time.Now()))

	scorer := scoring.NewHealthScorer(modelStore, observability.NewMetrics(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NoError(t, scorer.Refresh(ctx))

	return scorer
}

func windowWithVibration(vibration float64, count int) []telemetry.Reading {
	readings := make([]telemetry.Reading, 0, count)
	base := time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC)

	for index := range count {
		readings = append(readings, telemetry.Reading{
			DeviceIdentifier:        "fleet-0001",
			RecordedAt:              base.Add(time.Duration(index) * time.Second),
			VibrationRootMeanSquare: vibration,
		})
	}

	return readings
}

func TestAssessScoresEveryComponentOfTheDevice(t *testing.T) {
	// Arrange
	scorer := loadedScorer(t, modelFor(-500))

	// Act
	assessment, err := scorer.Assess(windowWithVibration(0.5, windowSize))

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "fleet-0001", assessment.DeviceIdentifier)
	assert.Equal(t, "2026-08-30T03-00-00Z", assessment.ModelVersion)
	require.Len(t, assessment.Components, 3)
	assert.InDelta(t, 2000, assessment.Components[0].RemainingUsefulLifeHours, 0.001)
	assert.Equal(t, scoring.StatusHealthy, assessment.WorstStatus())
}

func TestAssessCallsForServiceWhenVibrationClimbs(t *testing.T) {
	// Arrange
	scorer := loadedScorer(t, modelFor(-500))

	// Act
	assessment, err := scorer.Assess(windowWithVibration(1.3, windowSize))

	// Assert
	require.NoError(t, err)
	assert.InDelta(t, 0, assessment.Components[0].RemainingUsefulLifeHours, 0.001)
	assert.Equal(t, scoring.StatusServiceNow, assessment.WorstStatus())
}

func TestAssessNeverPredictsMoreLifeThanTheComponentCanHave(t *testing.T) {
	// Arrange
	scorer := loadedScorer(t, modelFor(500))

	// Act
	assessment, err := scorer.Assess(windowWithVibration(10, windowSize))

	// Assert
	require.NoError(t, err)
	assert.InDelta(t, 6000, assessment.Components[0].RemainingUsefulLifeHours, 0.001)
	assert.InDelta(t, 1.0, assessment.Components[0].HealthFraction, 0.001)
}

func TestAssessRefusesAWindowShorterThanTheModelExpects(t *testing.T) {
	// Arrange
	scorer := loadedScorer(t, modelFor(-500))

	// Act
	_, err := scorer.Assess(windowWithVibration(0.5, windowSize-1))

	// Assert
	require.ErrorIs(t, err, scoring.ErrWindowTooShort)
}

func TestAssessUsesOnlyTheMostRecentWindow(t *testing.T) {
	// Arrange
	scorer := loadedScorer(t, modelFor(-500))
	readings := append(windowWithVibration(0.1, windowSize), windowWithVibration(0.5, windowSize)...)

	// Act
	assessment, err := scorer.Assess(readings)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, windowSize, assessment.WindowReadings)
	assert.InDelta(t, 2000, assessment.Components[0].RemainingUsefulLifeHours, 0.001)
}

func TestAssessRefusesToGuessBeforeAModelIsPromoted(t *testing.T) {
	// Arrange
	scorer := scoring.NewHealthScorer(
		registry.NewModelStore(objectstore.NewMemoryStore()),
		observability.NewMetrics(),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	// Act
	_, err := scorer.Assess(windowWithVibration(0.5, windowSize))

	// Assert
	require.ErrorIs(t, err, scoring.ErrModelNotLoaded)
}

func TestAssessRefusesAWindowThatMixesDevices(t *testing.T) {
	// Arrange
	scorer := loadedScorer(t, modelFor(-500))
	readings := windowWithVibration(0.5, windowSize)
	readings[3].DeviceIdentifier = "fleet-0002"

	// Act
	_, err := scorer.Assess(readings)

	// Assert
	require.ErrorIs(t, err, scoring.ErrMixedDevices)
}

func TestAssessRefusesAModelAskingForAFeatureThePlatformDoesNotCompute(t *testing.T) {
	// Arrange
	model := modelFor(-500)
	broken := model.Components[telemetry.ComponentBearing.String()]
	broken.FeatureNames = []string{"tyre_pressure_mean"}
	model.Components[telemetry.ComponentBearing.String()] = broken
	scorer := loadedScorer(t, model)

	// Act
	_, err := scorer.Assess(windowWithVibration(0.5, windowSize))

	// Assert
	require.ErrorIs(t, err, scoring.ErrUnknownFeature)
}
