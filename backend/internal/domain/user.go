package domain

import "time"

// User represents a user in our system.
// Principle: domain models describe "what exists" in our business world.
type User struct {
	ID				string		`json:"id"`					// UUID as string (easy for JSON)
	Email			string		`json:"email"`				// Unique user email.
	PasswordHash	*string		`json:"-"`					// Stored hash (never expose in JSON)
	Role			string		`json:"role"`				// Role string (e.g user/admin)
	IsEmailVerified	bool		`json:"is_email_verified"`	// Verification status
	TOTPEnabled     bool        `json:"totp_enabled"`       // Two-factor authentication status
	CreatedAt		time.Time	`json:"created_at"`			// Created timestamp
	UpdatedAt		time.Time	`json:"updated_at"`			// Updated timestamp
}