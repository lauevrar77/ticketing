// Package config charge et valide la configuration de l'application depuis un
// fichier YAML.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config est la configuration racine de l'application.
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Logging  LoggingConfig  `yaml:"logging"`
}

// ServerConfig paramètre le serveur HTTP.
type ServerConfig struct {
	Addr string `yaml:"addr"`
}

// DatabaseConfig décrit la base de données à utiliser.
type DatabaseConfig struct {
	Driver   string         `yaml:"driver"`
	SQLite   SQLiteConfig   `yaml:"sqlite"`
	Postgres PostgresConfig `yaml:"postgres"`
}

// SQLiteConfig paramètre le backend SQLite.
type SQLiteConfig struct {
	Path string `yaml:"path"`
}

// PostgresConfig paramètre le backend PostgreSQL.
type PostgresConfig struct {
	DSN string `yaml:"dsn"`
}

// LoggingConfig paramètre le logging.
type LoggingConfig struct {
	Level string `yaml:"level"`
}

// Load lit le fichier YAML indiqué, applique les valeurs par défaut puis
// valide le résultat.
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file %q: %w", path, err)
	}

	cfg.applyDefaults()

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Server.Addr == "" {
		c.Server.Addr = ":8080"
	}
	if c.Database.Driver == "" {
		c.Database.Driver = "sqlite"
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
}

func (c *Config) validate() error {
	switch c.Database.Driver {
	case "sqlite":
		if c.Database.SQLite.Path == "" {
			return fmt.Errorf("database.sqlite.path is required when driver is sqlite")
		}
	case "postgres":
		if c.Database.Postgres.DSN == "" {
			return fmt.Errorf("database.postgres.dsn is required when driver is postgres")
		}
	default:
		return fmt.Errorf("unsupported database driver %q (expected sqlite or postgres)", c.Database.Driver)
	}
	return nil
}

// DSN renvoie la chaîne de connexion correspondant au driver configuré.
func (c *Config) DSN() string {
	switch c.Database.Driver {
	case "postgres":
		return c.Database.Postgres.DSN
	default:
		return c.Database.SQLite.Path
	}
}
