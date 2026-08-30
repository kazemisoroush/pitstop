package objectstore

import "time"

// ObjectInfo describes one stored object without fetching its body.
type ObjectInfo struct {
	Key          string
	SizeBytes    int64
	LastModified time.Time
	ETag         string
}
