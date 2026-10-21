// Package app assemble et démarre l'application.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"time"

	"osl.ifapme.be/internal/config"
	"osl.ifapme.be/internal/handler"
	"osl.ifapme.be/internal/random"
	"osl.ifapme.be/internal/service"
	"osl.ifapme.be/internal/store"
	"osl.ifapme.be/internal/view"
)

const tokenSize = 16

// Run ouvre la base de données, applique les migrations, assemble le routeur et
// démarre le serveur HTTP.
func Run(cfg *config.Config, logger *slog.Logger) error {
	db, dialect, err := openDatabase(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	return run(cfg, db, dialect, logger, os.DirFS("web"))
}

func openDatabase(cfg *config.Config) (*sql.DB, store.Dialect, error) {
	var dsn string
	switch cfg.Database.Driver {
	case "sqlite":
		dsn = cfg.Database.SQLite.Path
	case "postgres":
		dsn = cfg.Database.Postgres.DSN
	}
	return store.Open(cfg.Database.Driver, dsn)
}

func run(cfg *config.Config, db *sql.DB, dialect store.Dialect, logger *slog.Logger, webFS fs.FS) error {
	if err := store.Migrate(context.Background(), db, dialect); err != nil {
		return err
	}

	router, err := buildRouter(db, dialect, webFS, logger)
	if err != nil {
		return err
	}

	server := newServer(cfg.Server.Addr, router)

	logger.Info("server starting", "addr", cfg.Server.Addr)

	return serve(server)
}

func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
}

func buildRouter(db *sql.DB, dialect store.Dialect, webFS fs.FS, logger *slog.Logger) (http.Handler, error) {
	renderer, err := view.New(webFS)
	if err != nil {
		return nil, fmt.Errorf("build view: %w", err)
	}

	sqlStore := store.NewSQLStore(db, dialect)
	svc := service.New(sqlStore, random.NewTokenGenerator(tokenSize), time.Now)
	csrf := handler.NewCSRF(random.NewTokenGenerator(tokenSize))
	h := handler.New(svc, renderer, csrf, logger)

	return h.Routes(webFS), nil
}

func serve(server *http.Server) error {
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
