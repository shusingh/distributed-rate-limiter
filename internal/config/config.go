package config

import (
	"os"
	"strconv"
)

type Config struct {
	RedisAddr       string
	RedisPassword   string
	RedisDB         int
	WindowMS        int64
	MaxRequests     int64
	ServerPort      string
}

func Load() Config {
	return Config{
		RedisAddr:     envOrDefault("REDIS_ADDR", "localhost:6379"),
		RedisPassword: envOrDefault("REDIS_PASSWORD", ""),
		RedisDB:       envIntOrDefault("REDIS_DB", 0),
		WindowMS:      envInt64OrDefault("RATE_LIMIT_WINDOW_MS", 60000),
		MaxRequests:   envInt64OrDefault("RATE_LIMIT_MAX_REQUESTS", 20),
		ServerPort:    envOrDefault("SERVER_PORT", "8081"),
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envInt64OrDefault(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
