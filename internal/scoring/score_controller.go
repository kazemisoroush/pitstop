package scoring

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/kazemisoroush/pitstop/internal/httpapi"
	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// ScoreRequest is the window of readings a caller wants a verdict on.
type ScoreRequest struct {
	Readings []telemetry.Reading `json:"readings"`
}

// ScoreController serves every endpoint that answers how healthy a vehicle is.
type ScoreController struct {
	scorer *HealthScorer
	logger *slog.Logger
}

// NewScoreController builds the scoring endpoints.
func NewScoreController(scorer *HealthScorer, logger *slog.Logger) *ScoreController {
	return &ScoreController{scorer: scorer, logger: logger}
}

// Routes exposes the scoring and model version paths.
func (controller *ScoreController) Routes() []httpapi.Route {
	return []httpapi.Route{
		{Method: http.MethodPost, Pattern: "/v1/score", Handler: controller.score},
		{Method: http.MethodGet, Pattern: "/v1/model", Handler: controller.model},
	}
}

func (controller *ScoreController) score(writer http.ResponseWriter, request *http.Request) {
	var payload ScoreRequest

	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		httpapi.WriteError(writer, controller.logger, http.StatusBadRequest, "malformed_body", "the request body is not a scoring window")
		return
	}

	assessment, err := controller.scorer.Assess(payload.Readings)
	if err != nil {
		switch {
		case errors.Is(err, ErrModelNotLoaded):
			httpapi.WriteError(writer, controller.logger, http.StatusServiceUnavailable, "model_unavailable", "no model has been promoted yet")
		case errors.Is(err, ErrEmptyWindow), errors.Is(err, ErrWindowTooShort), errors.Is(err, ErrMixedDevices):
			httpapi.WriteError(writer, controller.logger, http.StatusUnprocessableEntity, "invalid_window", err.Error())
		default:
			controller.logger.Error("assess device", slog.String("error", err.Error()))
			httpapi.WriteError(writer, controller.logger, http.StatusInternalServerError, "scoring_failed", "the window could not be scored")
		}

		return
	}

	httpapi.WriteJSON(writer, controller.logger, http.StatusOK, assessment)
}

func (controller *ScoreController) model(writer http.ResponseWriter, _ *http.Request) {
	version := controller.scorer.LoadedVersion()
	if version == "" {
		httpapi.WriteError(writer, controller.logger, http.StatusServiceUnavailable, "model_unavailable", "no model has been promoted yet")
		return
	}

	httpapi.WriteJSON(writer, controller.logger, http.StatusOK, map[string]string{"version": version})
}
