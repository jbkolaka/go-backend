package main

import (
	"authentication_service/internal/config"
	"os"
	"testing"
)

func TestMain(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping main test in short mode")
	}
	t.Log("Main function compiles successfully")
}

func TestMainWithEnvironment(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("APP_ENV", "test")
	os.Setenv("DB_PATH", ":memory:")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("APP_ENV")
		os.Unsetenv("DB_PATH")
	}()

	cfg := config.LoadConfig()
	if cfg.Port != "9090" {
		t.Errorf("Expected port 9090, got %s", cfg.Port)
	}
}
