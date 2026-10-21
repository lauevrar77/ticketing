package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
