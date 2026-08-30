//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/config"
	"github.com/kazemisoroush/pitstop/internal/ingest"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/registry"
	"github.com/kazemisoroush/pitstop/internal/scoring"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

const (
	compactionBudget = 3 * time.Minute
	pollInterval     = 3 * time.Second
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
	require.NoError(t, store.EnsureBucket(context.Background()))

	return store
}

func gatewayBaseURL() string {
	return environmentOr("PITSTOP_GATEWAY_BASE_URL", "http://localhost:8081")
}

func scorerBaseURL() string {
	return environmentOr("PITSTOP_SCORER_BASE_URL", "http://localhost:8083")
}

func apiKey() string {
	return environmentOr("PITSTOP_API_KEY", "local-development-key")
}

func postJSON(t *testing.T, url string, payload any) (int, []byte) {
	t.Helper()

	body, err := json.Marshal(payload)
	require.NoError(t, err)

	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewReader(body))
	require.NoError(t, err)

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+apiKey())

	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()

	responseBody, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	return response.StatusCode, responseBody
}

func batchFor(deviceIdentifier string, recordedAt time.Time, count int) telemetry.Batch {
	readings := make([]telemetry.Reading, 0, count)

	for index := range count {
		readings = append(readings, telemetry.Reading{
			DeviceIdentifier:           deviceIdentifier,
			RecordedAt:                 recordedAt.Add(time.Duration(index) * time.Second),
			EngineRevolutionsPerMinute: 1500 + float64(index),
			CoolantTemperatureCelsius:  88,
			OilPressureKilopascal:      410,
			VibrationRootMeanSquare:    0.4,
			BatteryVoltage:             13.8,
			FuelRateLitresPerHour:      30,
			SpeedKilometresPerHour:     90,
			OdometerKilometres:         418233,
			AmbientTemperatureCelsius:  22,
			Latitude:                   -33.8688,
			Longitude:                  151.2093,
		})
	}

	return telemetry.Batch{DeviceIdentifier: deviceIdentifier, Readings: readings}
}

func TestAnAcceptedBatchBecomesAShardAndThenAScore(t *testing.T) {
	// Arrange
	store := newStore(t)
	ctx := context.Background()
	deviceIdentifier := fmt.Sprintf("e2e-%d", time.Now().UnixNano())
	recordedAt := time.Now().UTC().Add(-2 * time.Hour)

	// Act
	status, body := postJSON(t, gatewayBaseURL()+"/v1/telemetry", batchFor(deviceIdentifier, recordedAt, 120))
	require.Equal(t, http.StatusAccepted, status, string(body))

	var accepted ingest.AcceptResult
	require.NoError(t, json.Unmarshal(body, &accepted))

	shardKey := waitForShard(t, store, deviceIdentifier)

	// Assert
	assert.Contains(t, accepted.ObjectKey, "raw/")
	assert.Contains(t, shardKey, "shards/")
	assert.Contains(t, shardKey, deviceIdentifier)

	remaining, err := store.List(ctx, "raw/date="+recordedAt.Format(time.DateOnly)+"/device="+deviceIdentifier+"/")
	require.NoError(t, err)
	assert.Empty(t, remaining, "the compactor should have removed the raw uploads it folded in")
}

func TestAPromotedModelIsServedByTheScorer(t *testing.T) {
	// Arrange
	store := newStore(t)
	modelStore := registry.NewModelStore(store)
	ctx := context.Background()
	version := fmt.Sprintf("e2e-%d", time.Now().Unix())

	components := make(map[string]registry.ComponentModel)
	for _, component := range telemetry.AllComponents() {
		components[component.String()] = registry.ComponentModel{
			Component:                 component,
			FeatureNames:              []string{"vibration_rms_mean"},
			FeatureMeans:              []float64{0.4},
			FeatureStandardDeviations: []float64{0.1},
			Coefficients:              []float64{-300},
			Intercept:                 2400,
			MaximumLifeHours:          6000,
		}
	}

	model := registry.Model{
		Version:    version,
		TrainedAt:  time.Now().UTC(),
		WindowSize: 10,
		Components: components,
	}

	// Act
	require.NoError(t, modelStore.Publish(ctx, model))
	require.NoError(t, modelStore.Promote(ctx, version, "e2e", time.Now()))

	waitForModel(t, version)

	window := batchFor("e2e-scoring", time.Now().UTC(), 10)
	status, body := postJSON(t, scorerBaseURL()+"/v1/score", scoring.ScoreRequest{Readings: window.Readings})

	// Assert
	require.Equal(t, http.StatusOK, status, string(body))

	var assessment scoring.DeviceAssessment
	require.NoError(t, json.Unmarshal(body, &assessment))
	assert.Equal(t, version, assessment.ModelVersion)
	assert.Len(t, assessment.Components, 3)
	assert.Positive(t, assessment.Components[0].RemainingUsefulLifeHours)
}

func waitForShard(t *testing.T, store *objectstore.S3Store, deviceIdentifier string) string {
	t.Helper()

	deadline := time.Now().Add(compactionBudget)

	for time.Now().Before(deadline) {
		shards, err := store.List(context.Background(), "shards/")
		require.NoError(t, err)

		for _, candidate := range shards {
			if bytes.Contains([]byte(candidate.Key), []byte(deviceIdentifier)) {
				return candidate.Key
			}
		}

		time.Sleep(pollInterval)
	}

	t.Fatalf("no shard appeared for %q inside %s", deviceIdentifier, compactionBudget)

	return ""
}

func waitForModel(t *testing.T, version string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Minute)

	for time.Now().Before(deadline) {
		request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, scorerBaseURL()+"/v1/model", nil)
		require.NoError(t, err)
		request.Header.Set("Authorization", "Bearer "+apiKey())

		response, err := http.DefaultClient.Do(request)
		if err == nil {
			body, readErr := io.ReadAll(response.Body)
			_ = response.Body.Close()
			require.NoError(t, readErr)

			var served map[string]string
			if json.Unmarshal(body, &served) == nil && served["version"] == version {
				return
			}
		}

		time.Sleep(pollInterval)
	}

	t.Fatalf("the scorer never picked up model %q", version)
}
