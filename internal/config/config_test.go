package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_USER", "postgres")
	t.Setenv("DB_PASSWORD", "p@ss word")
	t.Setenv("DB_NAME", "gin_demo")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Database.Port != 5432 {
		t.Fatalf("Database.Port = %d, want 5432", cfg.Database.Port)
	}
	if !strings.Contains(cfg.Database.DSN(), "p%40ss%20word") {
		t.Fatalf("DSN() does not URL-encode the password: %s", cfg.Database.DSN())
	}
}

func TestLoadRequiresDatabaseEnvironment(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want missing environment error")
	}
}
