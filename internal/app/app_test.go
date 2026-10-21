package app

import (
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"osl.ifapme.be/internal/config"
	"osl.ifapme.be/internal/store"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func sqliteConfig(t *testing.T) *config.Config {
	t.Helper()
	return &config.Config{
		Server: config.ServerConfig{Addr: "localhost"},
		Database: config.DatabaseConfig{
			Driver: "sqlite",
			SQLite: config.SQLiteConfig{Path: filepath.Join(t.TempDir(), "test.db")},
		},
	}
}

func openTestDB(t *testing.T, cfg *config.Config) *sql.DB {
	t.Helper()
	db, _, err := store.Open("sqlite", cfg.Database.SQLite.Path)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestOpenDatabaseSQLite(t *testing.T) {
	cfg := sqliteConfig(t)

	db, dialect, err := openDatabase(cfg)
	if err != nil {
		t.Fatalf("openDatabase returned error: %v", err)
	}
	defer db.Close()

	if dialect != store.SQLite {
		t.Errorf("dialect = %v, want SQLite", dialect)
	}
}

func TestOpenDatabasePostgres(t *testing.T) {
	cfg := &config.Config{Database: config.DatabaseConfig{
		Driver:   "postgres",
		Postgres: config.PostgresConfig{DSN: "postgres://localhost/db?sslmode=disable"},
	}}

	db, dialect, err := openDatabase(cfg)
	if err != nil {
		t.Fatalf("openDatabase returned error: %v", err)
	}
	defer db.Close()

	if dialect != store.Postgres {
		t.Errorf("dialect = %v, want Postgres", dialect)
	}
}

func TestOpenDatabaseUnsupportedDriver(t *testing.T) {
	cfg := &config.Config{Database: config.DatabaseConfig{Driver: "mysql"}}

	_, _, err := openDatabase(cfg)
	if err == nil {
		t.Fatal("openDatabase with unsupported driver should fail")
	}
}

func TestBuildRouterSuccess(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)

	router, err := buildRouter(db, store.SQLite, os.DirFS("../../web"), testLogger())
	if err != nil {
		t.Fatalf("buildRouter returned error: %v", err)
	}
	if router == nil {
		t.Fatal("router is nil")
	}
}

func TestBuildRouterInvalidTemplates(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)

	fsys := fstest.MapFS{
		"templates/partials.html":   &fstest.MapFile{Data: []byte(`{{ define "p" }}{{ .Broken `)},
		"templates/ticket/new.html": &fstest.MapFile{Data: []byte(`{{ define "x" }}x{{ end }}`)},
	}

	_, err := buildRouter(db, store.SQLite, fsys, testLogger())
	if err == nil {
		t.Fatal("buildRouter should fail with invalid templates")
	}
	if !strings.Contains(err.Error(), "build view") {
		t.Errorf("error = %v, want build view error", err)
	}
}

func TestNewServer(t *testing.T) {
	handler := http.NewServeMux()

	server := newServer("127.0.0.1:8081", handler)

	if server.Addr != "127.0.0.1:8081" {
		t.Errorf("Addr = %q, want 127.0.0.1:8081", server.Addr)
	}
	if server.Handler != handler {
		t.Error("Handler should be the provided handler")
	}
	if server.ReadHeaderTimeout != 10*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want %v", server.ReadHeaderTimeout, 10*time.Second)
	}
}

func TestServeReturnsNilWhenServerClosed(t *testing.T) {
	server := &http.Server{}
	_ = server.Close()

	if err := serve(server); err != nil {
		t.Errorf("serve returned error: %v, want nil", err)
	}
}

func TestServeReturnsListenError(t *testing.T) {
	server := &http.Server{Addr: "localhost"} // port manquant -> erreur net.Listen

	err := serve(server)
	if err == nil {
		t.Fatal("serve should fail with an invalid address")
	}
	if !strings.Contains(err.Error(), "serve") {
		t.Errorf("error = %v, want serve error", err)
	}
}

func TestRunSuccessPathThenServeError(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)

	err := run(cfg, db, store.SQLite, testLogger(), os.DirFS("../../web"))
	if err == nil {
		t.Fatal("run should fail because the server address is invalid")
	}
	if !strings.Contains(err.Error(), "serve") {
		t.Errorf("error = %v, want serve error", err)
	}
}

func TestRunMigrateError(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)
	_ = db.Close()

	err := run(cfg, db, store.SQLite, testLogger(), os.DirFS("../../web"))
	if err == nil {
		t.Fatal("run should fail when migrations cannot be applied")
	}
	if !strings.Contains(err.Error(), "apply migration") {
		t.Errorf("error = %v, want migration error", err)
	}
}

func TestRunBuildRouterError(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)

	fsys := fstest.MapFS{
		"templates/partials.html":   &fstest.MapFile{Data: []byte(`{{ define "p" }}{{ .Broken `)},
		"templates/ticket/new.html": &fstest.MapFile{Data: []byte(`{{ define "x" }}x{{ end }}`)},
	}

	err := run(cfg, db, store.SQLite, testLogger(), fsys)
	if err == nil {
		t.Fatal("run should fail with invalid templates")
	}
	if !strings.Contains(err.Error(), "build view") {
		t.Errorf("error = %v, want build view error", err)
	}
}

func TestRunOpenDatabaseError(t *testing.T) {
	cfg := &config.Config{
		Server:   config.ServerConfig{Addr: "localhost"},
		Database: config.DatabaseConfig{Driver: "mysql"},
	}

	err := Run(cfg, testLogger())
	if err == nil {
		t.Fatal("Run should fail when the driver is unsupported")
	}
	if !strings.Contains(err.Error(), "unsupported database driver") {
		t.Errorf("error = %v, want unsupported driver error", err)
	}
}

func TestRunEndToEndWithInvalidAddress(t *testing.T) {
	t.Chdir("../..") // rend le répertoire web accessible

	cfg := &config.Config{
		Server: config.ServerConfig{Addr: "localhost"},
		Database: config.DatabaseConfig{
			Driver: "sqlite",
			SQLite: config.SQLiteConfig{Path: filepath.Join(t.TempDir(), "run.db")},
		},
	}

	err := Run(cfg, testLogger())
	if err == nil {
		t.Fatal("Run should fail to serve on an invalid address")
	}
	if !strings.Contains(err.Error(), "serve") {
		t.Errorf("error = %v, want serve error", err)
	}
}
