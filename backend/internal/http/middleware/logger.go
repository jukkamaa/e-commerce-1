package middleware

import (
	"log"  // Logging to stdout.
	"time" // Duration measurement.

	"github.com/gin-gonic/gin" // Gin context.
)

// GinLogger logs each HTTP request.
// Principle: a minimal structured log line with request_id helps debugging.
func GinLogger() gin.HandlerFunc {

	return func(c *gin.Context) { // This function runs for each request.
		
		start := time.Now()         // Record start time for latency calculation.
		path := c.Request.URL.Path  // Capture URL path.
		method := c.Request.Method  // Capture HTTP method.

		c.Next() // Execute the next middleware/handler (the actual request processing).

		latency := time.Since(start) // Calculate total time spent handling request.
		status := c.Writer.Status()  // Read HTTP status code written by handler.
		rid, _ := c.Get("request_id") // Retrieve request_id from context (set by RequestID middleware).

		// Print a single log line with important fields.
		log.Printf("rid=%v method=%s path=%s status=%d latency=%s",
			rid,               // Request correlation id.
			method,            // HTTP method.
			path,              // URL path.
			status,            // Response status code.
			latency.String(),  // Human-readable latency.
		)
	}
}
