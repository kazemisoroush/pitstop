package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Server runs one HTTP listener and shuts it down without dropping in-flight requests.
type Server struct {
	httpServer      *http.Server
	logger          *slog.Logger
	shutdownTimeout time.Duration
}

// NewServer builds the listener for one service.
func NewServer(address string, handler http.Handler, logger *slog.Logger, readTimeout time.Duration, writeTimeout time.Duration, shutdownTimeout time.Duration) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:              address,
			Handler:           handler,
			ReadTimeout:       readTimeout,
			WriteTimeout:      writeTimeout,
			ReadHeaderTimeout: readTimeout,
		},
		logger:          logger,
		shutdownTimeout: shutdownTimeout,
	}
}

// Run serves until the context is cancelled, then drains in-flight requests.
func (server *Server) Run(ctx context.Context) error {
	listenFailed := make(chan error, 1)

	go func() {
		server.logger.Info("listening", slog.String("address", server.httpServer.Addr))

		if err := server.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			listenFailed <- fmt.Errorf("listen on %q: %w", server.httpServer.Addr, err)
		}

		close(listenFailed)
	}()

	select {
	case err := <-listenFailed:
		if err != nil {
			return err
		}

		return nil

	case <-ctx.Done():
		server.logger.Info("shutting down", slog.Duration("timeout", server.shutdownTimeout))

		shutdownContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), server.shutdownTimeout)
		defer cancel()

		if err := server.httpServer.Shutdown(shutdownContext); err != nil {
			return fmt.Errorf("shut down %q: %w", server.httpServer.Addr, err)
		}

		return nil
	}
}
