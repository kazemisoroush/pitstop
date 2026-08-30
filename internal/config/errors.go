package config

import "errors"

var (
	// ErrRequiredValueMissing is returned when a mandatory environment variable is unset.
	ErrRequiredValueMissing = errors.New("required value is missing")

	// ErrInvalidValue is returned when an environment variable cannot be parsed.
	ErrInvalidValue = errors.New("value cannot be parsed")
)
