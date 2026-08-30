package scoring

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/kazemisoroush/pitstop/internal/observability"
	"github.com/kazemisoroush/pitstop/internal/registry"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// HealthScorer serves predictions from whichever model version is currently promoted.
type HealthScorer struct {
	modelStore *registry.ModelStore
	extractor  *FeatureExtractor
	metrics    *observability.Metrics
	logger     *slog.Logger
	clock      func() time.Time

	mutex   sync.RWMutex
	current registry.Model
	loaded  bool
}

// NewHealthScorer builds the scorer that answers how long a component has left.
func NewHealthScorer(modelStore *registry.ModelStore, metrics *observability.Metrics, logger *slog.Logger) *HealthScorer {
	return &HealthScorer{
		modelStore: modelStore,
		extractor:  NewFeatureExtractor(),
		metrics:    metrics,
		logger:     logger,
		clock:      time.Now,
	}
}

// Refresh loads the promoted model, leaving the served model untouched when the load fails.
func (scorer *HealthScorer) Refresh(ctx context.Context) error {
	model, err := scorer.modelStore.Current(ctx)
	if err != nil {
		return fmt.Errorf("refresh model: %w", err)
	}

	scorer.mutex.Lock()
	previousVersion := scorer.current.Version
	scorer.current = model
	scorer.loaded = true
	scorer.mutex.Unlock()

	if previousVersion != model.Version {
		if previousVersion != "" {
			scorer.metrics.ModelVersionInfo.WithLabelValues(previousVersion).Set(0)
		}

		scorer.metrics.ModelVersionInfo.WithLabelValues(model.Version).Set(1)
		scorer.logger.Info("serving new model version",
			slog.String("previous", previousVersion),
			slog.String("current", model.Version),
			slog.Int("window", model.WindowSize),
		)
	}

	return nil
}

// LoadedVersion reports which version is being served, or an empty string when none is.
func (scorer *HealthScorer) LoadedVersion() string {
	scorer.mutex.RLock()
	defer scorer.mutex.RUnlock()

	return scorer.current.Version
}

// Assess scores every component for one device from a window of its readings.
func (scorer *HealthScorer) Assess(readings []telemetry.Reading) (DeviceAssessment, error) {
	scorer.mutex.RLock()
	model := scorer.current
	loaded := scorer.loaded
	scorer.mutex.RUnlock()

	if !loaded {
		return DeviceAssessment{}, fmt.Errorf("assess device: %w", ErrModelNotLoaded)
	}

	if len(readings) == 0 {
		return DeviceAssessment{}, fmt.Errorf("assess device: %w", ErrEmptyWindow)
	}

	if len(readings) < model.WindowSize {
		return DeviceAssessment{}, fmt.Errorf("assess device %q with %d readings against a window of %d: %w",
			readings[0].DeviceIdentifier, len(readings), model.WindowSize, ErrWindowTooShort)
	}

	window := readings[len(readings)-model.WindowSize:]

	features, err := scorer.extractor.Extract(window)
	if err != nil {
		return DeviceAssessment{}, fmt.Errorf("assess device: %w", err)
	}

	scores := make([]ComponentScore, 0, len(telemetry.AllComponents()))

	for _, component := range telemetry.AllComponents() {
		componentModel := model.Components[component.String()]

		remainingHours, scoreErr := scoreComponent(componentModel, features)
		if scoreErr != nil {
			return DeviceAssessment{}, fmt.Errorf("assess device %q: %w", window[0].DeviceIdentifier, scoreErr)
		}

		scores = append(scores, ComponentScore{
			Component:                component,
			RemainingUsefulLifeHours: remainingHours,
			HealthFraction:           remainingHours / componentModel.MaximumLifeHours,
			Status:                   StatusForRemainingLife(remainingHours),
		})

		scorer.metrics.ScoresServedTotal.WithLabelValues(component.String()).Inc()
	}

	return DeviceAssessment{
		DeviceIdentifier: window[0].DeviceIdentifier,
		ModelVersion:     model.Version,
		AssessedAt:       scorer.clock().UTC(),
		WindowReadings:   len(window),
		Components:       scores,
	}, nil
}

func scoreComponent(model registry.ComponentModel, features map[string]float64) (float64, error) {
	prediction := model.Intercept

	for index, name := range model.FeatureNames {
		value, present := features[name]
		if !present {
			return 0, fmt.Errorf("component %q needs feature %q: %w", model.Component, name, ErrUnknownFeature)
		}

		standardised := (value - model.FeatureMeans[index]) / model.FeatureStandardDeviations[index]
		prediction += model.Coefficients[index] * standardised
	}

	return math.Min(math.Max(prediction, 0), model.MaximumLifeHours), nil
}
