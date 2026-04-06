package config

import "os"

type Config struct {
	AppEnv            string
	Port              string
	DatabaseURL       string
	JWTSecret         string
	CORSAllowedOrigin string
	UseSQLite         bool
}

func Load() Config {
	cfg := Config{
		AppEnv:            getEnv("APP_ENV", "development"),
		Port:              getEnv("PORT", "3000"),
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/realworld?sslmode=disable"),
		JWTSecret:         getEnv("JWT_SECRET", "realworld-dev-secret"),
		CORSAllowedOrigin: getEnv("CORS_ALLOWED_ORIGIN", "http://localhost:5173"),
	}

	if getEnv("USE_SQLITE", "") == "true" {
		cfg.UseSQLite = true
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
