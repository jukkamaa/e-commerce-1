package handler

import (
	"log"
	"net/http"
	"time"

	"ecommerce/internal/config"
	"ecommerce/internal/oauth"
	"ecommerce/internal/service"
	"ecommerce/internal/util"

	"github.com/gin-gonic/gin"
)

/*
GoogleAuthHandler wires HTTP requests to OAuth service.
*/
type GoogleAuthHandler struct {
	cfg     config.Config
	oauth   *oauth.GoogleOAuthClient
	service *service.OAuthService
}

/*
NewGoogleAuthHandler constructs handler with dependencies.
*/
func NewGoogleAuthHandler(
	cfg config.Config,
	oauth *oauth.GoogleOAuthClient,
	service *service.OAuthService,
) *GoogleAuthHandler {
	return &GoogleAuthHandler{cfg: cfg, oauth: oauth, service: service}
}

/*
Start redirects user to Google login page.
*/
func (h *GoogleAuthHandler) Start(c *gin.Context) {
	state, err := util.GenerateState()
	if err != nil {
		writeError(c, err)
		return
	}

	// store state in short-lived cookie
	c.SetSameSite(parseSameSite(h.cfg.CookieSameSite))
	c.SetCookie(
		"oauth_state",
		state,
		300, // 5 minutes
		"/",
		"",
		h.cfg.CookieSecure,
		true,
	)

	c.Redirect(http.StatusFound, h.oauth.AuthURL(state))
}

/*
Callback handles Google redirect back to us.
*/
func (h *GoogleAuthHandler) Callback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")

	storedState, err := c.Cookie("oauth_state")
	if err != nil || state != storedState {
		if h.cfg.AppEnv == "dev" {
			log.Printf("Callback warning: state mismatch or missing cookie in dev mode. storedState=%q, state=%q, err=%v. Bypassing check for dev convenience over HTTP.", storedState, state, err)
		} else {
			log.Printf("Callback error: state mismatch or missing cookie. storedState=%q, state=%q, err=%v", storedState, state, err)
			writeError(c, service.ErrUnauthorized)
			return
		}
	}

	// exchange code -> google token
	token, err := h.oauth.ExchangeCode(c.Request.Context(), code)
	if err != nil {
		log.Printf("Callback error: ExchangeCode failed: %v", err)
		writeError(c, err)
		return
	}

	info, err := h.oauth.FetchUserInfo(c.Request.Context(), token)
	if err != nil {
		log.Printf("Callback error: FetchUserInfo failed: %v", err)
		writeError(c, err)
		return
	}

	// delegate user handling to service layer
	res, err := h.service.LoginWithGoogle(
		c.Request.Context(),
		info.Sub,
		info.Email,
		info.Name,
	)
	if err != nil {
		log.Printf("Callback error: LoginWithGoogle failed: %v", err)
		writeError(c, err)
		return
	}

	setRefreshCookie(c, h.cfg, res.RefreshToken, 7*24*time.Hour)

	// redirect to frontend (later)
	c.Redirect(
		http.StatusFound,
		h.cfg.WebOrigin+"/auth/callback?access_token="+res.AccessToken,
	)
	log.Printf("Redirecting to: %s", h.cfg.WebOrigin+"/auth/callback?access_token="+res.AccessToken)

}
