package ingest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/kazemisoroush/pitstop/internal/httpapi"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// TelemetryController serves every endpoint devices use to hand over readings.
type TelemetryController struct {
	recorder *BatchRecorder
	logger   *slog.Logger
}

// NewTelemetryController builds the ingest endpoints.
func NewTelemetryController(recorder *BatchRecorder, logger *slog.Logger) *TelemetryController {
	return &TelemetryController{recorder: recorder, logger: logger}
}

// Routes exposes the telemetry upload path.
func (controller *TelemetryController) Routes() []httpapi.Route {
	return []httpapi.Route{
		{Method: http.MethodPost, Pattern: "/v1/telemetry", Handler: controller.upload},
	}
}

func (controller *TelemetryController) upload(writer http.ResponseWriter, request *http.Request) {
	var batch telemetry.Batch

	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&batch); err != nil {
		httpapi.WriteError(writer, controller.logger, http.StatusBadRequest, "malformed_body", "the request body is not a telemetry batch")
		return
	}

	result, err := controller.recorder.Record(request.Context(), batch)
	if err != nil {
		if isValidationFailure(err) {
			httpapi.WriteError(writer, controller.logger, http.StatusUnprocessableEntity, "invalid_batch", err.Error())
			return
		}

		controller.logger.Error("record batch", slog.String("device", batch.DeviceIdentifier), slog.String("error", err.Error()))
		httpapi.WriteError(writer, controller.logger, http.StatusBadGateway, "storage_unavailable", "the batch could not be stored")

		return
	}

	httpapi.WriteJSON(writer, controller.logger, http.StatusAccepted, result)
}

func isValidationFailure(err error) bool {
	for _, candidate := range []error{
		telemetry.ErrMissingDeviceIdentifier,
		telemetry.ErrMissingTimestamp,
		telemetry.ErrCoordinateOutOfRange,
		telemetry.ErrEmptyBatch,
		telemetry.ErrBatchTooLarge,
		telemetry.ErrMixedDevices,
		telemetry.ErrUnknownMaintenanceComponent,
		telemetry.ErrUnknownMaintenanceKind,
	} {
		if errors.Is(err, candidate) {
			return true
		}
	}

	return false
}
