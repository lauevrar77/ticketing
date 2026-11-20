package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func TestLoadAppliesDefaults(t *testing.T) {
	path := writeFile(t, "config.yaml", "database:\n  sqlite:\n    path: data/test.db\n")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Server.Addr != ":8080" {
		t.Errorf("default addr = %q, want %q", cfg.Server.Addr, ":8080")
	}
	if cfg.Database.Driver != "sqlite" {
		t.Errorf("default driver = %q, want %q", cfg.Database.Driver, "sqlite")
	}
	if cfg.Logging.Level != "info" {
		t.Errorf("default level = %q, want %q", cfg.Logging.Level, "info")
	}
}

func TestLoadKeepsExplicitValues(t *testing.T) {
	path := writeFile(t, "config.yaml", strings.Join([]string{
		"server:",
		"  addr: \"127.0.0.1:9000\"",
		"database:",
		"  driver: postgres",
		"  postgres:",
		"    dsn: postgres://localhost/db",
		"logging:",
		"  level: debug",
		"",
	}, "\n"))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Server.Addr != "127.0.0.1:9000" {
		t.Errorf("addr = %q, want explicit value", cfg.Server.Addr)
	}
	if cfg.Database.Driver != "postgres" {
		t.Errorf("driver = %q, want postgres", cfg.Database.Driver)
	}
	if cfg.Logging.Level != "debug" {
		t.Errorf("level = %q, want debug", cfg.Logging.Level)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	if err == nil {
		t.Fatal("Load with missing file should fail")
	}
	if !strings.Contains(err.Error(), "read config file") {
		t.Errorf("error = %v, want read error", err)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	path := writeFile(t, "config.yaml", "database: [\n")

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load with invalid yaml should fail")
	}
	if !strings.Contains(err.Error(), "parse config file") {
		t.Errorf("error = %v, want parse error", err)
	}
}

func TestValidateSQLiteRequiresPath(t *testing.T) {
	path := writeFile(t, "config.yaml", "database:\n  driver: sqlite\n")

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load should fail when sqlite path missing")
	}
	if !strings.Contains(err.Error(), "database.sqlite.path") {
		t.Errorf("error = %v, want sqlite path error", err)
	}
}

func TestValidatePostgresRequiresDSN(t *testing.T) {
	path := writeFile(t, "config.yaml", "database:\n  driver: postgres\n")

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load should fail when postgres dsn missing")
	}
	if !strings.Contains(err.Error(), "database.postgres.dsn") {
		t.Errorf("error = %v, want postgres dsn error", err)
	}
}

func TestValidateRejectsUnknownDriver(t *testing.T) {
	path := writeFile(t, "config.yaml", "database:\n  driver: mysql\n")

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load should fail for unsupported driver")
	}
	if !strings.Contains(err.Error(), "unsupported database driver") {
		t.Errorf("error = %v, want unsupported driver error", err)
	}
}

func TestDSN(t *testing.T) {
	sqliteCfg := &Config{Database: DatabaseConfig{
		Driver: "sqlite",
		SQLite: SQLiteConfig{Path: "data/x.db"},
	}}
	if got := sqliteCfg.DSN(); got != "data/x.db" {
		t.Errorf("sqlite DSN = %q, want data/x.db", got)
	}

	pgCfg := &Config{Database: DatabaseConfig{
		Driver:   "postgres",
		Postgres: PostgresConfig{DSN: "postgres://pg/db"},
	}}
	if got := pgCfg.DSN(); got != "postgres://pg/db" {
		t.Errorf("postgres DSN = %q, want postgres://pg/db", got)
	}
}

func TestLoadAppliesAuthDefaults(t *testing.T) {
	path := writeFile(t, "config.yaml", "database:\n  sqlite:\n    path: data/test.db\n")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Auth.SessionTTL != defaultSessionTTL {
		t.Errorf("default session ttl = %q, want %q", cfg.Auth.SessionTTL, defaultSessionTTL)
	}
	if cfg.Auth.Seed.Email != defaultSeedEmail {
		t.Errorf("default seed email = %q, want %q", cfg.Auth.Seed.Email, defaultSeedEmail)
	}
	if cfg.Auth.Seed.Password != defaultSeedPassword {
		t.Errorf("default seed password = %q, want %q", cfg.Auth.Seed.Password, defaultSeedPassword)
	}
	if cfg.Auth.Seed.FirstName != defaultSeedFirstName {
		t.Errorf("default seed first name = %q, want %q", cfg.Auth.Seed.FirstName, defaultSeedFirstName)
	}
	if cfg.Auth.Seed.LastName != defaultSeedLastName {
		t.Errorf("default seed last name = %q, want %q", cfg.Auth.Seed.LastName, defaultSeedLastName)
	}
}

func TestLoadKeepsExplicitAuth(t *testing.T) {
	path := writeFile(t, "config.yaml", strings.Join([]string{
		"database:",
		"  sqlite:",
		"    path: data/test.db",
		"auth:",
		"  session_ttl: \"2h\"",
		"  seed:",
		"    email: custom@example.org",
		"    password: s3cret",
		"    first_name: Grace",
		"    last_name: Hopper",
		"",
	}, "\n"))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Auth.SessionTTL != "2h" {
		t.Errorf("session ttl = %q, want 2h", cfg.Auth.SessionTTL)
	}
	if cfg.Auth.Seed.Email != "custom@example.org" {
		t.Errorf("seed email = %q, want custom@example.org", cfg.Auth.Seed.Email)
	}
	if cfg.Auth.Seed.Password != "s3cret" {
		t.Errorf("seed password = %q, want s3cret", cfg.Auth.Seed.Password)
	}
	if cfg.Auth.Seed.FirstName != "Grace" || cfg.Auth.Seed.LastName != "Hopper" {
		t.Errorf("seed names = %q %q, want Grace Hopper", cfg.Auth.Seed.FirstName, cfg.Auth.Seed.LastName)
	}
}

func TestValidateRejectsInvalidSessionTTL(t *testing.T) {
	path := writeFile(t, "config.yaml", strings.Join([]string{
		"database:",
		"  sqlite:",
		"    path: data/test.db",
		"auth:",
		"  session_ttl: not-a-duration",
		"",
	}, "\n"))

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load should fail with an invalid session ttl")
	}
	if !strings.Contains(err.Error(), "auth.session_ttl") {
		t.Errorf("error = %v, want session_ttl error", err)
	}
}

func TestValidateRequiresSeedPassword(t *testing.T) {
	path := writeFile(t, "config.yaml", strings.Join([]string{
		"database:",
		"  sqlite:",
		"    path: data/test.db",
		"auth:",
		"  seed:",
		"    email: custom@example.org",
		"",
	}, "\n"))

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load should fail when a seed email has no password")
	}
	if !strings.Contains(err.Error(), "auth.seed.password") {
		t.Errorf("error = %v, want seed password error", err)
	}
}

func TestSessionTTL(t *testing.T) {
	valid := &Config{Auth: AuthConfig{SessionTTL: "3h"}}
	if got := valid.SessionTTL(); got != 3*time.Hour {
		t.Errorf("SessionTTL = %v, want 3h", got)
	}

	invalid := &Config{Auth: AuthConfig{SessionTTL: "not-a-duration"}}
	if got := invalid.SessionTTL(); got != 24*time.Hour {
		t.Errorf("SessionTTL with invalid value = %v, want 24h", got)
	}

	nonPositive := &Config{Auth: AuthConfig{SessionTTL: "0s"}}
	if got := nonPositive.SessionTTL(); got != 24*time.Hour {
		t.Errorf("SessionTTL with non-positive value = %v, want 24h", got)
	}
}
