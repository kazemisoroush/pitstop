package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/kazemisoroush/pitstop/internal/observability"
)

const unmatchedRoute = "unmatched"

// MetricsMiddleware counts and times every request by matched route.
type MetricsMiddleware struct {
	metrics *observability.Metrics
	clock   func() time.Time
}

// NewMetricsMiddleware builds the request metrics recorder.
func NewMetricsMiddleware(metrics *observability.Metrics) *MetricsMiddleware {
	return &MetricsMiddleware{metrics: metrics, clock: time.Now}
}

// Wrap records the request against the route pattern, never the raw path.
func (middleware *MetricsMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		startedAt := middleware.clock()
		recorder := NewStatusRecorder(writer)

		next.ServeHTTP(recorder, request)

		route := request.Pattern
		if route == "" {
			route = unmatchedRoute
		}

		middleware.metrics.HTTPRequestsTotal.WithLabelValues(route, request.Method, strconv.Itoa(recorder.Status())).Inc()
		middleware.metrics.HTTPRequestDuration.WithLabelValues(route, request.Method).Observe(middleware.clock().Sub(startedAt).Seconds())
	})
}
