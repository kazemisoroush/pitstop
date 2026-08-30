package httpapi

import (
	"context"
	"log/slog"
	"net/http"
)

// ReadinessProbe reports whether a dependency is usable right now.
type ReadinessProbe func(ctx context.Context) error

// HealthController serves the liveness and readiness endpoints.
type HealthController struct {
	logger  *slog.Logger
	version string
	probes  map[string]ReadinessProbe
}

// NewHealthController builds the health endpoints for one service.
func NewHealthController(logger *slog.Logger, version string, probes map[string]ReadinessProbe) *HealthController {
	return &HealthController{logger: logger, version: version, probes: probes}
}

// Routes exposes the liveness and readiness paths.
func (controller *HealthController) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Pattern: "/healthz", Handler: controller.live},
		{Method: http.MethodGet, Pattern: "/readyz", Handler: controller.ready},
	}
}

func (controller *HealthController) live(writer http.ResponseWriter, _ *http.Request) {
	WriteJSON(writer, controller.logger, http.StatusOK, map[string]string{"status": "alive", "version": controller.version})
}

func (controller *HealthController) ready(writer http.ResponseWriter, request *http.Request) {
	failures := make(map[string]string)

	for name, probe := range controller.probes {
		if err := probe(request.Context()); err != nil {
			failures[name] = err.Error()
		}
	}

	if len(failures) > 0 {
		WriteJSON(writer, controller.logger, http.StatusServiceUnavailable, map[string]any{"status": "unready", "checks": failures})
		return
	}

	WriteJSON(writer, controller.logger, http.StatusOK, map[string]string{"status": "ready", "version": controller.version})
}
