//go:build chaos

package chaos_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/ingest"
	"github.com/kazemisoroush/pitstop/internal/lake"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

const (
	batchesBeforeFault = 20
	readingsPerBatch   = 50
	recoveryBudget     = 5 * time.Minute
	pollInterval       = 5 * time.Second
)

func environmentOr(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}

func newStore(t *testing.T) *objectstore.S3Store {
	t.Helper()

	store, err := objectstore.NewS3Store(context.Background(), config.ObjectStoreConfig{
		Endpoint:            environmentOr("PITSTOP_OBJECT_STORE_ENDPOINT", "http://localhost:8000"),
		Region:              "us-east-1",
		Bucket:              environmentOr("PITSTOP_OBJECT_STORE_BUCKET", "pitstop"),
		AccessKeyIdentifier: environmentOr("PITSTOP_OBJECT_STORE_ACCESS_KEY_ID", "pitstop"),
		SecretAccessKey:     environmentOr("PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY", "pitstop-secret"),
		UsePathStyle:        true,
	})
	require.NoError(t, err)

	return store
}

func uploadBatch(t *testing.T, deviceIdentifier string, recordedAt time.Time) (int, ingest.AcceptResult) {
	t.Helper()

	readings := make([]telemetry.Reading, 0, readingsPerBatch)
	for index := range readingsPerBatch {
		readings = append(readings, telemetry.Reading{
			DeviceIdentifier:           deviceIdentifier,
			RecordedAt:                 recordedAt.Add(time.Duration(index) * time.Second),
			EngineRevolutionsPerMinute: 1500,
			VibrationRootMeanSquare:    0.4,
			BatteryVoltage:             13.8,
			Latitude:                   -33.8688,
			Longitude:                  151.2093,
		})
	}

	body, err := json.Marshal(telemetry.Batch{DeviceIdentifier: deviceIdentifier, Readings: readings})
	require.NoError(t, err)

	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		environmentOr("PITSTOP_GATEWAY_BASE_URL", "http://localhost:8081")+"/v1/telemetry", bytes.NewReader(body))
	require.NoError(t, err)

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+environmentOr("PITSTOP_API_KEY", "local-development-key"))

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 0, ingest.AcceptResult{}
	}
	defer func() { _ = response.Body.Close() }()

	responseBody, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	var result ingest.AcceptResult
	if response.StatusCode == http.StatusAccepted {
		require.NoError(t, json.Unmarshal(responseBody, &result))
	}

	return response.StatusCode, result
}

func TestEveryAcceptedUploadSurvivesTheStorageLayerRestarting(t *testing.T) {
	// Arrange
	store := newStore(t)
	ctx := context.Background()
	deviceIdentifier := fmt.Sprintf("chaos-%d", time.Now().UnixNano())
	recordedAt := time.Now().UTC().Add(-3 * time.Hour)

	accepted := make(map[string]int)

	for index := range batchesBeforeFault {
		status, result := uploadBatch(t, deviceIdentifier, recordedAt.Add(time.Duration(index)*time.Minute))
		if status == http.StatusAccepted {
			accepted[result.ObjectKey] = result.ReadingCount
		}
	}

	require.NotEmpty(t, accepted, "no uploads were accepted before the fault, so the test proves nothing")

	// Act
	restartStorage(t)
	waitForIngestToRecover(t, deviceIdentifier, recordedAt)

	// Assert
	for key, expectedReadings := range accepted {
		body, err := store.Get(ctx, key)
		require.NoErrorf(t, err, "an accepted upload went missing: %s", key)

		decoded, decodeErr := lake.DecodeRawBatch(body)
		_ = body.Close()

		require.NoErrorf(t, decodeErr, "an accepted upload came back corrupt: %s", key)
		assert.Lenf(t, decoded, expectedReadings, "an accepted upload lost readings: %s", key)
	}
}

func TestIngestRefusesRatherThanSilentlyDroppingWhileStorageIsDown(t *testing.T) {
	// Arrange
	deviceIdentifier := fmt.Sprintf("chaos-refusal-%d", time.Now().UnixNano())
	recordedAt := time.Now().UTC().Add(-3 * time.Hour)

	// Act
	stopStorage(t)

	status, result := uploadBatch(t, deviceIdentifier, recordedAt)

	startStorage(t)
	waitForIngestToRecover(t, deviceIdentifier, recordedAt)

	// Assert
	assert.NotEqual(t, http.StatusAccepted, status, "the gateway must never accept a batch it could not store")
	assert.Empty(t, result.ObjectKey)
}

func restartStorage(t *testing.T) {
	t.Helper()

	runCompose(t, "restart", "ceph")
}

func stopStorage(t *testing.T) {
	t.Helper()

	runCompose(t, "stop", "ceph")
}

func startStorage(t *testing.T) {
	t.Helper()

	runCompose(t, "start", "ceph")
}

func runCompose(t *testing.T, arguments ...string) {
	t.Helper()

	command := exec.CommandContext(context.Background(), "docker", append([]string{"compose"}, arguments...)...)
	command.Dir = environmentOr("PITSTOP_COMPOSE_DIRECTORY", "../..")

	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "docker compose %v failed: %s", arguments, string(output))
}

func waitForIngestToRecover(t *testing.T, deviceIdentifier string, recordedAt time.Time) {
	t.Helper()

	deadline := time.Now().Add(recoveryBudget)

	for time.Now().Before(deadline) {
		if status, _ := uploadBatch(t, deviceIdentifier+"-probe", recordedAt); status == http.StatusAccepted {
			return
		}

		time.Sleep(pollInterval)
	}

	t.Fatalf("ingest never recovered inside %s", recoveryBudget)
}
