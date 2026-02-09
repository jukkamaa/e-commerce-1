package oauth

import (
	"context"
	"encoding/json"
	// "net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

/*
GoogleOAuthClient is responsible ONLY for talking to Google.
It does NOT know anything about users, DB, or JWT.
*/
type GoogleOAuthClient struct {
	config *oauth2.Config
}

/*
NewGoogleOAuthClient creates OAuth configuration.
This is static configuration, not request-specific.
*/
func NewGoogleOAuthClient(
	clientID 		string,
	clientSecret	string,
	redirectURL		string,
) *GoogleOAuthClient {

	return &GoogleOAuthClient{
		config: &oauth2.Config{
			ClientID:		clientID,
			ClientSecret:	clientSecret,
			RedirectURL:	redirectURL,
			Scopes:			[]string{"openid", "email", "profile"},
			Endpoint:		google.Endpoint,
		},
	}
}

/*
AuthURL builds the Google login URL.
state is used to protect against CSRF attacks.
*/
func (g *GoogleOAuthClient) AuthURL(state string) string {
	return g.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

/*
ExchangeCode exchanges authorization code for Google tokens.
*/
func (g *GoogleOAuthClient) ExchangeCode(
	ctx context.Context,
	code string,
) (*oauth2.Token, error) {

	return g.config.Exchange(ctx, code)
}

/*
FetchUserInfo fetches user identity from Google.
*/
func (g *GoogleOAuthClient ) FetchUserInfo(
	ctx context.Context,
	token *oauth2.Token,
) (*GoogleUserInfo, error) {

	client := g.config.Client(ctx, token)

	resp, err := client.Get("https://openidconnect.googleapis.com/v1/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var info GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	return &info, nil
}

/*
GoogleUserInfo represents Google's identity payload.
*/
type GoogleUserInfo struct {
	Sub   string `json:"sub"`   // Google user ID
	Email string `json:"email"`
	Name  string `json:"name"`
}