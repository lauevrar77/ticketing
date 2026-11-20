// Package app assemble et démarre l'application. C'est le seul endroit qui
// connaît les types concrets de chaque couche (composition root).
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

	"osl.ifapme.be/controllers"
	accountcontroller "osl.ifapme.be/controllers/account"
	authcontroller "osl.ifapme.be/controllers/auth"
	operatorcontroller "osl.ifapme.be/controllers/operator"
	ticketcontroller "osl.ifapme.be/controllers/ticket"
	"osl.ifapme.be/infrastructure/config"
	"osl.ifapme.be/infrastructure/database"
	"osl.ifapme.be/infrastructure/database/postgres"
	"osl.ifapme.be/infrastructure/database/sqlite"
	"osl.ifapme.be/infrastructure/security"
	"osl.ifapme.be/infrastructure/view"
	"osl.ifapme.be/models"
	authservice "osl.ifapme.be/services/auth"
	operatorservice "osl.ifapme.be/services/operator"
	ticketservice "osl.ifapme.be/services/ticket"
)

const tokenSize = 16

// Les ouvreurs de base sont des variables pour permettre leur remplacement
// dans les tests (les erreurs d'ouverture sont sinon difficiles à provoquer).
var (
	openSQLite   = sqlite.Open
	openPostgres = postgres.Open
)

// Run ouvre la base de données, applique les migrations, assemble le routeur et
// démarre le serveur HTTP.
func Run(cfg *config.Config, logger *slog.Logger) error {
	db, queries, err := openDatabase(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	return run(cfg, db, queries, logger, os.DirFS("web"))
}

// openDatabase ouvre la base du backend configuré et renvoie son jeu de
// requêtes concret.
func openDatabase(cfg *config.Config) (*sql.DB, database.Queries, error) {
	switch cfg.Database.Driver {
	case "sqlite":
		db, err := openSQLite(cfg.Database.SQLite.Path)
		if err != nil {
			return nil, nil, err
		}
		return db, sqlite.Queries{}, nil
	case "postgres":
		db, err := openPostgres(cfg.Database.Postgres.DSN)
		if err != nil {
			return nil, nil, err
		}
		return db, postgres.Queries{}, nil
	default:
		return nil, nil, fmt.Errorf("unsupported database driver %q", cfg.Database.Driver)
	}
}

// run migre la base, crée le premier opérateur si nécessaire, assemble le
// routeur et sert les requêtes HTTP.
func run(cfg *config.Config, db *sql.DB, queries database.Queries, logger *slog.Logger, webFS fs.FS) error {
	if err := database.Migrate(context.Background(), db, queries); err != nil {
		return err
	}

	store := database.New(db, queries)
	hasher := security.NewHasher()

	if err := seedOperator(context.Background(), store, hasher, cfg.Auth.Seed, logger); err != nil {
		return err
	}

	router, err := buildRouter(store, hasher, cfg, webFS, logger)
	if err != nil {
		return err
	}

	server := newServer(cfg.Server.Addr, router)

	logger.Info("server starting", "addr", cfg.Server.Addr)

	return serve(server)
}

// newServer construit le serveur HTTP avec un délai de lecture d'en-têtes.
func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
}

// buildRouter assemble les services, les contrôleurs et le routeur.
func buildRouter(store *database.Store, hasher *security.Hasher, cfg *config.Config, webFS fs.FS, logger *slog.Logger) (http.Handler, error) {
	renderer, err := view.New(webFS)
	if err != nil {
		return nil, fmt.Errorf("build view: %w", err)
	}

	tokens := security.NewTokenGenerator(tokenSize)

	tickets := ticketservice.New(store, tokens, time.Now)
	auth := authservice.New(store, store, tokens, hasher, time.Now, cfg.SessionTTL())
	operators := operatorservice.New(store, tokens, hasher, time.Now)

	base := controllers.New(renderer, security.NewCSRF(tokens), logger)

	authController := authcontroller.New(base, auth)
	ticketController := ticketcontroller.New(base, tickets)
	operatorController := operatorcontroller.New(base, operators)
	accountController := accountcontroller.New(base, operators)

	return newRouter(authController, ticketController, operatorController, accountController, webFS), nil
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
	CreateOperator(ctx context.Context, operator *models.Operator) error
}

// seedOperator crée l'opérateur initial décrit par `seed` si aucun opérateur
// n'existe encore.
func seedOperator(ctx context.Context, seeder operatorSeeder, hasher passwordHasher, seed config.SeedConfig, logger *slog.Logger) error {
	count, err := seeder.CountOperators(ctx)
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

	operator := &models.Operator{
		Email:        seed.Email,
		FirstName:    seed.FirstName,
		LastName:     seed.LastName,
		PasswordHash: hash,
		Active:       true,
		CreatedAt:    time.Now(),
	}
	if err := seeder.CreateOperator(ctx, operator); err != nil {
		return fmt.Errorf("create seed operator: %w", err)
	}

	logger.Info("seeded default operator", "email", seed.Email)
	return nil
}

// serve démarre le serveur et attend son arrêt.
func serve(server *http.Server) error {
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
