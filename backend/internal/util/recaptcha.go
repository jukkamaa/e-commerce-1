package util

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ReCAPTCHAResponse represents the JSON response from Google's reCAPTCHA verification API.
type ReCAPTCHAResponse struct {
	Success     bool     `json:"success"`
	ChallengeTS string   `json:"challenge_ts"`
	Hostname    string   `json:"hostname"`
	ErrorCodes  []string `json:"error-codes"`
}

// VerifyReCAPTCHA calls the Google reCAPTCHA API to verify the token.
// Secret is the RECAPTCHA_SECRET from the environment.
// Token is the client-side reCAPTCHA response token.
func VerifyReCAPTCHA(secret, token string) error {
	if secret == "" {
		// If no secret is configured, we might bypass for local dev, or fail strictly.
		// For this project, we assume it's mandatory if enabled, but we can allow empty in dev.
		fmt.Println("Warning: RECAPTCHA_SECRET is not set, skipping verification")
		return nil
	}

	if token == "" {
		return fmt.Errorf("captcha token is missing")
	}

	apiURL := "https://www.google.com/recaptcha/api/siteverify"

	// Using x-www-form-urlencoded
	data := url.Values{}
	data.Set("secret", secret)
	data.Set("response", token)

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("POST", apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create recaptcha request: %w", err)
	}

	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute recaptcha request: %w", err)
	}
	defer resp.Body.Close()

	var result ReCAPTCHAResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to parse recaptcha response: %w", err)
	}

	if !result.Success {
		return fmt.Errorf("recaptcha validation failed: %v", result.ErrorCodes)
	}

	return nil
}
