package config

import (
	"os" // Used to read environment variables.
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

	WebOrigin	string	// Frontend origin

	CookieSecure   bool   // Whether cookies should be sent over HTTPS only.
	CookieSameSite string // SameSite policy for cookies (e.g. "lax", "strict", "none").

}

// Load reads environment variables and returns Config with defaults.
// Principle: centralize env parsing so other packages don't touch os.Getenv directly.
func Load() Config {
	return Config{
		AppEnv:  getEnv("APP_ENV", "dev"),   // Read APP_ENV or default "dev".
		APIPort: getEnv("API_PORT", "8080"), // Read API_PORT or default "8080".

		DBHost:     getEnv("DB_HOST", "postgres"),        // Use "postgres" (docker service name) by default.
		DBName:     getEnv("POSTGRES_DB", "app"),          // Read DB name from env used by Postgres container.
		DBUser:     getEnv("POSTGRES_USER", "app"),        // Read DB user.
		DBPassword: getEnv("POSTGRES_PASSWORD", "app"),    // Read DB password.
		DBPort:     getEnv("POSTGRES_PORT", "5432"),       // Read DB port.
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),       // In dev, disable SSL for simplicity.

		JWTAccessSecret:  getEnv("JWT_ACCESS_SECRET", "dev_access_secret_change_me"),   // Dev default (change later).
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", "dev_refresh_secret_change_me"), // Dev default (change later).

		WebOrigin:      getEnv("WEB_ORIGIN", "http://localhost:3000"), // Frontend origin for CORS.

		CookieSecure:   getEnv("COOKIE_SECURE", "false") == "true",   // Set true for HTTPS-only cookies.
		CookieSameSite: getEnv("COOKIE_SAMESITE", "lax"),             // SameSite policy for cookies.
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
