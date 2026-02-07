package util

import (
	"golang.org/x/crypto/bcrypt" // Bcrypt hashing algorithm.
)

// HashPassword converts a plain password into a bcrypt hash.
// Principle: we never store raw passwords, only hashes.
func HashPassword(plain string) (string, error) {
	// bcrypt.DefaultCost is a reasonable baseline cost for dev/prod (can be tuned).
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost) // Make hash.
	if err != nil { // If hashing fails, return error.
		return "", err
	}
	return string(hashBytes), nil // Convert hash bytes to string.
}

// CheckPassword verifies a password against a bcrypt hash.
// Principle: login checks compare(plain, hash) safely.
func CheckPassword(hash string, plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) // Returns nil if match, error if mismatch.
}