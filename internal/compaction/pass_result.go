package compaction

import "time"

// PassResult reports what one compaction pass folded into shards.
type PassResult struct {
	PartitionsVisited int
	ShardsWritten     int
	RawObjectsFolded  int
	ReadingsWritten   int
	ShardBytesWritten int64
	SkippedTooRecent  int
	Duration          time.Duration
}
