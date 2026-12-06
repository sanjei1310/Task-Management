package config

import (
	"os"
	"strings"
)

// Config holds runtime configuration for the TaskFlow API server.
type Config struct {
	Port           string
	DBPath         string
	GinMode        string
	AllowedOrigins string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		DBPath:         getEnv("DB_PATH", "./data/taskflow.db"),
		GinMode:        getEnv("GIN_MODE", "debug"),
		AllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "*"),
	}
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
