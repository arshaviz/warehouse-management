package config

import (
	"os"
	"time"
)

// Config holds all runtime configuration, sourced from environment variables.
type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string // empty = caching disabled
	JWTSecret   string
	JWTExpiry   time.Duration
}

func Load() Config {
	return Config{
		Port:        env("PORT", "8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://warehouse:warehouse@localhost:5432/warehouse?sslmode=disable"),
		RedisURL:    os.Getenv("REDIS_URL"),
		JWTSecret:   env("JWT_SECRET", "dev-secret-change-me"),
		JWTExpiry:   parseDuration(env("JWT_EXPIRY", "24h")),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 24 * time.Hour
	}
	return d
}
