package config

import (
	"errors"
	"fmt"
	"os"

	"taskmanager/internal/constants"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Port          string
	GinMode       string
	DatabaseURL   string
	JWTSecret     string
	JWTAccessTTL  string
	JWTRefreshTTL string
}

type fileConfig struct {
	Port          string `yaml:"port"`
	GinMode       string `yaml:"gin_mode"`
	DatabaseURL   string `yaml:"database_url"`
	JWTSecret     string `yaml:"jwt_secret"`
	JWTAccessTTL  string `yaml:"jwt_access_ttl"`
	JWTRefreshTTL string `yaml:"jwt_refresh_ttl"`
}

func Load() (Config, error) {
	yamlCfg, err := readYAMLConfig()
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", constants.ErrorConfigLoadFailed, err)
	}

	return Config{
		Port:          yamlCfg.Port,
		GinMode:       yamlCfg.GinMode,
		DatabaseURL:   yamlCfg.DatabaseURL,
		JWTSecret:     yamlCfg.JWTSecret,
		JWTAccessTTL:  yamlCfg.JWTAccessTTL,
		JWTRefreshTTL: yamlCfg.JWTRefreshTTL,
	}, nil
}

func readYAMLConfig() (fileConfig, error) {
	data, err := os.ReadFile(constants.ConfigFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fileConfig{}, nil
		}
		return fileConfig{}, err
	}

	var cfg fileConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fileConfig{}, err
	}

	return cfg, nil
}
