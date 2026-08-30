package lake

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	keyTimestampLayout = "20060102T150405Z"
	uploadTokenBytes   = 6
	digestPrefixBytes  = 6
)

// RawObjectKey names one upload inside its partition.
func RawObjectKey(partition Partition, receivedAt time.Time, uploadToken string) string {
	return fmt.Sprintf("%s%s-%s.ndjson.gz", partition.RawPrefix(), receivedAt.UTC().Format(keyTimestampLayout), uploadToken)
}

// EventObjectKey names one maintenance event upload inside its partition.
func EventObjectKey(partition Partition, receivedAt time.Time, uploadToken string) string {
	return fmt.Sprintf("%s%s-%s.ndjson.gz", partition.EventPrefix(), receivedAt.UTC().Format(keyTimestampLayout), uploadToken)
}

// ShardObjectKey names one compacted shard from the sources it was built out of.
func ShardObjectKey(partition Partition, earliestRecordedAt time.Time, sourceKeys []string) string {
	return fmt.Sprintf("%spart-%s-%s.parquet", partition.ShardPrefix(), earliestRecordedAt.UTC().Format(keyTimestampLayout), SourceDigest(sourceKeys))
}

// SourceDigest fingerprints the raw keys folded into a shard so a retried pass rewrites rather than duplicates.
func SourceDigest(sourceKeys []string) string {
	ordered := make([]string, len(sourceKeys))
	copy(ordered, sourceKeys)
	sort.Strings(ordered)

	digest := sha256.Sum256([]byte(strings.Join(ordered, "\n")))

	return hex.EncodeToString(digest[:digestPrefixBytes])
}

// NewUploadToken returns a short random token that keeps concurrent uploads from colliding.
func NewUploadToken() (string, error) {
	buffer := make([]byte, uploadTokenBytes)

	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate upload token: %w", err)
	}

	return hex.EncodeToString(buffer), nil
}
