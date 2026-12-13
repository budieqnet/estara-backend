package platform

import (
	"fmt"
	"os"
	"time"
)

// Config holds application configuration read from environment variables (12-factor).
type Config struct {
	AppEnv      string
	AppVersion  string
	HTTPAddr    string
	ReadTimeout time.Duration
	DBDSN       string
	DBMaxOpen   int
	DBMaxIdle   int
	DBMaxLife   time.Duration
	SecretKey   []byte
	TokenTTL    time.Duration
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		AppVersion:  getEnv("APP_VERSION", "0.1.0"),
		HTTPAddr:    getEnv("HTTP_ADDR", ":8080"),
		ReadTimeout: mustDuration(getEnv("HTTP_READ_TIMEOUT", "10s")),
		DBDSN:       getEnv("DB_DSN", ""),
		DBMaxOpen:   mustAtoi(getEnv("DB_MAX_OPEN", "25")),
		DBMaxIdle:   mustAtoi(getEnv("DB_MAX_IDLE", "5")),
		DBMaxLife:   mustDuration(getEnv("DB_MAX_LIFE", "30m")),
		SecretKey:   []byte(getEnv("APP_SECRET", "change-me-in-production")),
		TokenTTL:    mustDuration(getEnv("TOKEN_TTL", "24h")),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		panic("platform: invalid duration " + s + ": " + err.Error())
	}
	return d
}

func mustAtoi(s string) int {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil {
		panic("platform: invalid integer " + s + ": " + err.Error())
	}
	return n
}
