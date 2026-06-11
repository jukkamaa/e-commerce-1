package handler

import (
	"net/http" // Status codes.
	"strings"
	"time"     // Cookie expiry.

	"ecommerce/internal/config"  // For environment and cookie settings.
	"ecommerce/internal/service" // Auth service.
	"ecommerce/internal/util"    // Utility functions.

	"github.com/gin-gonic/gin" // Gin.
)

// AuthHandler binds HTTP endpoints to auth service.
// Principle: handler does HTTP parsing/validation and calls service for logic.
type AuthHandler struct {
	cfg     config.Config
	svc     *service.AuthService
	mailSvc service.MailService
}

// NewAuthHandler construcst AuthHandler.
func NewAuthHandler(cfg config.Config, svc *service.AuthService, mailSvc service.MailService) *AuthHandler {
	return &AuthHandler{cfg: cfg, svc: svc, mailSvc: mailSvc}
}

// RegisterRequest is the expected JSON body for register.
type RegisterRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	CaptchaToken string `json:"captchaToken"`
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
		writeError(c, err)
		return
	}

	// Basic validation
	if req.Email == "" || req.Password == "" { // Ensure fields present
		writeError(c, service.ErrValidation)
		return
	}

	// CAPTCHA verification
	if err := util.VerifyReCAPTCHA(h.cfg.RecaptchaSecret, req.CaptchaToken); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CAPTCHA verification failed: " + err.Error()})
		return
	}

	res, err := h.svc.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		writeError(c, err)
		return
	}

	// Dispatch verification email smoothly
	_ = h.svc.SendVerificationEmail(c.Request.Context(), res.UserID, req.Email, h.mailSvc)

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
		writeError(c, err)
		return
	}

	if req.Email == "" || req.Password == "" {
		writeError(c, service.ErrValidation)
		return
	}

	res, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		writeError(c, err)
		return
	}

	if res.MFAPending {
		c.JSON(http.StatusOK, gin.H{
			"mfa_pending": true,
			"mfa_token":   res.MFAToken,
		})
		return
	}

	setRefreshCookie(c, h.cfg, res.RefreshToken, 7*24*time.Hour)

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
	if err != nil || refreshToken == "" {
		writeError(c, service.ErrUnauthorized)
		return
	}

	res, err := h.svc.Refresh(c.Request.Context(), refreshToken) // Rotate refresh and create new access.
	if err != nil {
		writeError(c, service.ErrUnauthorized)
		return
	}

	setRefreshCookie(c, h.cfg, res.RefreshToken, 7*24*time.Hour) // Replace cookie with new refresh token.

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

	// Read Authorization header to blacklist access token on logout.
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			_ = h.svc.BlacklistAccessToken(c.Request.Context(), parts[1])
		}
	}

	clearRefreshCookie(c, h.cfg) // Clear cookie in browser.
	c.JSON(http.StatusOK, gin.H{"status": "logged out"})
}

// Me handles GET /me (protected).
// Principle: reads user_id from JWT middleware context.
func (h *AuthHandler) Me(c *gin.Context) {
	userIDStr, ok := c.Get("user_id") // Get user id set by JWT middleware.
	if !ok {
		writeError(c, service.ErrUnauthorized)
		return
	}
	role, _ := c.Get("role") // Get role from JWT claims.

	user, err := h.svc.GetUser(c.Request.Context(), userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"id":   userIDStr, // Return user id.
			"role": role,      // Return role.
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":           user.ID,
		"email":        user.Email,
		"role":         user.Role,
		"totp_enabled": user.TOTPEnabled,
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
		"refresh_token",                // Cookie name.
		token,                          // Cookie value (raw refresh token).
		int(time.Until(exp).Seconds()), // MaxAge in seconds.
		"/",                            // Path.
		"",                             // Domain (empty = current domain).
		isSecure,                       // Secure flag.
		true,                           // HttpOnly flag.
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

// --- EMAIL FLOWS ---

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	_ = h.svc.ForgotPassword(c.Request.Context(), req.Email, h.mailSvc)

	c.JSON(http.StatusOK, gin.H{"message": "If that email is valid, a reset link was sent."})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	err := h.svc.ResetPassword(c.Request.Context(), req.Token, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password reset successfully"})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var req struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	err := h.svc.VerifyEmail(c.Request.Context(), req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "email verified successfully"})
}

// MFAVerify handles POST /auth/mfa/verify.
func (h *AuthHandler) MFAVerify(c *gin.Context) {
	var req struct {
		MFAToken string `json:"mfa_token" binding:"required"`
		Code     string `json:"code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	res, err := h.svc.VerifyMFA(c.Request.Context(), req.MFAToken, req.Code)
	if err != nil {
		writeError(c, err)
		return
	}

	setRefreshCookie(c, h.cfg, res.RefreshToken, 7*24*time.Hour)

	c.JSON(http.StatusOK, gin.H{
		"access_token": res.AccessToken,
		"user_id":      res.UserID,
		"role":         res.Role,
	})
}

// Setup2FA handles POST /users/2fa/setup (protected).
func (h *AuthHandler) Setup2FA(c *gin.Context) {
	userIDStr, ok := c.Get("user_id")
	if !ok {
		writeError(c, service.ErrUnauthorized)
		return
	}

	user, err := h.svc.GetUser(c.Request.Context(), userIDStr.(string))
	if err != nil {
		writeError(c, err)
		return
	}

	secret, otpauthURL, err := h.svc.Setup2FA(c.Request.Context(), user.ID, user.Email)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"secret":      secret,
		"otpauth_url": otpauthURL,
	})
}

// Verify2FA handles POST /users/2fa/verify (protected).
func (h *AuthHandler) Verify2FA(c *gin.Context) {
	userIDStr, ok := c.Get("user_id")
	if !ok {
		writeError(c, service.ErrUnauthorized)
		return
	}

	var req struct {
		Code string `json:"code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	err := h.svc.Confirm2FA(c.Request.Context(), userIDStr.(string), req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "2FA activated successfully"})
}

// Disable2FA handles POST /users/2fa/disable (protected).
func (h *AuthHandler) Disable2FA(c *gin.Context) {
	userIDStr, ok := c.Get("user_id")
	if !ok {
		writeError(c, service.ErrUnauthorized)
		return
	}

	var req struct {
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	err := h.svc.Disable2FA(c.Request.Context(), userIDStr.(string), req.Password)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "2FA disabled successfully"})
}
