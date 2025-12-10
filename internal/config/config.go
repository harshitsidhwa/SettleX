package config

import (
	"os"
	"time"

	"github.com/harshit.sidhwa/SettleX/internal/database"
)

type Config struct {
	Server   ServerConfig      `toml:"server"`
	Database database.DBConfig `toml:"database"`
	Logging  LoggerConfig      `toml:"logging"`
}

type ServerConfig struct {
	Host         string        `toml:"host"`
	Port         int           `toml:"port"`
	ReadTimeout  time.Duration `toml:"read_timeout"`
	WriteTimeout time.Duration `toml:"write_timeout"`
	IdleTimeout  time.Duration `toml:"idle_timeout"`
}

type LoggerConfig struct {
	Level string `toml:"level"`
}

func GetConfigPath() string {
	// Check for environment-specific config
	if env := os.Getenv("APP_ENV"); env == "local" {
		return "config/local.toml"
	}

	// Check if config file specified via env var
	if configPath := os.Getenv("CONFIG_PATH"); configPath != "" {
		return configPath
	}

	// Default config
	return "config/config.toml"
}
