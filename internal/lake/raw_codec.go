package lake

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// RawContentType is the media type every raw upload is stored with.
const RawContentType = "application/x-ndjson+gzip"

// EncodeRawBatch renders a batch as gzipped newline delimited JSON.
func EncodeRawBatch(batch telemetry.Batch) ([]byte, error) {
	var buffer bytes.Buffer

	compressor := gzip.NewWriter(&buffer)
	encoder := json.NewEncoder(compressor)

	for index, reading := range batch.Readings {
		if err := encoder.Encode(reading); err != nil {
			return nil, fmt.Errorf("encode reading %d of %q: %w", index, batch.DeviceIdentifier, err)
		}
	}

	if err := compressor.Close(); err != nil {
		return nil, fmt.Errorf("close compressor for %q: %w", batch.DeviceIdentifier, err)
	}

	return buffer.Bytes(), nil
}

// DecodeRawBatch reads gzipped newline delimited JSON back into readings.
func DecodeRawBatch(source io.Reader) ([]telemetry.Reading, error) {
	decompressor, err := gzip.NewReader(source)
	if err != nil {
		return nil, fmt.Errorf("open compressed raw upload: %w", err)
	}
	defer func() { _ = decompressor.Close() }()

	readings := make([]telemetry.Reading, 0)
	scanner := bufio.NewScanner(decompressor)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}

		var reading telemetry.Reading
		if err := json.Unmarshal(line, &reading); err != nil {
			return nil, fmt.Errorf("decode raw reading %d: %w", len(readings), err)
		}

		readings = append(readings, reading)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan raw upload: %w", err)
	}

	return readings, nil
}
