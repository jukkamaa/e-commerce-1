package handler

import (
	"net/http"
	"time"

	"ecommerce/internal/config"
	"github.com/gin-gonic/gin"
)

// setRefreshCookie sets the refresh token cookie consistently everywhere.
func setRefreshCookie(c *gin.Context, cfg config.Config, token string, maxAge time.Duration) {

	c.SetSameSite(parseSameSite(cfg.CookieSameSite))

	c.SetCookie(
		"refresh_token",		// name
		token,					// value
		int(maxAge.Seconds()),	// maxAge in seconds
		"/",					// path
		"",						// domain (empty = current)
		cfg.CookieSecure,		// secure
		true,					// httpOnly
	)
}

// clearRefreshCookie deletes the refresh token cookie.
func clearRefreshCookie(c *gin.Context, cfg config.Config) {

	c.SetSameSite(parseSameSite(cfg.CookieSameSite))

	c.SetCookie(
		"refresh_token",		// name
		"",						// value
		-1,						// maxAge. negative = delete
		"/",					// path
		"",						// domain (empty = current)
		cfg.CookieSecure,		// secure
		true,					// httpOnly
	)
}

// parseSameSite maps string config to http.SameSite value
func parseSameSite(v string) http.SameSite{

	switch v {
		case "none":
			return http.SameSiteNoneMode
		case "strict":
			return http.SameSiteStrictMode
		default:
			return http.SameSiteLaxMode
	}
}