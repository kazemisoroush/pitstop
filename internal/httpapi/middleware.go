package httpapi

import "net/http"

// Middleware wraps a handler with behaviour that runs around every request.
type Middleware interface {
	Wrap(next http.Handler) http.Handler
}
