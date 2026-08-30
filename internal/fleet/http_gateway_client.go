package fleet

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/kazemisoroush/pitstop/internal/httpapi"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

const (
	telemetryPath   = "/v1/telemetry"
	maintenancePath = "/v1/events"
	jsonContentType = "application/json"
)

// HTTPGatewayClient posts to the ingest gateway over HTTP.
type HTTPGatewayClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewHTTPGatewayClient builds the client a simulated device uploads through.
func NewHTTPGatewayClient(baseURL string, apiKey string, requestTimeout time.Duration) *HTTPGatewayClient {
	return &HTTPGatewayClient{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: requestTimeout},
	}
}

// SendTelemetry uploads one batch of readings.
func (client *HTTPGatewayClient) SendTelemetry(ctx context.Context, batch telemetry.Batch) error {
	if err := client.post(ctx, telemetryPath, batch); err != nil {
		return fmt.Errorf("send telemetry for %q: %w", batch.DeviceIdentifier, err)
	}

	return nil
}

// SendMaintenance uploads one batch of maintenance events.
func (client *HTTPGatewayClient) SendMaintenance(ctx context.Context, events []telemetry.MaintenanceEvent) error {
	payload := struct {
		Events []telemetry.MaintenanceEvent `json:"events"`
	}{Events: events}

	if err := client.post(ctx, maintenancePath, payload); err != nil {
		return fmt.Errorf("send %d maintenance events: %w", len(events), err)
	}

	return nil
}

func (client *HTTPGatewayClient) post(ctx context.Context, path string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode request body: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request for %q: %w", path, err)
	}

	request.Header.Set("Content-Type", jsonContentType)
	request.Header.Set(httpapi.AuthorizationHeader, "Bearer "+client.apiKey)

	response, err := client.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("post to %q: %w", path, err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode >= http.StatusBadRequest {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 2048))

		return fmt.Errorf("post to %q returned %d: %s: %w", path, response.StatusCode, string(detail), ErrGatewayRejected)
	}

	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		return fmt.Errorf("drain response from %q: %w", path, err)
	}

	return nil
}
