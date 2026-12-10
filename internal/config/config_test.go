package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"taskmanager/internal/config"
	"taskmanager/internal/constants"
)

func TestLoadWithoutConfigFileReturnsEmptyConfig(t *testing.T) {
	t.Setenv(constants.EnvAppPort, "7070")
	t.Chdir(t.TempDir())

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected Load to succeed without config.yml, got %v", err)
	}
	if cfg.Port != "" || cfg.GinMode != "" {
		t.Fatalf("expected empty values without config.yml, got %+v", cfg)
	}
}

func TestLoadFromYAMLOnly(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	yamlContent := `
port: "9090"
gin_mode: "debug"
database_url: "postgres://yaml:yaml@localhost:5432/yaml_db"
jwt_secret: "yaml-secret"
jwt_access_ttl: "10m"
jwt_refresh_ttl: "24h"
`
	if err := os.WriteFile(filepath.Join(dir, constants.ConfigFile), []byte(yamlContent), 0o600); err != nil {
		t.Fatalf("failed to write config.yml: %v", err)
	}
	t.Setenv(constants.EnvAppPort, "7070")
	t.Setenv(constants.EnvDatabaseURL, "postgres://env:env@localhost:5432/env_db")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Port != "9090" || cfg.GinMode != "debug" || cfg.DatabaseURL != "postgres://yaml:yaml@localhost:5432/yaml_db" || cfg.JWTSecret != "yaml-secret" {
		t.Fatalf("unexpected YAML config values: %+v", cfg)
	}
	if cfg.JWTAccessTTL != "10m" || cfg.JWTRefreshTTL != "24h" {
		t.Fatalf("expected YAML TTL values, got %+v", cfg)
	}
}

func TestLoadIgnoresDotEnvFile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	prevPort, hadPort := os.LookupEnv(constants.EnvAppPort)
	t.Cleanup(func() {
		if hadPort {
			_ = os.Setenv(constants.EnvAppPort, prevPort)
		} else {
			_ = os.Unsetenv(constants.EnvAppPort)
		}
	})
	if err := os.Unsetenv(constants.EnvAppPort); err != nil {
		t.Fatalf("failed to unset APP_PORT: %v", err)
	}

	dotEnv := constants.EnvAppPort + "=8181\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(dotEnv), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Port != "" {
		t.Fatalf("expected .env to be ignored, got port %q", cfg.Port)
	}
}

func TestLoadInvalidYAMLReturnsError(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	if err := os.WriteFile(filepath.Join(dir, constants.ConfigFile), []byte("port: [unclosed"), 0o600); err != nil {
		t.Fatalf("failed to write invalid config.yml: %v", err)
	}

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), constants.ErrorConfigLoadFailed) {
		t.Fatalf("expected error containing %q, got %v", constants.ErrorConfigLoadFailed, err)
	}
}
