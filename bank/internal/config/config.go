package config

import (
	"fmt"
	"github.com/kelseyhightower/envconfig"
)

// AppConfig holds environment-driven configuration values.
// Fields are annotated for envconfig. Defaults are provided for an easy start.
type AppConfig struct {
	// HTTP server address, e.g. ":8080"
	HTTPAddr string `envconfig:"HTTP_ADDR" default:":8080"`

	// SQLite database file path. ":memory:" for in-memory.
	DBPath string `envconfig:"DB_PATH" default:"bank.sqlite"`
}

// Load reads configuration from environment variables.
func Load() (AppConfig, error) {
	var cfg AppConfig
	if err := envconfig.Process("BANK", &cfg); err != nil {
		return AppConfig{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}