package config

import (
	"os" // Used to read environment variables.
	"log"
)

// Config groups all runtime configuration needed by the application.
// Principle: One struct keeps configuration explicit and easy to pass around.
type Config struct {

	AppEnv  string // "dev" or "prod" etc.
	APIPort string // API port to listen on (e.g. 8080).

	DBHost     string // Postgres hostname inside docker network (e.g. "postgres").
	DBName     string // Database name.
	DBUser     string // Database user.
	DBPassword string // Database password.
	DBPort     string // Database port (usually 5432).
	DBSSLMode  string // sslmode (disable in dev).

	JWTAccessSecret  string // Secret used to sign JWT access tokens.
	JWTRefreshSecret string // Secret used to sign JWT refresh tokens.

	WebOrigin string	// Frontend origin

	CookieSecure   bool   // Whether cookies should be sent over HTTPS only.
	CookieSameSite string // SameSite policy for cookies (e.g. "lax", "strict", "none").

	GoogleClientID     string // Client ID for Google OAuth.
	GoogleClientSecret string // Client secret for Google OAuth.
	GoogleRedirectURL  string // Redirect URL for Google OAuth callback.

	RecaptchaSecret string // Google reCAPTCHA secret key

	SMTPHost string // SMTP Hostname
	SMTPPort string // SMTP Port
	SMTPFrom string // SMTP From email

	TOTPEncryptionKey string // Encryption key for TOTP secrets
}

// Load reads environment variables and returns Config with defaults.
// Principle: centralize env parsing so other packages don't touch os.Getenv directly.
func Load() Config {
	return Config{
		AppEnv:  getEnv("APP_ENV", "dev"),   // Read APP_ENV or default "dev".
		APIPort: getEnv("API_PORT", "8080"), // Read API_PORT or default "8080".

		DBHost:     getEnv("DB_HOST", "postgres"),      // Use "postgres" (docker service name) by default.
		DBName:     mustEnv("POSTGRES_DB"),             // Read DB name from env used by Postgres container.
		DBUser:     mustEnv("POSTGRES_USER"),           // Read DB user.
		DBPassword: mustEnv("POSTGRES_PASSWORD"),       // Read DB password.
		DBPort:     getEnv("POSTGRES_PORT", "5432"),    // Read DB port.
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),    // In dev, disable SSL for simplicity.

		JWTAccessSecret:  mustEnv("JWT_ACCESS_SECRET"),   // Required access secret
		JWTRefreshSecret: mustEnv("JWT_REFRESH_SECRET"), // Required refresh secret

		//WebOrigin: getEnv("WEB_ORIGIN", "http://localhost:3000"), // Frontend origin for CORS.
		WebOrigin: mustEnv("WEB_ORIGIN"),

		CookieSecure:   getEnv("COOKIE_SECURE", "false") == "true", // Set true for HTTPS-only cookies.
		CookieSameSite: getEnv("COOKIE_SAMESITE", "lax"),           // SameSite policy for cookies.


		GoogleClientID:     mustEnv("GOOGLE_OAUTH_CLIENT_ID"),     // Required Google OAuth Client ID.
		GoogleClientSecret: mustEnv("GOOGLE_OAUTH_CLIENT_SECRET"), // Required Google OAuth Client Secret.
		GoogleRedirectURL:  mustEnv("GOOGLE_OAUTH_REDIRECT_URL"),  // Required Google OAuth Redirect URL.

		RecaptchaSecret: getEnv("RECAPTCHA_SECRET", ""), // Required in prod, optional in dev depending on setup.

		SMTPHost: getEnv("SMTP_HOST", "mailpit"),
		SMTPPort: getEnv("SMTP_PORT", "1025"),
		SMTPFrom: getEnv("SMTP_FROM", "noreply@example.com"),

		TOTPEncryptionKey: getEnv("TOTP_ENCRYPTION_KEY", ""),
	}
}

// getEnv returns env value if present, otherwise returns fallback.
// Principle: keeps Load() clean and avoids repeated boilerplate.
func getEnv(key, fallback string) string {
	v := os.Getenv(key) // Read environment variable by key.
	if v == "" {        // If not set (empty), use fallback.
		return fallback // Return the default.
	}
	return v // Return actual env var value.
}

// mustEnv ensures that env is presents, if not backend won't start and the error is printed right away.
func mustEnv(key string) string {
	value := os.Getenv(key) // Read environment variable by key.
	if value == "" {        // If not set (empty), the application cannot proceed.
		log.Fatalf("missing required env var: %s", key) // Terminate program with error message.
	}
	return value // Return required env var value.
}
