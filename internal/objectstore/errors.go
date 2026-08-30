package objectstore

import "errors"

var (
	// ErrObjectNotFound is returned when a key has no object behind it.
	ErrObjectNotFound = errors.New("object not found")

	// ErrEmptyKey is returned when a caller asks for an object with no key.
	ErrEmptyKey = errors.New("object key is required")
)
