package middleware

import (
	"github.com/gin-gonic/gin" // Gin context and middleware type.
	"github.com/google/uuid"   // Generates UUIDs for request IDs.
)

// RequestID ensures every request has a unique correlation ID.
// Principle: helps trace a single request through logs/metrics/traces.
func RequestID() gin.HandlerFunc {

	return func(c *gin.Context) { // Gin calls this function for each request.

		rid := c.GetHeader("X-Request-Id") // Try to read existing request id header.
		if rid == "" {                    // If client didn't send it...
			rid = uuid.NewString()        // ...generate a new UUID string.
		}
		
		c.Writer.Header().Set("X-Request-Id", rid) // Put request id back into response headers.
		c.Set("request_id", rid)                   // Store request id into Gin context for other middleware/handlers.
		c.Next()                                   // Continue to the next middleware/handler in the chain.
	}
}
