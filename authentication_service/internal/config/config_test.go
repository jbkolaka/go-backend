package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	t.Run("load config with environment variables", func(t *testing.T) {
		os.Setenv("PORT", "9090")
		os.Setenv("APP_ENV", "test")
		os.Setenv("DB_PATH", "./test.db")
		os.Setenv("JWT_SECRET", "test-secret")
		os.Setenv("JWT_ACCESS_EXPIRY", "1h")
		os.Setenv("JWT_REFRESH_EXPIRY", "24h")
		os.Setenv("JWT_ISSUER", "test-issuer")
		defer func() {
			os.Unsetenv("PORT")
			os.Unsetenv("APP_ENV")
			os.Unsetenv("DB_PATH")
			os.Unsetenv("JWT_SECRET")
			os.Unsetenv("JWT_ACCESS_EXPIRY")
			os.Unsetenv("JWT_REFRESH_EXPIRY")
			os.Unsetenv("JWT_ISSUER")
		}()

		cfg := LoadConfig()
		if cfg.Port != "9090" {
			t.Errorf("Expected port 9090, got %s", cfg.Port)
		}
		if cfg.AppEnv != "test" {
			t.Errorf("Expected app env test, got %s", cfg.AppEnv)
		}
		if cfg.DBPath != "./test.db" {
			t.Errorf("Expected db path ./test.db, got %s", cfg.DBPath)
		}
		if cfg.JWT.SecretKey != "test-secret" {
			t.Errorf("Expected secret test-secret, got %s", cfg.JWT.SecretKey)
		}
	})

	t.Run("load config with default values", func(t *testing.T) {
		cfg := LoadConfig()
		if cfg.Port == "" {
			t.Error("Expected default port, got empty")
		}
		if cfg.AppEnv == "" {
			t.Error("Expected default app env, got empty")
		}
		if cfg.DBPath == "" {
			t.Error("Expected default db path, got empty")
		}
	})

	t.Run("parse duration correctly", func(t *testing.T) {
		duration := parseDuration("5h")
		if duration != 5*time.Hour {
			t.Errorf("Expected 5h, got %v", duration)
		}
	})

	t.Run("parse duration with invalid value", func(t *testing.T) {
		duration := parseDuration("invalid")
		if duration != 24*time.Hour {
			t.Errorf("Expected default 24h, got %v", duration)
		}
	})
}

func TestGetEnv(t *testing.T) {
	t.Run("get existing environment variable", func(t *testing.T) {
		os.Setenv("TEST_KEY", "test_value")
		defer os.Unsetenv("TEST_KEY")

		value := getEnv("TEST_KEY", "default")
		if value != "test_value" {
			t.Errorf("Expected test_value, got %s", value)
		}
	})

	t.Run("get non-existing environment variable", func(t *testing.T) {
		value := getEnv("NON_EXISTENT_KEY", "default")
		if value != "default" {
			t.Errorf("Expected default, got %s", value)
		}
	})
}
