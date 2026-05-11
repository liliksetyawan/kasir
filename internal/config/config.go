// Package config loads runtime configuration from the environment.
// Auto-reads from .env (via godotenv) so dev setup is "cp .env.example
// .env && make run" — no flags, no manual exports.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr string

	JWTSecret string
	JWTTTL    time.Duration

	PostgresHost     string
	PostgresPort     int
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string

	RedisAddr string

	CORSOrigins []string

	DefaultTaxRate float64
	DefaultCurrency string
}

// Load reads .env (best-effort) then populates Config from the
// environment. Missing required fields return an error so the binary
// fails fast at boot rather than misbehaving at request time.
func Load() (*Config, error) {
	_ = godotenv.Load() // .env is optional in prod

	cfg := &Config{
		HTTPAddr:        getenv("HTTP_ADDR", ":8095"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		PostgresHost:    getenv("POSTGRES_HOST", "localhost"),
		PostgresUser:    getenv("POSTGRES_USER", "kasir"),
		PostgresPassword: getenv("POSTGRES_PASSWORD", "kasir"),
		PostgresDB:      getenv("POSTGRES_DB", "kasir"),
		RedisAddr:       getenv("REDIS_ADDR", "localhost:6381"),
		DefaultCurrency: getenv("DEFAULT_CURRENCY", "IDR"),
	}

	port, err := strconv.Atoi(getenv("POSTGRES_PORT", "5434"))
	if err != nil {
		return nil, fmt.Errorf("POSTGRES_PORT: %w", err)
	}
	cfg.PostgresPort = port

	ttl, err := time.ParseDuration(getenv("JWT_TTL", "24h"))
	if err != nil {
		return nil, fmt.Errorf("JWT_TTL: %w", err)
	}
	cfg.JWTTTL = ttl

	rate, err := strconv.ParseFloat(getenv("DEFAULT_TAX_RATE", "11"), 64)
	if err != nil {
		return nil, fmt.Errorf("DEFAULT_TAX_RATE: %w", err)
	}
	cfg.DefaultTaxRate = rate

	for _, o := range strings.Split(getenv("CORS_ORIGINS", ""), ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, o)
		}
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	return cfg, nil
}

// PostgresDSN returns the libpq-style connection string the pgx pool wants.
func (c *Config) PostgresDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		c.PostgresUser, c.PostgresPassword, c.PostgresHost, c.PostgresPort, c.PostgresDB)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
