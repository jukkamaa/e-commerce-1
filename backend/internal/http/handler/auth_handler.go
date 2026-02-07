package handler

import (
	"net/http" // Status codes.
	"time"     // Cookie expiry.

	"ecommerce/internal/config"  // For environment and cookie settings.
	"ecommerce/internal/service" // Auth service.

	"github.com/gin-gonic/gin" // Gin.
)

// AuthHandler binds HTTP endpoints to auth service.
// Principle: handler does HTTP parsing/validation and calls service for logic.
type AuthHandler struct {
	cfg config.Config        // Config for cookie setup.
	svc *service.AuthService // Business logic.
}

// NewAuthHandler construcst AuthHandler.
func NewAuthHandler(cfg config.Config, svc *service.AuthService) *AuthHandler {
	return &AuthHandler{cfg: cfg, svc: svc}
}

// RegisterRequest is the expected JSON body for register.
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest is JSON for login.
type LoginRequest struct {
	Email    string `json:"email"`    // Email.
	Password string `json:"password"` // Password.
}

// Register handles POST /auth/register
// Principle: parse JSON, call service, set refresh cookie, return access token.
func (h *AuthHandler) Register(c *gin.Context) {

	var req RegisterRequest // Create request struct.

	if err := c.ShouldBindJSON(&req); err != nil { // Parse JSON body into struct.
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	// Basic validation
	if req.Email == "" || req.Password == "" { // Ensure fields present
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password required"})
		return
	}

	res, err := h.svc.Register(c.Request.Context(), req.Email, req.Password) // Create user and tokens.
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "register failed"})
		return
	}

	h.setRefreshCookie(c, res.RefreshToken) // Put refresh token into httpOnly cookie.

	// Return access token in JSON (frontend stores it in memory)
	c.JSON(http.StatusCreated, gin.H{
		"access_token": res.AccessToken,
		"user_id":      res.UserID,
		"role":         res.Role,
	})

}

// Login handles POST /auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	if req.Email == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password required"})
		return
	}

	res, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	h.setRefreshCookie(c, res.RefreshToken)

	c.JSON(http.StatusOK, gin.H{
		"access_token": res.AccessToken,
		"user_id":      res.UserID,
		"role":         res.Role,
	})
}

// Refresh handles POST /auth/refresh.
// Principle: read refresh cookie, rotate token, return new access token.
func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token") // Read httpOnly cookie.
	if err != nil || refreshToken == "" {          // If missing...
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing refresh token"})
		return
	}

	res, err := h.svc.Refresh(c.Request.Context(), refreshToken) // Rotate refresh and create new access.
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	h.setRefreshCookie(c, res.RefreshToken) // Replace cookie with new refresh token.

	c.JSON(http.StatusOK, gin.H{
		"access_token": res.AccessToken,
		"user_id":      res.UserID,
		"role":         res.Role,
	})
}

// Logout handles POST /auth/logout.
// Principle: revoke refresh token in DB and clear cookie.
func (h *AuthHandler) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie("refresh_token") // Try reading cookie (may be missing).
	if refreshToken != "" {                      // If present...
		_ = h.svc.Logout(c.Request.Context(), refreshToken) // Revoke token (ignore error for idempotency).
	}

	h.clearRefreshCookie(c) // Clear cookie in browser.
	c.JSON(http.StatusOK, gin.H{"status": "logged out"})
}

// Me handles GET /me (protected).
// Principle: reads user_id from JWT middleware context.
func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id") // Get user id set by JWT middleware.
	role, _ := c.Get("role")      // Get role from JWT claims.

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID, // Return user id.
		"role":    role,   // Return role.
	})
}

// setRefreshCookie stores refresh token in an httpOnly cookie.
// Principle: httpOnly cookies can't be read by JS, reducing XSS risk.
func (h *AuthHandler) setRefreshCookie(c *gin.Context, token string) {
	isSecure := false           // In dev we usually run http, not https.
	if h.cfg.AppEnv == "prod" { // In production you should use HTTPS.
		isSecure = true // Secure cookie only over HTTPS.
	}

	// Set cookie expiration (match DB expiry roughly; DB is source of truth).
	exp := time.Now().Add(7 * 24 * time.Hour) // 7 days from now.

	c.SetCookie(
		"refresh_token",                    // Cookie name.
		token,                              // Cookie value (raw refresh token).
		int(time.Until(exp).Seconds()), 	// MaxAge in seconds.
		"/",                                // Path.
		"",                                 // Domain (empty = current domain).
		isSecure,                           // Secure flag.
		true,                               // HttpOnly flag.
	)
}

// clearRefreshCookie deletes refresh cookie in browser.
func (h *AuthHandler) clearRefreshCookie(c *gin.Context) {
	c.SetCookie(
		"refresh_token",
		"",
		-1, // MaxAge -1 tells browser to delete cookie.
		"/",
		"",
		false,
		true,
	)
}
