package registry_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/registry"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

func componentModel(component telemetry.Component) registry.ComponentModel {
	return registry.ComponentModel{
		Component:                 component,
		FeatureNames:              []string{"vibration_rms_mean", "battery_voltage_mean"},
		FeatureMeans:              []float64{0.4, 13.5},
		FeatureStandardDeviations: []float64{0.1, 0.3},
		Coefficients:              []float64{-800, 400},
		Intercept:                 1800,
		MaximumLifeHours:          6000,
	}
}

const testModelVersion = "2026-08-30T03-00-00Z"

func validModel() registry.Model {
	components := make(map[string]registry.ComponentModel)
	for _, component := range telemetry.AllComponents() {
		components[component.String()] = componentModel(component)
	}

	return registry.Model{
		Version:      testModelVersion,
		TrainedAt:    time.Date(2026, time.August, 30, 3, 0, 0, 0, time.UTC),
		SourceCommit: "abc1234",
		WindowSize:   60,
		Lineage:      registry.Lineage{ShardKeys: []string{"shards/date=2026-08-29/device=fleet-0001/part-a.parquet"}, ReadingCount: 100000},
		Components:   components,
	}
}

func TestPublishAndPromoteMakeAModelServable(t *testing.T) {
	// Arrange
	modelStore := registry.NewModelStore(objectstore.NewMemoryStore())
	ctx := context.Background()

	// Act
	require.NoError(t, modelStore.Publish(ctx, validModel()))
	require.NoError(t, modelStore.Promote(ctx, testModelVersion, "training-job", time.Now()))
	loaded, err := modelStore.Current(ctx)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, testModelVersion, loaded.Version)
	assert.Equal(t, 60, loaded.WindowSize)
	assert.Len(t, loaded.Components, 3)
}

func TestPromoteRefusesAVersionThatWasNeverPublished(t *testing.T) {
	// Arrange
	modelStore := registry.NewModelStore(objectstore.NewMemoryStore())

	// Act
	err := modelStore.Promote(context.Background(), "2026-01-01T00-00-00Z", "training-job", time.Now())

	// Assert
	require.ErrorIs(t, err, objectstore.ErrObjectNotFound)
}

func TestPublishRefusesAModelMissingAComponent(t *testing.T) {
	// Arrange
	modelStore := registry.NewModelStore(objectstore.NewMemoryStore())
	model := validModel()
	delete(model.Components, telemetry.ComponentBattery.String())

	// Act
	err := modelStore.Publish(context.Background(), model)

	// Assert
	require.ErrorIs(t, err, registry.ErrMissingComponent)
}

func TestPublishRefusesAModelWithRaggedFeatureArrays(t *testing.T) {
	// Arrange
	modelStore := registry.NewModelStore(objectstore.NewMemoryStore())
	model := validModel()
	broken := model.Components[telemetry.ComponentBearing.String()]
	broken.Coefficients = []float64{-800}
	model.Components[telemetry.ComponentBearing.String()] = broken

	// Act
	err := modelStore.Publish(context.Background(), model)

	// Assert
	require.ErrorIs(t, err, registry.ErrRaggedModel)
}

func TestPublishRefusesAFeatureThatWouldDivideByZero(t *testing.T) {
	// Arrange
	modelStore := registry.NewModelStore(objectstore.NewMemoryStore())
	model := validModel()
	broken := model.Components[telemetry.ComponentInjector.String()]
	broken.FeatureStandardDeviations = []float64{0, 0.3}
	model.Components[telemetry.ComponentInjector.String()] = broken

	// Act
	err := modelStore.Publish(context.Background(), model)

	// Assert
	require.ErrorIs(t, err, registry.ErrZeroStandardDeviation)
}

func TestCurrentReportsWhenNothingHasBeenPromoted(t *testing.T) {
	// Arrange
	modelStore := registry.NewModelStore(objectstore.NewMemoryStore())

	// Act
	_, err := modelStore.Current(context.Background())

	// Assert
	require.ErrorIs(t, err, objectstore.ErrObjectNotFound)
}
