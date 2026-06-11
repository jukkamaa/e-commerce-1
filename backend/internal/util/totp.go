package util

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

// GenerateTOTPSecret generates a secure random Base32 encoded string.
func GenerateTOTPSecret() (string, error) {
	b := make([]byte, 20) // 160 bits is standard for TOTP
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

// GenerateTOTPCode generates the TOTP code for a given secret at a specific time step.
func GenerateTOTPCode(secret string, timeStep int64) (string, error) {
	secret = strings.ToUpper(strings.TrimSpace(secret))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		// Try standard decoding if no-padding decode fails
		key, err = base32.StdEncoding.DecodeString(secret)
		if err != nil {
			return "", err
		}
	}

	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(timeStep))

	h := hmac.New(sha1.New, key)
	h.Write(buf)
	sum := h.Sum(nil)

	offset := sum[len(sum)-1] & 0xf
	code := (int32(sum[offset])&0x7f)<<24 |
		(int32(sum[offset+1])&0xff)<<16 |
		(int32(sum[offset+2])&0xff)<<8 |
		(int32(sum[offset+3])&0xff)

	code = code % 1000000
	return fmt.Sprintf("%06d", code), nil
}

// VerifyTOTPCode checks if the given code is valid for the secret.
// It checks current step, and step -1 / +1 to allow clock drift.
func VerifyTOTPCode(secret string, code string) bool {
	if len(code) != 6 {
		return false
	}
	currentTime := time.Now().Unix()
	currentStep := currentTime / 30

	// Check current step, step -1, and step +1 for drift tolerance
	for _, step := range []int64{currentStep, currentStep - 1, currentStep + 1} {
		expectedCode, err := GenerateTOTPCode(secret, step)
		if err == nil && expectedCode == code {
			return true
		}
	}
	return false
}
