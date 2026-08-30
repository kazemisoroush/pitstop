package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Reader pulls typed values out of the environment and remembers every failure it met.
type Reader struct {
	lookup   func(string) (string, bool)
	failures []error
}

// NewEnvironmentReader builds a reader backed by the process environment.
func NewEnvironmentReader() *Reader {
	return &Reader{lookup: os.LookupEnv}
}

// NewMapReader builds a reader backed by an in-memory map, for tests.
func NewMapReader(values map[string]string) *Reader {
	return &Reader{lookup: func(key string) (string, bool) {
		value, present := values[key]
		return value, present
	}}
}

// Err returns every failure the reader met, or nil when the configuration is sound.
func (reader *Reader) Err() error {
	return errors.Join(reader.failures...)
}

// String returns the value for the key, or the fallback when it is unset.
func (reader *Reader) String(key string, fallback string) string {
	value, present := reader.lookup(key)
	if !present || value == "" {
		return fallback
	}

	return value
}

// RequiredString returns the value for the key and records a failure when it is unset.
func (reader *Reader) RequiredString(key string) string {
	value, present := reader.lookup(key)
	if !present || value == "" {
		reader.failures = append(reader.failures, fmt.Errorf("environment variable %s: %w", key, ErrRequiredValueMissing))
		return ""
	}

	return value
}

// StringSlice returns the comma separated value for the key, or the fallback when it is unset.
func (reader *Reader) StringSlice(key string, fallback []string) []string {
	value, present := reader.lookup(key)
	if !present || value == "" {
		return fallback
	}

	parts := strings.Split(value, ",")
	trimmed := make([]string, 0, len(parts))

	for _, part := range parts {
		if candidate := strings.TrimSpace(part); candidate != "" {
			trimmed = append(trimmed, candidate)
		}
	}

	return trimmed
}

// Int returns the integer for the key, or the fallback when it is unset.
func (reader *Reader) Int(key string, fallback int) int {
	value, present := reader.lookup(key)
	if !present || value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		reader.failures = append(reader.failures, fmt.Errorf("environment variable %s: %q: %w", key, value, ErrInvalidValue))
		return fallback
	}

	return parsed
}

// Int64 returns the 64 bit integer for the key, or the fallback when it is unset.
func (reader *Reader) Int64(key string, fallback int64) int64 {
	value, present := reader.lookup(key)
	if !present || value == "" {
		return fallback
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		reader.failures = append(reader.failures, fmt.Errorf("environment variable %s: %q: %w", key, value, ErrInvalidValue))
		return fallback
	}

	return parsed
}

// Bool returns the boolean for the key, or the fallback when it is unset.
func (reader *Reader) Bool(key string, fallback bool) bool {
	value, present := reader.lookup(key)
	if !present || value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		reader.failures = append(reader.failures, fmt.Errorf("environment variable %s: %q: %w", key, value, ErrInvalidValue))
		return fallback
	}

	return parsed
}

// Duration returns the duration for the key, or the fallback when it is unset.
func (reader *Reader) Duration(key string, fallback time.Duration) time.Duration {
	value, present := reader.lookup(key)
	if !present || value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		reader.failures = append(reader.failures, fmt.Errorf("environment variable %s: %q: %w", key, value, ErrInvalidValue))
		return fallback
	}

	return parsed
}

// Float64 returns the float for the key, or the fallback when it is unset.
func (reader *Reader) Float64(key string, fallback float64) float64 {
	value, present := reader.lookup(key)
	if !present || value == "" {
		return fallback
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		reader.failures = append(reader.failures, fmt.Errorf("environment variable %s: %q: %w", key, value, ErrInvalidValue))
		return fallback
	}

	return parsed
}
