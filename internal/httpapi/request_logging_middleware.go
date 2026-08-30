package httpapi

import (
	"log/slog"
	"net/http"
	"time"
)

// RequestLoggingMiddleware writes one structured line per request.
type RequestLoggingMiddleware struct {
	logger *slog.Logger
	clock  func() time.Time
}

// NewRequestLoggingMiddleware builds the request logger.
func NewRequestLoggingMiddleware(logger *slog.Logger) *RequestLoggingMiddleware {
	return &RequestLoggingMiddleware{logger: logger, clock: time.Now}
}

// Wrap logs the method, route, status and duration of every request.
func (middleware *RequestLoggingMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		startedAt := middleware.clock()
		recorder := NewStatusRecorder(writer)

		next.ServeHTTP(recorder, request)

		middleware.logger.Info("request served",
			slog.String("method", request.Method),
			slog.String("path", request.URL.Path),
			slog.String("route", request.Pattern),
			slog.Int("status", recorder.Status()),
			slog.Int("bytes", recorder.ByteCount()),
			slog.Duration("duration", middleware.clock().Sub(startedAt)),
		)
	})
}
