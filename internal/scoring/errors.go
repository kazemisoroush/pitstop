package scoring

import "errors"

var (
	// ErrEmptyWindow is returned when a score is asked for with no readings.
	ErrEmptyWindow = errors.New("scoring window carries no readings")

	// ErrWindowTooShort is returned when the window has fewer readings than the model was trained on.
	ErrWindowTooShort = errors.New("scoring window is shorter than the model window")

	// ErrUnknownFeature is returned when a model asks for a feature the platform does not compute.
	ErrUnknownFeature = errors.New("model requires a feature the platform does not compute")

	// ErrModelNotLoaded is returned when a score is asked for before a model has been promoted.
	ErrModelNotLoaded = errors.New("no model has been loaded")

	// ErrMixedDevices is returned when a scoring window mixes devices.
	ErrMixedDevices = errors.New("scoring window must carry a single device")
)
