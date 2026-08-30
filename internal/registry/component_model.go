package registry

import (
	"fmt"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// ComponentModel is a standardised linear model that predicts one component's remaining life.
type ComponentModel struct {
	Component                 telemetry.Component `json:"component"`
	FeatureNames              []string            `json:"feature_names"`
	FeatureMeans              []float64           `json:"feature_means"`
	FeatureStandardDeviations []float64           `json:"feature_standard_deviations"`
	Coefficients              []float64           `json:"coefficients"`
	Intercept                 float64             `json:"intercept"`
	MaximumLifeHours          float64             `json:"maximum_life_hours"`
}

// Validate reports the first reason the component model cannot be scored against.
func (model ComponentModel) Validate() error {
	if !model.Component.Valid() {
		return fmt.Errorf("validate component model %q: %w", model.Component, ErrUnknownComponent)
	}

	widths := []int{len(model.FeatureNames), len(model.FeatureMeans), len(model.FeatureStandardDeviations), len(model.Coefficients)}
	for _, width := range widths {
		if width != widths[0] {
			return fmt.Errorf("validate component model %q: %w", model.Component, ErrRaggedModel)
		}
	}

	if widths[0] == 0 {
		return fmt.Errorf("validate component model %q: %w", model.Component, ErrEmptyModel)
	}

	if model.MaximumLifeHours <= 0 {
		return fmt.Errorf("validate component model %q: %w", model.Component, ErrInvalidMaximumLife)
	}

	for index, deviation := range model.FeatureStandardDeviations {
		if deviation == 0 {
			return fmt.Errorf("validate component model %q feature %q: %w", model.Component, model.FeatureNames[index], ErrZeroStandardDeviation)
		}
	}

	return nil
}
