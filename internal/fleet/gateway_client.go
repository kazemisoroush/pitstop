package fleet

import (
	"context"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

//go:generate go tool mockgen -destination=./mocks/mock_gateway_client.go -package=mocks github.com/kazemisoroush/pitstop/internal/fleet GatewayClient

// GatewayClient is how a simulated device hands data to the ingest gateway.
type GatewayClient interface {
	SendTelemetry(ctx context.Context, batch telemetry.Batch) error
	SendMaintenance(ctx context.Context, events []telemetry.MaintenanceEvent) error
}
