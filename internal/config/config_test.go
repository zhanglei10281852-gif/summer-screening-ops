package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	for _, key := range []string{"ADDR", "DATABASE_URL", "SESSION_TTL", "WORKER_INTERVAL"} {
		t.Setenv(key, "")
	}
	cfg := Load()
	if cfg.Address != ":8080" || cfg.DatabaseURL == "" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.SessionTTL != 12*time.Hour || cfg.WorkerInterval != 2*time.Second {
		t.Fatalf("unexpected durations: %+v", cfg)
	}
}

func TestLoadEnvironment(t *testing.T) {
	t.Setenv("ADDR", "127.0.0.1:9191")
	t.Setenv("DATABASE_URL", "tmp.db")
	t.Setenv("SESSION_TTL", "3h")
	t.Setenv("WORKER_INTERVAL", "250ms")
	cfg := Load()
	if cfg.Address != "127.0.0.1:9191" || cfg.DatabaseURL != "tmp.db" {
		t.Fatal(cfg)
	}
	if cfg.SessionTTL != 3*time.Hour || cfg.WorkerInterval != 250*time.Millisecond {
		t.Fatal(cfg)
	}
}

func TestInvalidEnvironmentUsesFallback(t *testing.T) {
	t.Setenv("SESSION_TTL", "n/a")
	t.Setenv("WORKER_INTERVAL", "-bad")
	t.Setenv("ADDR", "")
	t.Setenv("DATABASE_URL", "")
	cfg := Load()
	if cfg.SessionTTL <= 0 || cfg.WorkerInterval <= 0 {
		t.Fatal(cfg)
	}
	if _, err := os.Stat(cfg.DatabaseURL); err == nil {
		t.Log("database path already exists")
	}
}

func TestIntEnv(t *testing.T) {
	t.Setenv("LIMIT", "42")
	if IntEnv("LIMIT", 1) != 42 {
		t.Fatal("integer was not parsed")
	}
	t.Setenv("LIMIT", "bad")
	if IntEnv("LIMIT", 7) != 7 {
		t.Fatal("invalid integer fallback failed")
	}
}
