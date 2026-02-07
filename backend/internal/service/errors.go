package service

import "errors"

// Sentinel errors: typed "categories" of failure.
// Principle: handlers map these to correct HTTP status codes.
var (
	ErrInvalidCredentials 	= errors.New("invalid credentials")
	ErrEmailAlreadyExists 	= errors.New("email already exists")
	ErrValidation			= errors.New("validation error")
	ErrUnauthorized			= errors.New("unauthorized")
)