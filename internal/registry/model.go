package registry

import (
	"fmt"
	"time"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// Model is one trained, portable artefact together with the lineage that produced it.
type Model struct {
	Version         string                    `json:"version"`
	TrainedAt       time.Time                 `json:"trained_at"`
	SourceCommit    string                    `json:"source_commit"`
	WindowSize      int                       `json:"window_size"`
	Lineage         Lineage                   `json:"lineage"`
	EvaluationScore map[string]float64        `json:"evaluation_score"`
	Components      map[string]ComponentModel `json:"components"`
}

// Validate reports the first reason the model cannot be served.
func (model Model) Validate() error {
	if model.Version == "" {
		return fmt.Errorf("validate model: %w", ErrEmptyModel)
	}

	if model.WindowSize <= 0 {
		return fmt.Errorf("validate model %q: window size must be positive: %w", model.Version, ErrEmptyModel)
	}

	for _, component := range telemetry.AllComponents() {
		componentModel, present := model.Components[component.String()]
		if !present {
			return fmt.Errorf("validate model %q: component %q: %w", model.Version, component, ErrMissingComponent)
		}

		if err := componentModel.Validate(); err != nil {
			return fmt.Errorf("validate model %q: %w", model.Version, err)
		}
	}

	return nil
}
