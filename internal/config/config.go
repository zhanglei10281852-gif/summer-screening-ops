package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Address, DatabaseURL       string
	SessionTTL, WorkerInterval time.Duration
}

func Load() Config {
	ttl := durationEnv("SESSION_TTL", 12*time.Hour)
	interval := durationEnv("WORKER_INTERVAL", 2*time.Second)
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		db = "./data/screening.db"
	}
	return Config{Address: addr, DatabaseURL: db, SessionTTL: ttl, WorkerInterval: interval}
}
func durationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return d
}
func IntEnv(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return n
}
