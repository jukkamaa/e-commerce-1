package util

import (
	"crypto/rand" // Cryptographically secure randomness.
	"crypto/sha256" // Secure hashing for token storage.
	"encoding/base64" // Encode random bytes into string.
	"encoding/hex" // Encode hash into hex string.
)

// NewRefreshToken creates a random refresh token string.
// Principle: refresh token must be unguessable (use crypto/rand).
func NewRefreshToken() (string, error) {
	b := make([]byte, 32) // 32 bytes => 256 bits of entropy (strong enough).
	_, err := rand.Read(b) // Fill with secure random bytes.
	if err != nil { // If randomness fails, return error.
		return "", err
	}
	// Use URL-safe base64 (no + or /) so it fits cookies easily.
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken hashes token for storing in DB.
// Principle: DB stores hash; if DB leaks, attackers can't directly use refresh tokens.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token)) // Compute SHA256 hash bytes.
	return hex.EncodeToString(sum[:])    // Convert bytes to hex string.
}