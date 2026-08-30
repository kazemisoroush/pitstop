package compaction

import "errors"

// ErrNothingToCompact is returned when a partition has no eligible raw objects.
var ErrNothingToCompact = errors.New("partition has no eligible raw objects")
