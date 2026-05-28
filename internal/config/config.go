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

	AuthBaseURL      string
	AuthIssuer       string
	AuthAudience     []string
	AuthJWKSCacheTTL time.Duration

	PostgresHost     string
	PostgresPort     int
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string

	RedisAddr string

	CORSOrigins []string

	DefaultTaxRate  float64
	DefaultCurrency string
}

// Load reads .env (best-effort) then populates Config from the
// environment. Missing required fields return an error so the binary
// fails fast at boot rather than misbehaving at request time.
func Load() (*Config, error) {
	_ = godotenv.Load() // .env is optional in prod

	cfg := &Config{
		HTTPAddr:         getenv("HTTP_ADDR", ":8095"),
		AuthBaseURL:      getenv("AUTH_BASE_URL", "http://localhost:8085"),
		AuthIssuer:       getenv("AUTH_ISSUER", "auth-service"),
		PostgresHost:     getenv("POSTGRES_HOST", "localhost"),
		PostgresUser:     getenv("POSTGRES_USER", "kasir"),
		PostgresPassword: getenv("POSTGRES_PASSWORD", "kasir"),
		PostgresDB:       getenv("POSTGRES_DB", "kasir"),
		RedisAddr:        getenv("REDIS_ADDR", "localhost:6381"),
		DefaultCurrency:  getenv("DEFAULT_CURRENCY", "IDR"),
	}

	cfg.AuthAudience = splitCSV(getenv("AUTH_AUDIENCE", "kasir,internal-services"))

	port, err := strconv.Atoi(getenv("POSTGRES_PORT", "5434"))
	if err != nil {
		return nil, fmt.Errorf("POSTGRES_PORT: %w", err)
	}
	cfg.PostgresPort = port

	cacheTTL, err := time.ParseDuration(getenv("AUTH_JWKS_CACHE_TTL", "5m"))
	if err != nil {
		return nil, fmt.Errorf("AUTH_JWKS_CACHE_TTL: %w", err)
	}
	cfg.AuthJWKSCacheTTL = cacheTTL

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

	if cfg.AuthBaseURL == "" {
		return nil, fmt.Errorf("AUTH_BASE_URL is required")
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

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
