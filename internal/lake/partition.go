package lake

import (
	"fmt"
	"strings"
	"time"
)

const (
	rawRoot       = "raw"
	shardRoot     = "shards"
	eventRoot     = "events"
	dateLayout    = "2006-01-02"
	datePrefixKey = "date="
	devicePrefix  = "device="
)

// Partition is the one day of one device that the lake groups objects by.
type Partition struct {
	Date             time.Time
	DeviceIdentifier string
}

// NewPartition builds the partition a reading belongs to.
func NewPartition(recordedAt time.Time, deviceIdentifier string) Partition {
	utc := recordedAt.UTC()

	return Partition{
		Date:             time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC),
		DeviceIdentifier: deviceIdentifier,
	}
}

// RawPrefix is where unmerged uploads for this partition land.
func (partition Partition) RawPrefix() string {
	return fmt.Sprintf("%s/%s%s/%s%s/", rawRoot, datePrefixKey, partition.Date.Format(dateLayout), devicePrefix, partition.DeviceIdentifier)
}

// ShardPrefix is where compacted shards for this partition live.
func (partition Partition) ShardPrefix() string {
	return fmt.Sprintf("%s/%s%s/%s%s/", shardRoot, datePrefixKey, partition.Date.Format(dateLayout), devicePrefix, partition.DeviceIdentifier)
}

// EventPrefix is where maintenance events for this partition land.
func (partition Partition) EventPrefix() string {
	return fmt.Sprintf("%s/%s%s/%s%s/", eventRoot, datePrefixKey, partition.Date.Format(dateLayout), devicePrefix, partition.DeviceIdentifier)
}

// String renders the partition for logs and metrics.
func (partition Partition) String() string {
	return fmt.Sprintf("%s/%s", partition.Date.Format(dateLayout), partition.DeviceIdentifier)
}

// RawDatePrefix lists every device that uploaded on a date.
func RawDatePrefix(date time.Time) string {
	return fmt.Sprintf("%s/%s%s/", rawRoot, datePrefixKey, date.UTC().Format(dateLayout))
}

// ShardDatePrefix lists every shard written for a date.
func ShardDatePrefix(date time.Time) string {
	return fmt.Sprintf("%s/%s%s/", shardRoot, datePrefixKey, date.UTC().Format(dateLayout))
}

// EventDatePrefix lists every maintenance event recorded on a date.
func EventDatePrefix(date time.Time) string {
	return fmt.Sprintf("%s/%s%s/", eventRoot, datePrefixKey, date.UTC().Format(dateLayout))
}

// ParsePartition recovers the partition a raw, shard or event key belongs to.
func ParsePartition(key string) (Partition, error) {
	segments := strings.Split(key, "/")
	if len(segments) < 4 {
		return Partition{}, fmt.Errorf("parse partition from %q: %w", key, ErrMalformedKey)
	}

	if !strings.HasPrefix(segments[1], datePrefixKey) || !strings.HasPrefix(segments[2], devicePrefix) {
		return Partition{}, fmt.Errorf("parse partition from %q: %w", key, ErrMalformedKey)
	}

	date, err := time.Parse(dateLayout, strings.TrimPrefix(segments[1], datePrefixKey))
	if err != nil {
		return Partition{}, fmt.Errorf("parse partition date from %q: %w", key, ErrMalformedKey)
	}

	deviceIdentifier := strings.TrimPrefix(segments[2], devicePrefix)
	if deviceIdentifier == "" {
		return Partition{}, fmt.Errorf("parse partition device from %q: %w", key, ErrMalformedKey)
	}

	return Partition{Date: date, DeviceIdentifier: deviceIdentifier}, nil
}
