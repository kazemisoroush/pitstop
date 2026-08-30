package registry

import "errors"

var (
	// ErrUnknownComponent is returned when a model names a component the platform does not model.
	ErrUnknownComponent = errors.New("model names an unknown component")

	// ErrRaggedModel is returned when a model's feature arrays are different lengths.
	ErrRaggedModel = errors.New("model feature arrays have different lengths")

	// ErrEmptyModel is returned when a model carries no features.
	ErrEmptyModel = errors.New("model carries no features")

	// ErrInvalidMaximumLife is returned when a model declares a non positive maximum life.
	ErrInvalidMaximumLife = errors.New("model maximum life must be positive")

	// ErrZeroStandardDeviation is returned when a feature would divide by zero during standardisation.
	ErrZeroStandardDeviation = errors.New("model feature has a zero standard deviation")

	// ErrNoCurrentModel is returned when the registry has no promoted version.
	ErrNoCurrentModel = errors.New("registry has no promoted model")

	// ErrMissingComponent is returned when a model omits a component the platform expects.
	ErrMissingComponent = errors.New("model omits a component the platform expects")
)
