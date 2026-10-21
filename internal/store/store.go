// Package store implémente la persistance des tickets en SQL brut, sans ORM,
// et supporte SQLite ainsi que PostgreSQL via un dialecte.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"osl.ifapme.be/internal/model"
)

// ErrNotFound est renvoyé lorsqu'un ticket n'existe pas.
var ErrNotFound = errors.New("ticket not found")

// TicketStore décrit les opérations de persistance des tickets.
type TicketStore interface {
	CreateTicket(ctx context.Context, t *model.Ticket) error
	GetTicketByToken(ctx context.Context, token string) (*model.Ticket, error)
}

// Open crée un pool de connexions pour le driver demandé et renvoie le dialecte
// associé. La connexion n'est pas établie immédiatement.
func Open(driver, dsn string) (*sql.DB, Dialect, error) {
	return open(driver, dsn, sql.Open)
}

func open(driver, dsn string, openFn func(string, string) (*sql.DB, error)) (*sql.DB, Dialect, error) {
	dialect, err := parseDialect(driver)
	if err != nil {
		return nil, 0, err
	}

	db, err := openFn(dialect.DriverName(), dsn)
	if err != nil {
		return nil, 0, fmt.Errorf("open database: %w", err)
	}

	return db, dialect, nil
}

func parseDialect(driver string) (Dialect, error) {
	switch driver {
	case "sqlite":
		return SQLite, nil
	case "postgres":
		return Postgres, nil
	default:
		return 0, fmt.Errorf("unsupported database driver %q (expected sqlite or postgres)", driver)
	}
}

// Migrate crée les tables nécessaires si elles n'existent pas encore.
func Migrate(ctx context.Context, db *sql.DB, dialect Dialect) error {
	for _, statement := range dialect.Schema() {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply migration: %w", err)
		}
	}
	return nil
}
