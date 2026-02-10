package service

import (
	"context"

	"ecommerce/internal/repo"
)

/*
OAuthService handles business logic for OAuth logins.
It converts external identity into a local user session.
*/
type OAuthService struct {
	users   *repo.UserRepo
	oauth   *repo.OAuthAccountRepo
	tokens  *TokenService // reuse existing token issuing logic
}

/*
NewOAuthService wires dependencies.
*/
func NewOAuthService(
	users *repo.UserRepo,
	oauth *repo.OAuthAccountRepo,
	tokens *TokenService,
) *OAuthService {
	return &OAuthService{users: users, oauth: oauth, tokens: tokens}
}

/*
LoginWithGoogle performs "login or register" flow:
1) If google account already linked -> login
2) Else if email exists -> link google to existing user.
3) Else -> create new user + link
*/
func (s *OAuthService) LoginWithGoogle(
	ctx context.Context,
	googleID string,
	email string,
	name string,
) (*AuthResult, error) {

	// 1) Already linked?
	userID, err := s.oauth.FindUserIDByProvider(ctx, "google", googleID)
	if err == nil {
		user, err := s.users.GetByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		return s.tokens.Issue(ctx, user.ID, user.Role)
	}

	// 2) Email exists? -> lin
	user, err := s.users.GetByEmail(ctx, email)
	if err == nil {
		if err := s.oauth.Create(ctx, user.ID, "google", googleID); err != nil {
			return nil, err
		}
		return s.tokens.Issue(ctx, user.ID, user.Role)
	}

	// 3) New user
	userID, err = s.users.Create(ctx, email, nil, "user")
	if err != nil {
		return nil, err
	}

	if err := s.oauth.Create(ctx, userID, "google", googleID); err != nil {
		return nil, err
	}

	return s.tokens.Issue(ctx, userID, "user")

}