package ingest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/httpapi"
	"github.com/kazemisoroush/pitstop/internal/ingest"
	"github.com/kazemisoroush/pitstop/internal/objectstore"
	"github.com/kazemisoroush/pitstop/internal/observability"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

const testAPIKey = "test-key"

func newTestRouter(store objectstore.Store) http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	metrics := observability.NewMetrics()

	return httpapi.NewRouter(
		[]httpapi.Middleware{
			httpapi.NewErrorHandlingMiddleware(logger),
			httpapi.NewBodyLimitMiddleware(1 << 20),
			httpapi.NewAPIKeyAuthenticationMiddleware(logger, []string{testAPIKey}, httpapi.DefaultPublicPaths()),
		},
		ingest.NewTelemetryController(ingest.NewBatchRecorder(store, metrics, logger), logger),
		ingest.NewMaintenanceController(ingest.NewMaintenanceRecorder(store, logger), logger),
		httpapi.NewHealthController(logger, "test", nil),
	)
}

func postJSON(t *testing.T, router http.Handler, path string, apiKey string, payload any) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(payload)
	require.NoError(t, err)

	request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	if apiKey != "" {
		request.Header.Set(httpapi.AuthorizationHeader, "Bearer "+apiKey)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func validBatch() telemetry.Batch {
	recordedAt := time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC)

	return telemetry.Batch{
		DeviceIdentifier: "fleet-0001",
		Readings: []telemetry.Reading{{
			DeviceIdentifier: "fleet-0001",
			RecordedAt:       recordedAt,
			Latitude:         -33.8688,
			Longitude:        151.2093,
		}},
	}
}

func TestUploadLandsTheBatchInTheRawZone(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	router := newTestRouter(store)

	// Act
	recorder := postJSON(t, router, "/v1/telemetry", testAPIKey, validBatch())

	// Assert
	require.Equal(t, http.StatusAccepted, recorder.Code)

	var result ingest.AcceptResult
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &result))
	assert.Equal(t, 1, result.ReadingCount)
	assert.Contains(t, result.ObjectKey, "raw/date=2026-08-30/device=fleet-0001/")

	listed, err := store.List(context.Background(), "raw/")
	require.NoError(t, err)
	assert.Len(t, listed, 1)
}

func TestUploadRefusesARequestWithNoAPIKey(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	router := newTestRouter(store)

	// Act
	recorder := postJSON(t, router, "/v1/telemetry", "", validBatch())

	// Assert
	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, 0, store.ObjectCount())
}

func TestUploadRefusesARequestWithTheWrongAPIKey(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	router := newTestRouter(store)

	// Act
	recorder := postJSON(t, router, "/v1/telemetry", "not-the-key", validBatch())

	// Assert
	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, 0, store.ObjectCount())
}

func TestUploadRejectsABatchThatFailsValidation(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	router := newTestRouter(store)
	batch := validBatch()
	batch.Readings[0].Latitude = 191

	// Act
	recorder := postJSON(t, router, "/v1/telemetry", testAPIKey, batch)

	// Assert
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(t, 0, store.ObjectCount())
}

func TestUploadRejectsABodyThatIsNotABatch(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	router := newTestRouter(store)

	// Act
	recorder := postJSON(t, router, "/v1/telemetry", testAPIKey, map[string]string{"unexpected": "field"})

	// Assert
	assert.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestMaintenanceUploadLandsEventsInTheEventZone(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	router := newTestRouter(store)
	payload := ingest.MaintenanceRequest{Events: []telemetry.MaintenanceEvent{{
		DeviceIdentifier:   "fleet-0001",
		Component:          telemetry.ComponentBearing,
		Kind:               telemetry.MaintenanceKindFailure,
		OccurredAt:         time.Date(2026, time.August, 30, 9, 0, 0, 0, time.UTC),
		OdometerKilometres: 418233,
	}}}

	// Act
	recorder := postJSON(t, router, "/v1/events", testAPIKey, payload)

	// Assert
	require.Equal(t, http.StatusAccepted, recorder.Code)

	listed, err := store.List(context.Background(), "events/")
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Contains(t, listed[0].Key, "events/date=2026-08-30/device=fleet-0001/")
}

func TestMaintenanceUploadRejectsAnUnknownComponent(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	router := newTestRouter(store)
	payload := ingest.MaintenanceRequest{Events: []telemetry.MaintenanceEvent{{
		DeviceIdentifier: "fleet-0001",
		Component:        telemetry.Component("gearbox"),
		Kind:             telemetry.MaintenanceKindFailure,
		OccurredAt:       time.Now(),
	}}}

	// Act
	recorder := postJSON(t, router, "/v1/events", testAPIKey, payload)

	// Assert
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(t, 0, store.ObjectCount())
}

func TestHealthEndpointsStayPublic(t *testing.T) {
	// Arrange
	router := newTestRouter(objectstore.NewMemoryStore())

	// Act
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	// Assert
	assert.Equal(t, http.StatusOK, recorder.Code)
}
