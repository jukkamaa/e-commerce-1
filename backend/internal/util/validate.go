package util

import (
	"regexp"
	"unicode"
)

// Checking for valid email address e.g tester@website.com
var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// IsValidEmail checks email format (simple check, not perfect)
func IsValidEmail(email string) bool {
	return emailRe.MatchString(email)
}

// IsValidPassword checks minimun rules:
// - must include least 1 upper case letter
// - must include least 1 lower case letter
// - must include least 1 number
// - must include least 1 symbol (inluding punctatitons)
// - must be least 8 char long (optionally max 128 char)
func IsValidPassword(pw string) bool {
	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSymbol := false
	hasLength := false

	// Check all conditions in a single loop for efficiency
	for _, char := range pw {
		if unicode.IsUpper(char) { // has uppercase letter
			hasUpper = true
		} else if unicode.IsLower(char) { // has lowercase letter
			hasLower = true
		} else if unicode.IsNumber(char) { // Has numbers
			hasNumber = true
		} else if unicode.IsPunct(char) || unicode.IsSymbol(char) { // Has symbols and punctuations
			hasSymbol = true
		}
	}

	// Is long enough and not too long
	if len(pw) >= 8 && len(pw) <= 128 {
		hasLength = true
	} else {
		hasLength = false
	}

	return hasLength && hasUpper && hasLower && hasNumber && hasSymbol
}
