package httpapi

import "net/http"

// BodyLimitMiddleware caps how much any client can send in one request.
type BodyLimitMiddleware struct {
	maximumBytes int64
}

// NewBodyLimitMiddleware builds the request size cap.
func NewBodyLimitMiddleware(maximumBytes int64) *BodyLimitMiddleware {
	return &BodyLimitMiddleware{maximumBytes: maximumBytes}
}

// Wrap replaces the request body with one that stops at the cap.
func (middleware *BodyLimitMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		request.Body = http.MaxBytesReader(writer, request.Body, middleware.maximumBytes)

		next.ServeHTTP(writer, request)
	})
}
