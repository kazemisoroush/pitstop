package lake

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// EventContentType is the media type every maintenance event upload is stored with.
const EventContentType = "application/x-ndjson+gzip"

// EncodeEvents renders maintenance events as gzipped newline delimited JSON.
func EncodeEvents(events []telemetry.MaintenanceEvent) ([]byte, error) {
	var buffer bytes.Buffer

	compressor := gzip.NewWriter(&buffer)
	encoder := json.NewEncoder(compressor)

	for index, event := range events {
		if err := encoder.Encode(event); err != nil {
			return nil, fmt.Errorf("encode maintenance event %d: %w", index, err)
		}
	}

	if err := compressor.Close(); err != nil {
		return nil, fmt.Errorf("close maintenance event compressor: %w", err)
	}

	return buffer.Bytes(), nil
}
