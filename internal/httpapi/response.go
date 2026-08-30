package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ErrorBody is the single error shape every endpoint returns.
type ErrorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// WriteJSON renders the payload and status, logging a failed write rather than panicking.
func WriteJSON(writer http.ResponseWriter, logger *slog.Logger, status int, payload any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)

	if payload == nil {
		return
	}

	if err := json.NewEncoder(writer).Encode(payload); err != nil {
		logger.Error("write response body", slog.String("error", err.Error()))
	}
}

// WriteError renders the standard error body.
func WriteError(writer http.ResponseWriter, logger *slog.Logger, status int, code string, message string) {
	WriteJSON(writer, logger, status, ErrorBody{Error: code, Message: message})
}
