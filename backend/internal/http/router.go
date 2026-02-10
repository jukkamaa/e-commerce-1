package http

import (
	"ecommerce/internal/config" 			// Needed for environment mode.
	"ecommerce/internal/http/handler" 		// Our handlers (controllers).
	"ecommerce/internal/http/middleware" 	// Our middleware.
	"ecommerce/internal/repo" 				// Data access.
	"ecommerce/internal/service" 			// Business logic.
	"ecommerce/internal/oauth"
	"log"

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

	oauthClient := oauth.NewGoogleOAuthClient(
		cfg.GoogleClientID,
		cfg.GoogleClientSecret,
		cfg.GoogleRedirectURL,
	)

	r := gin.New() // Create a new Gin router without default middleware.

	// Middleware order matters:
	// 1) RequestID -> ensures every request has an ID
	// 2) Logger -> logs with request ID
	// 3) Recovery -> catches panics and returns 500 without crashing process
	r.Use(middleware.RequestID()) // Adds/propagates X-Request-Id header and sets it into context.
	r.Use(middleware.GinLogger()) // Logs method/path/status/latency and request id.
	r.Use(gin.Recovery())         // Recovers from panics and prevents server crash.
	r.Use(middleware.CORS(cfg.WebOrigin)) // Configures Cross-Origin Resource Sharing (CORS) for the frontend origin.


	// -- Repos ---
	productRepo := repo.NewProductRepo(pool) // Repo for catalog.
	userRepo := repo.NewUserRepo(pool)       // Repo for users table.
	tokenRepo := repo.NewTokenRepo(pool)     // Repo for refresh_tokens table.

	oauthRepo := repo.NewOAuthAccountRepo(pool)

	// -- Services ---
	productService := service.NewProductService(productRepo)			// Catalog service.
	authService := service.NewAuthService(cfg, userRepo, tokenRepo)		// Auth service (JWT + bcrypt + refresh rotation)

	tokenSvc := service.NewTokenService(authService)
	oauthSvc := service.NewOAuthService(userRepo, oauthRepo, tokenSvc)


	// --- Handlers ---
	productHandler := handler.NewProductHandler(productService)		// Catalog endpoints.
	authHandler := handler.NewAuthHandler(cfg, authService)			// Auth endpoints.

	googleHandler := handler.NewGoogleAuthHandler(cfg, oauthClient, oauthSvc)

	// --- Public routes ---

	// Health endpoint: verifies server + DB are alive.
	r.GET("/healthz", handler.Healthz(pool)) // Returns {status:"ok"} or unhealthy if DB down.

	// Metrics endpoint: Prometheus scrapes this.
	r.GET("/metrics", gin.WrapH(promhttp.Handler())) // Wraps standard net/http handler into Gin.

	// Catalog
	r.GET("/products", productHandler.List)				// Public list products.
	r.GET("/products/:id", productHandler.GetByID)		// Public product detail.

	// Auth
	r.GET("/auth/google/start", googleHandler.Start)
	r.GET("/auth/google/callback", googleHandler.Callback)

	r.POST("/auth/register", authHandler.Register)		// Register new user.
	r.POST("/auth/login", authHandler.Login)			// Login user.
	r.POST("/auth/refresh", authHandler.Refresh)		// Get new access token using refresh cookie
	r.POST("/auth/logout", authHandler.Logout)			// Logout (revoke refresh token)

	// --- Protected routes group ---
	protected := r.Group("/")							// Create new group for protected endpoints.
	protected.Use(middleware.JWTAuth(cfg))				// Apply JWT middleware to all endpoints in this group
	protected.GET("/me", authHandler.Me)				// Example protected endpoint.

	log.Printf(
	"Google OAuth config: client_id=%q redirect=%q",
	cfg.GoogleClientID,
	cfg.GoogleRedirectURL,
)


	return r // Return configured router.
}
