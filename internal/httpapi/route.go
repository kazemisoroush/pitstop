package httpapi

import "net/http"

// Route binds one method and pattern to the handler that serves it.
type Route struct {
	Method  string
	Pattern string
	Handler http.HandlerFunc
}

// Controller groups the routes for one resource.
type Controller interface {
	Routes() []Route
}

// DefaultPublicPaths are the operational endpoints that never carry an api key.
func DefaultPublicPaths() []string {
	return []string{"/healthz", "/readyz", "/metrics"}
}
