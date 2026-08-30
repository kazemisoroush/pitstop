package compaction_test

import (
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/lake"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

type slogLogger struct {
	Logger *slog.Logger
}

func newDiscardLogger() *slogLogger {
	return &slogLogger{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

func readAllShard(t *testing.T, body io.Reader) []telemetry.Reading {
	t.Helper()

	raw, err := io.ReadAll(body)
	require.NoError(t, err)

	decoded, err := lake.DecodeShard(raw)
	require.NoError(t, err)

	return decoded
}
