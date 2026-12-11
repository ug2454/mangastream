package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	// Server
	Host string
	Port int
	Env  string // "development" | "production"

	// Database — optional; if empty, mock store is used
	DatabaseURL string

	// Session
	SessionDuration int // hours; default 720 (30 days)

	// Security
	TLSEnabled bool
}

func Load() (*Config, error) {
	cfg := &Config{
		Host:            getEnv("HOST", "localhost"),
		Port:            getEnvInt("PORT", 8080),
		Env:             getEnv("APP_ENV", "development"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		SessionDuration: getEnvInt("SESSION_DURATION_HOURS", 720),
		TLSEnabled:      getEnv("APP_ENV", "development") == "production",
	}

	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("invalid PORT: %d", cfg.Port)
	}
	if cfg.SessionDuration < 1 {
		return nil, fmt.Errorf("SESSION_DURATION_HOURS must be >= 1")
	}

	return cfg, nil
}

func (c *Config) IsDevelopment() bool { return c.Env == "development" }
func (c *Config) IsProduction() bool  { return c.Env == "production" }
func (c *Config) Addr() string        { return fmt.Sprintf("%s:%d", c.Host, c.Port) }

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return fallback
}
