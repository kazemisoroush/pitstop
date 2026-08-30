package httpapi

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// ErrorHandlingMiddleware turns a panic into a logged five hundred instead of a dropped connection.
type ErrorHandlingMiddleware struct {
	logger *slog.Logger
}

// NewErrorHandlingMiddleware builds the outermost middleware in the chain.
func NewErrorHandlingMiddleware(logger *slog.Logger) *ErrorHandlingMiddleware {
	return &ErrorHandlingMiddleware{logger: logger}
}

// Wrap recovers any panic raised further down the chain.
func (middleware *ErrorHandlingMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			middleware.logger.Error("recovered from panic",
				slog.Any("panic", recovered),
				slog.String("path", request.URL.Path),
				slog.String("stack", string(debug.Stack())),
			)

			WriteError(writer, middleware.logger, http.StatusInternalServerError, "internal_error", "the request could not be completed")
		}()

		next.ServeHTTP(writer, request)
	})
}
