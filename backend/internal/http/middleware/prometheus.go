package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// httpDuration tracks latency of all HTTP requests processed by Gin router
	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "Duration of HTTP requests in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"path", "method", "status"})
)

// Prometheus records elapsed duration of HTTP requests for Prometheus scraping
func Prometheus() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		path := c.FullPath()
		if path == "" {
			path = "unknown"
		}

		// Ignore monitoring health check and metric scrapes to keep dashboards clean
		if path == "/healthz" || path == "/metrics" {
			return
		}

		method := c.Request.Method
		status := strconv.Itoa(c.Writer.Status())

		// Record observation in histogram vector
		httpDuration.WithLabelValues(path, method, status).Observe(time.Since(start).Seconds())
	}
}
