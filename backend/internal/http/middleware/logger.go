package middleware

import (
	"log/slog" // Structured logging
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace" // For TraceID extraction
)

// GinLogger logs each HTTP request in JSON format.
// Principle: structured logs are machine-readable and indexable (Loki).
func GinLogger() gin.HandlerFunc {
	// Initialize slog with JSON handler (writes to stdout)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		// Process request
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		rid, _ := c.Get("request_id")

		// Extract TraceID from OTel span
		spanCtx := trace.SpanFromContext(c.Request.Context()).SpanContext()
		traceID := ""
		if spanCtx.HasTraceID() {
			traceID = spanCtx.TraceID().String()
		}

		// Log structured JSON
		logger.Info("request completed",
			"rid", rid,
			"method", method,
			"path", path,
			"status", status,
			"latency", latency.String(),
			"trace_id", traceID, // Link logs to traces!
		)
	}
}
