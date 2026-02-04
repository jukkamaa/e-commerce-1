package http

import (
	"net/http" // Provides http.Server and timeout fields.
	"time"     // Used to specify durations.

	"ecommerce/internal/config" // Read port from config.
)

// NewServer builds an http.Server with timeouts.
// Principle: timeouts protect your server from slowloris attacks and stuck clients.
func NewServer(cfg config.Config, handler http.Handler) *http.Server {

	return &http.Server{
		Addr: ":" + cfg.APIPort, // Listen on configured port.
		Handler: handler,        // Use Gin router as the handler.

		ReadHeaderTimeout: 5 * time.Second, // Max time to read request headers.
		ReadTimeout:       15 * time.Second, // Max time to read entire request.
		WriteTimeout:      15 * time.Second, // Max time to write response.
		IdleTimeout:       60 * time.Second, // Keep-alive idle timeout.
	}
	
}
