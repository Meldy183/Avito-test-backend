package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNew_FromEnv_MissingFile(t *testing.T) {
	t.Setenv("SERVER_PORT", "9090")

	cfg, err := New("/nonexistent/config.yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
}

func TestNew_Defaults(t *testing.T) {
	cfg, err := New("/nonexistent/config.yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Server.Port == 0 {
		t.Error("expected default port")
	}
	if cfg.DB.Host == "" {
		t.Error("expected default DB host")
	}
}

func TestNew_WithFile(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("env: prod\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := New(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Env != "prod" {
		t.Errorf("expected env prod, got %s", cfg.Env)
	}
}

func TestDBConfig_DSN(t *testing.T) {
	c := DBConfig{
		Host: "localhost", Port: 5432, User: "user",
		Password: "pass", Name: "db", SSLMode: "disable",
	}
	dsn := c.DSN()
	expected := "postgres://user:pass@localhost:5432/db?sslmode=disable"
	if dsn != expected {
		t.Errorf("DSN = %q, want %q", dsn, expected)
	}
}
