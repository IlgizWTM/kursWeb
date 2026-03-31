package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort       int
	DatabaseURL   string
	JWTSecret     string
	JWTAccessTTL  time.Duration
	JWTRefreshTTL time.Duration
	CORSOrigin    string
	SecureCookies bool
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	appPort, _ := strconv.Atoi(getEnv("APP_PORT", "8080"))
	accessTTL, err := time.ParseDuration(getEnv("JWT_ACCESS_TTL", "15m"))
	if err != nil {
		accessTTL = 15 * time.Minute
	}
	refreshTTL, err := time.ParseDuration(getEnv("JWT_REFRESH_TTL", "168h"))
	if err != nil {
		refreshTTL = 168 * time.Hour
	}

	cfg := &Config{
		AppPort:       appPort,
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/gamerant?sslmode=disable"),
		JWTSecret:     getEnv("JWT_SECRET", "your-secret-key-min-32-chars-change-in-production"),
		JWTAccessTTL:  accessTTL,
		JWTRefreshTTL: refreshTTL,
		CORSOrigin:    getEnv("CORS_ORIGIN", "http://localhost:3000"),
		SecureCookies: getEnv("SECURE_COOKIES", "") == "true",
	}

	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
