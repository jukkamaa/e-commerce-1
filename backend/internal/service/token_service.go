package service

import (
	"context"
)

/*
TokenService issues access + refresh tokens.
This is shared by password auth and OAuth.
Prevents doubling the code and keeps architecture clean.
*/
type TokenService struct {
	auth *AuthService
}

func NewTokenService(auth *AuthService) *TokenService {
	return &TokenService{auth: auth}
}

func (s *TokenService) Issue(
	ctx context.Context,
	userID string,
	role string,
) (*AuthResult, error) {
	return s.auth.issueTokens(ctx, userID, role)
}