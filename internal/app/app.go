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
	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/password"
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

	sqlStore := store.NewSQLStore(db, dialect)
	hasher := password.NewHasher()

	if err := seedOperator(context.Background(), sqlStore, hasher, cfg.Auth.Seed, logger); err != nil {
		return err
	}

	router, err := buildRouter(sqlStore, hasher, cfg, webFS, logger)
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

func buildRouter(sqlStore *store.SQLStore, hasher *password.Hasher, cfg *config.Config, webFS fs.FS, logger *slog.Logger) (http.Handler, error) {
	renderer, err := view.New(webFS)
	if err != nil {
		return nil, fmt.Errorf("build view: %w", err)
	}

	svc := service.New(sqlStore, random.NewTokenGenerator(tokenSize), hasher, time.Now, cfg.SessionTTL())
	csrf := handler.NewCSRF(random.NewTokenGenerator(tokenSize))
	h := handler.New(svc, renderer, csrf, logger)

	return h.Routes(webFS), nil
}

// passwordHasher est la dépendance minimale de seedOperator pour hacher un mot
// de passe (injectable pour les tests).
type passwordHasher interface {
	Hash(plain string) (string, error)
}

// operatorSeeder est la dépendance minimale de seedOperator pour inspecter et
// créer des opérateurs (injectable pour les tests).
type operatorSeeder interface {
	CountOperators(ctx context.Context) (int, error)
	CreateOperator(ctx context.Context, o *model.Operator) error
}

// seedOperator crée l'opérateur initial décrit par `seed` si aucun opérateur
// n'existe encore.
func seedOperator(ctx context.Context, st operatorSeeder, hasher passwordHasher, seed config.SeedConfig, logger *slog.Logger) error {
	count, err := st.CountOperators(ctx)
	if err != nil {
		return fmt.Errorf("count operators: %w", err)
	}
	if count > 0 {
		return nil
	}
	if seed.Email == "" {
		return nil
	}

	hash, err := hasher.Hash(seed.Password)
	if err != nil {
		return fmt.Errorf("hash seed password: %w", err)
	}

	operator := &model.Operator{
		Email:        seed.Email,
		FirstName:    seed.FirstName,
		LastName:     seed.LastName,
		PasswordHash: hash,
		Active:       true,
		CreatedAt:    time.Now(),
	}
	if err := st.CreateOperator(ctx, operator); err != nil {
		return fmt.Errorf("create seed operator: %w", err)
	}

	logger.Info("seeded default operator", "email", seed.Email)
	return nil
}

func serve(server *http.Server) error {
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
