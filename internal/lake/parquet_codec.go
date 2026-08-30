package lake

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/parquet-go/parquet-go"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// ShardContentType is the media type every compacted shard is stored with.
const ShardContentType = "application/vnd.apache.parquet"

// EncodeShard renders readings as a single Parquet shard.
func EncodeShard(readings []telemetry.Reading) ([]byte, error) {
	if len(readings) == 0 {
		return nil, fmt.Errorf("encode shard: %w", ErrNoReadings)
	}

	var buffer bytes.Buffer

	writer := parquet.NewGenericWriter[telemetry.Reading](&buffer, parquet.Compression(&parquet.Zstd))

	if _, err := writer.Write(readings); err != nil {
		return nil, fmt.Errorf("write %d readings to shard: %w", len(readings), err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close shard writer: %w", err)
	}

	return buffer.Bytes(), nil
}

// DecodeShard reads every reading back out of a Parquet shard.
func DecodeShard(data []byte) ([]telemetry.Reading, error) {
	reader := parquet.NewGenericReader[telemetry.Reading](bytes.NewReader(data))
	defer func() { _ = reader.Close() }()

	readings := make([]telemetry.Reading, reader.NumRows())

	if len(readings) == 0 {
		return readings, nil
	}

	if _, err := reader.Read(readings); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read shard of %d rows: %w", len(readings), err)
	}

	return readings, nil
}
