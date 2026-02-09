package util

import (
	"crypto/rand"
	"encoding/base64"
)

/*
GenerateState creates a cryptographically random string.
This prevents CSRF attacks in OAuth.
*/
func GenerateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}