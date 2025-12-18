package shutdown

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Handler manages graceful shutdown of services
type Handler struct {
	logger   *slog.Logger
	timeout  time.Duration
	handlers []ShutdownFunc
}

// ShutdownFunc is a function that handles shutdown
type ShutdownFunc func(ctx context.Context) error

// New creates a new shutdown handler
func New(logger *slog.Logger, timeout time.Duration) *Handler {
	return &Handler{
		logger:   logger,
		timeout:  timeout,
		handlers: make([]ShutdownFunc, 0),
	}
}

// Register registers a shutdown handler
func (h *Handler) Register(fn ShutdownFunc) {
	h.handlers = append(h.handlers, fn)
}

// RegisterHTTPServer registers an HTTP server for shutdown
func (h *Handler) RegisterHTTPServer(server *http.Server) {
	h.Register(func(ctx context.Context) error {
		h.logger.Info("Shutting down HTTP server", "addr", server.Addr)
		return server.Shutdown(ctx)
	})
}

// Wait blocks until a shutdown signal is received
func (h *Handler) Wait() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	h.logger.Info("Received signal, starting graceful shutdown", "signal", sig)

	// Create a context with timeout for shutdown operations
	ctx, cancel := context.WithTimeout(context.Background(), h.timeout)
	defer cancel()

	// Call all shutdown handlers
	for i, handler := range h.handlers {
		if err := handler(ctx); err != nil {
			h.logger.Error("Error during shutdown", "handler_index", i, "error", err)
		}
	}

	h.logger.Info("Graceful shutdown completed")
}

// WaitWithContext is like Wait but uses a provided context
func (h *Handler) WaitWithContext(ctx context.Context) error {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigChan:
		h.logger.Info("Received signal, starting graceful shutdown", "signal", sig)

		// Create a context with timeout for shutdown operations
		shutdownCtx, cancel := context.WithTimeout(context.Background(), h.timeout)
		defer cancel()

		var errs []error
		for i, handler := range h.handlers {
			if err := handler(shutdownCtx); err != nil {
				h.logger.Error("Error during shutdown", "handler_index", i, "error", err)
				errs = append(errs, fmt.Errorf("handler %d: %w", i, err))
			}
		}

		if len(errs) > 0 {
			return fmt.Errorf("shutdown errors occurred")
		}

		h.logger.Info("Graceful shutdown completed")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
