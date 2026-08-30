package httpapi

import (
	"fmt"
	"net/http"
)

// Router turns controllers and middleware into one handler.
type Router struct {
	multiplexer *http.ServeMux
	middlewares []Middleware
}

// NewRouter mounts every controller behind every middleware, outermost first.
func NewRouter(middlewares []Middleware, controllers ...Controller) *Router {
	multiplexer := http.NewServeMux()

	for _, controller := range controllers {
		for _, route := range controller.Routes() {
			multiplexer.HandleFunc(fmt.Sprintf("%s %s", route.Method, route.Pattern), route.Handler)
		}
	}

	return &Router{multiplexer: multiplexer, middlewares: middlewares}
}

// Handle mounts an extra handler that is not owned by a controller.
func (router *Router) Handle(pattern string, handler http.Handler) {
	router.multiplexer.Handle(pattern, handler)
}

// ServeHTTP dispatches the request through the middleware chain.
func (router *Router) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	var handler http.Handler = router.multiplexer

	for index := len(router.middlewares) - 1; index >= 0; index-- {
		handler = router.middlewares[index].Wrap(handler)
	}

	handler.ServeHTTP(writer, request)
}
