package ingest

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/kazemisoroush/pitstop/internal/httpapi"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// MaintenanceRequest is the batch of events a workshop or device reports.
type MaintenanceRequest struct {
	Events []telemetry.MaintenanceEvent `json:"events"`
}

// MaintenanceController serves every endpoint that records what was replaced and why.
type MaintenanceController struct {
	recorder *MaintenanceRecorder
	logger   *slog.Logger
}

// NewMaintenanceController builds the maintenance event endpoints.
func NewMaintenanceController(recorder *MaintenanceRecorder, logger *slog.Logger) *MaintenanceController {
	return &MaintenanceController{recorder: recorder, logger: logger}
}

// Routes exposes the maintenance event path.
func (controller *MaintenanceController) Routes() []httpapi.Route {
	return []httpapi.Route{
		{Method: http.MethodPost, Pattern: "/v1/events", Handler: controller.upload},
	}
}

func (controller *MaintenanceController) upload(writer http.ResponseWriter, request *http.Request) {
	var payload MaintenanceRequest

	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		httpapi.WriteError(writer, controller.logger, http.StatusBadRequest, "malformed_body", "the request body is not a maintenance batch")
		return
	}

	result, err := controller.recorder.Record(request.Context(), payload.Events)
	if err != nil {
		if isValidationFailure(err) {
			httpapi.WriteError(writer, controller.logger, http.StatusUnprocessableEntity, "invalid_events", err.Error())
			return
		}

		controller.logger.Error("record maintenance events", slog.String("error", err.Error()))
		httpapi.WriteError(writer, controller.logger, http.StatusBadGateway, "storage_unavailable", "the events could not be stored")

		return
	}

	httpapi.WriteJSON(writer, controller.logger, http.StatusAccepted, result)
}
