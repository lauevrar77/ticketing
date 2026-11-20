// Package config charge et valide la configuration de l'application depuis un
// fichier YAML.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config est la configuration racine de l'application.
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Logging  LoggingConfig  `yaml:"logging"`
	Auth     AuthConfig     `yaml:"auth"`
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

// AuthConfig paramètre l'authentification des opérateurs et leurs sessions.
type AuthConfig struct {
	// SessionTTL est la durée de vie des sessions, sous forme de chaîne
	// (`time.ParseDuration`, ex. "24h").
	SessionTTL string `yaml:"session_ttl"`
	// Seed décrit l'opérateur créé au démarrage si aucun n'existe.
	Seed SeedConfig `yaml:"seed"`
}

// SeedConfig décrit l'opérateur initial créé si la table est vide.
type SeedConfig struct {
	Email     string `yaml:"email"`
	Password  string `yaml:"password"`
	FirstName string `yaml:"first_name"`
	LastName  string `yaml:"last_name"`
}

const (
	defaultSessionTTL    = "24h"
	defaultSeedEmail     = "operateur@ifapme.be"
	defaultSeedPassword  = "password"
	defaultSeedFirstName = "Opérateur"
	defaultSeedLastName  = "Défaut"
)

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

// applyDefaults remplit les valeurs par défaut de la configuration.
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
	if c.Auth.SessionTTL == "" {
		c.Auth.SessionTTL = defaultSessionTTL
	}
	if c.Auth.Seed.Email == "" {
		c.Auth.Seed = SeedConfig{
			Email:     defaultSeedEmail,
			Password:  defaultSeedPassword,
			FirstName: defaultSeedFirstName,
			LastName:  defaultSeedLastName,
		}
	}
}

// validate vérifie la cohérence de la configuration chargée.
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

	if _, err := time.ParseDuration(c.Auth.SessionTTL); err != nil {
		return fmt.Errorf("auth.session_ttl is invalid: %w", err)
	}
	if c.Auth.Seed.Email != "" && c.Auth.Seed.Password == "" {
		return fmt.Errorf("auth.seed.password is required when auth.seed.email is set")
	}

	return nil
}

// SessionTTL renvoie la durée de vie des sessions. Une valeur absente ou
// invalide retombe sur la valeur par défaut.
func (c *Config) SessionTTL() time.Duration {
	ttl, err := time.ParseDuration(c.Auth.SessionTTL)
	if err != nil || ttl <= 0 {
		ttl, _ = time.ParseDuration(defaultSessionTTL)
	}
	return ttl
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
