package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"taskmanager/internal/config"
	"taskmanager/internal/constants"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		constants.EnvAppPort,
		constants.EnvGinMode,
		constants.EnvDatabaseURL,
		constants.EnvJWTSecret,
		constants.EnvJWTAccessTTL,
		constants.EnvJWTRefreshTTL,
	} {
		t.Setenv(key, "")
	}
}

func TestLoadDefaultsWithoutConfigFile(t *testing.T) {
	clearConfigEnv(t)
	t.Chdir(t.TempDir())

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected Load to succeed without config.yml, got %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %q", cfg.Port)
	}
	if cfg.GinMode != "release" {
		t.Fatalf("expected default gin_mode release, got %q", cfg.GinMode)
	}
}

func TestLoadFromYAMLAndEnvOverrides(t *testing.T) {
	clearConfigEnv(t)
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

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Port != "9090" || cfg.GinMode != "debug" || cfg.JWTSecret != "yaml-secret" {
		t.Fatalf("unexpected YAML config values: %+v", cfg)
	}

	t.Setenv(constants.EnvAppPort, "7070")
	t.Setenv(constants.EnvDatabaseURL, "postgres://env:env@localhost:5432/env_db")

	cfg, err = config.Load()
	if err != nil {
		t.Fatalf("Load with env overrides failed: %v", err)
	}
	if cfg.Port != "7070" {
		t.Fatalf("expected APP_PORT override 7070, got %q", cfg.Port)
	}
	if cfg.DatabaseURL != "postgres://env:env@localhost:5432/env_db" {
		t.Fatalf("expected DATABASE_URL override, got %q", cfg.DatabaseURL)
	}
	if cfg.JWTAccessTTL != "10m" || cfg.JWTRefreshTTL != "24h" {
		t.Fatalf("expected YAML TTLs to remain intact, got %+v", cfg)
	}
}

func TestLoadFromDotEnvFile(t *testing.T) {
	clearConfigEnv(t)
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
	_ = os.Unsetenv(constants.EnvAppPort)

	dotEnv := constants.EnvAppPort + "=8181\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(dotEnv), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Port != "8181" {
		t.Fatalf("expected port 8181 from .env, got %q", cfg.Port)
	}
}

func TestLoadInvalidYAMLReturnsError(t *testing.T) {
	clearConfigEnv(t)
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
