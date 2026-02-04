package http

import (
	"ecommerce/internal/config" 			// Needed for environment mode.
	"ecommerce/internal/http/handler" 		// Our handlers (controllers).
	"ecommerce/internal/http/middleware" 	// Our middleware.
	"ecommerce/internal/repo" 				// Data access.
	"ecommerce/internal/service" 			// Business logic.

	"github.com/gin-gonic/gin" 				// Gin framework.
	"github.com/jackc/pgx/v5/pgxpool" 		// DB pool type.
	"github.com/prometheus/client_golang/prometheus/promhttp" // Prometheus metrics handler.
)

// NewRouter wires middleware + routes + dependencies into a Gin engine.
// Principle: build the dependency graph once at startup, not per request.
func NewRouter(cfg config.Config, pool *pgxpool.Pool) *gin.Engine {
	
	// Switch Gin to release mode in production for performance and reduced logging.
	if cfg.AppEnv == "prod" {        // If environment is production...
		gin.SetMode(gin.ReleaseMode) // ...set Gin to release mode.
	}

	r := gin.New() // Create a new Gin router without default middleware.

	// Middleware order matters:
	// 1) RequestID -> ensures every request has an ID
	// 2) Logger -> logs with request ID
	// 3) Recovery -> catches panics and returns 500 without crashing process
	r.Use(middleware.RequestID()) // Adds/propagates X-Request-Id header and sets it into context.
	r.Use(middleware.GinLogger()) // Logs method/path/status/latency and request id.
	r.Use(gin.Recovery())         // Recovers from panics and prevents server crash.

	// Build dependencies for products module:
	productRepo := repo.NewProductRepo(pool) // Repo uses DB pool to run SQL.
	productService := service.NewProductService(productRepo) // Service uses repo to implement use-cases.
	productHandler := handler.NewProductHandler(productService) // Handler uses service to produce HTTP responses.

	// Health endpoint: verifies server + DB are alive.
	r.GET("/healthz", handler.Healthz(pool)) // Returns {status:"ok"} or unhealthy if DB down.

	// Metrics endpoint: Prometheus scrapes this.
	r.GET("/metrics", gin.WrapH(promhttp.Handler())) // Wraps standard net/http handler into Gin.

	// Product endpoints:
	r.GET("/products", productHandler.List)          // List products (with optional limit query).
	r.GET("/products/:id", productHandler.GetByID)   // Get product by ID.

	return r // Return configured router.
}
