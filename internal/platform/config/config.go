package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr, DSN, JWTSecret, AppURL, UploadDir string
	JWTMinutes                              int
	// Pool + observability knobs.
	DBMaxOpenConns   int
	DBMaxIdleConns   int
	CacheTTLSeconds  int
	RateLimitPerMin  int
	RateLimitBurst   int
}

func Load() (Config, error) {
	_ = godotenv.Load()
	c := Config{Addr: env("HTTP_ADDR", ":8080"), DSN: os.Getenv("DB_DSN"), JWTSecret: os.Getenv("JWT_SECRET"), AppURL: strings.TrimRight(env("APP_URL", "http://localhost:8080"), "/"), UploadDir: env("UPLOAD_DIR", "./storage/app/public"), JWTMinutes: 60,
		DBMaxOpenConns: 20, DBMaxIdleConns: 10, CacheTTLSeconds: 300, RateLimitPerMin: 120, RateLimitBurst: 40}
	if n, err := strconv.Atoi(env("JWT_TTL_MINUTES", "60")); err == nil && n > 0 {
		c.JWTMinutes = n
	}
	if n, err := strconv.Atoi(env("DB_MAX_OPEN_CONNS", "20")); err == nil && n > 0 {
		c.DBMaxOpenConns = n
	}
	if n, err := strconv.Atoi(env("DB_MAX_IDLE_CONNS", "10")); err == nil && n > 0 {
		c.DBMaxIdleConns = n
	}
	if n, err := strconv.Atoi(env("CACHE_TTL_SECONDS", "300")); err == nil && n > 0 {
		c.CacheTTLSeconds = n
	}
	if n, err := strconv.Atoi(env("RATE_LIMIT_PER_MIN", "120")); err == nil {
		c.RateLimitPerMin = n
	}
	if n, err := strconv.Atoi(env("RATE_LIMIT_BURST", "40")); err == nil && n > 0 {
		c.RateLimitBurst = n
	}
	if c.DSN == "" || len(c.JWTSecret) < 32 {
		return c, errors.New("DB_DSN and strong JWT_SECRET (>=32 chars) required")
	}
	return c, nil
}
func env(k, d string) string {
	if s := os.Getenv(k); s != "" {
		return s
	}
	return d
}
