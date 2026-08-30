package lake

import "errors"

var (
	// ErrMalformedKey is returned when an object key does not match the lake layout.
	ErrMalformedKey = errors.New("object key does not match the lake layout")

	// ErrNoReadings is returned when a shard would be written with nothing in it.
	ErrNoReadings = errors.New("shard must carry at least one reading")
)
