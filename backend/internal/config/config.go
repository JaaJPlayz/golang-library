package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port            string
	DatabaseURL     string
	LogLevel        string
	DBMaxConns      int32
	AutoMigrate     bool
	ShutdownTimeout int // seconds
}

func Load() (Config, error) {
	cfg := Config{
		Port:            envOr("PORT", "8080"),
		DatabaseURL:     envOr("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/library?sslmode=disable"),
		LogLevel:        envOr("LOG_LEVEL", "info"),
		DBMaxConns:      10,
		AutoMigrate:     false,
		ShutdownTimeout: 10,
	}

	if raw := os.Getenv("DB_MAX_CONNS"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || parsed < 1 {
			return Config{}, fmt.Errorf("DB_MAX_CONNS must be a positive integer")
		}
		cfg.DBMaxConns = int32(parsed)
	}

	if raw := os.Getenv("AUTO_MIGRATE"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("AUTO_MIGRATE must be true or false")
		}
		cfg.AutoMigrate = parsed
	}

	if raw := os.Getenv("SHUTDOWN_TIMEOUT_SECONDS"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT_SECONDS must be a positive integer")
		}
		cfg.ShutdownTimeout = parsed
	}

	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
