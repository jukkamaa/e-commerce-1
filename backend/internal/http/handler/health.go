package handler

import (
	"context" // For timeout context.
	"net/http" // For status codes.
	"time" // For timeout durations.

	"github.com/gin-gonic/gin" // Gin handler types.
	"github.com/jackc/pgx/v5/pgxpool" // DB pool type for ping.
)

// Healtz returns an HTTP handler that checks DB connectivity.
// Principle: /healthz should be fast, simple, and reliable.
func Healthz(pool *pgxpool.Pool) gin.HandlerFunc {

	return func(c *gin.Context) { // This runs per request
	
		// Create a short timeout context to avoid hanging if DB is stuck.
		ctx, cancel := context.WithTimeout(c.Request.Context(), 1*time.Second)
		defer cancel() // Always cancel to free timer resources.

		// Ping database to confirm connection is alive
		if err := pool.Ping(ctx); err != nil {

			// If DB is down, return 503 to signal unhealthy service.
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "db": "down"})
			return // Stop handler execution.
		}

		// IF DB is OK, return success response.
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}