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

// ErrNotFound est renvoyé lorsqu'un enregistrement demandé n'existe pas.
var ErrNotFound = errors.New("not found")

// TicketStore décrit les opérations de persistance des tickets.
type TicketStore interface {
	CreateTicket(ctx context.Context, t *model.Ticket) error
	GetTicketByToken(ctx context.Context, token string) (*model.Ticket, error)
	ListTickets(ctx context.Context) ([]*model.Ticket, error)
	UpdateTicketWithComment(ctx context.Context, ticketID int64, c *model.Comment) error
	ListComments(ctx context.Context, ticketID int64) ([]*model.Comment, error)
}

// OperatorStore décrit les opérations de persistance des opérateurs.
type OperatorStore interface {
	CreateOperator(ctx context.Context, o *model.Operator) error
	GetOperatorByEmail(ctx context.Context, email string) (*model.Operator, error)
	GetOperatorByID(ctx context.Context, id int64) (*model.Operator, error)
	ListOperators(ctx context.Context) ([]*model.Operator, error)
	CountOperators(ctx context.Context) (int, error)
	UpdateOperatorPassword(ctx context.Context, id int64, passwordHash string) error
	SetOperatorActive(ctx context.Context, id int64, active bool) error
}

// SessionStore décrit les opérations de persistance des sessions.
type SessionStore interface {
	CreateSession(ctx context.Context, s *model.Session) error
	GetSession(ctx context.Context, token string) (*model.Session, error)
	DeleteSession(ctx context.Context, token string) error
}

// Store regroupe toutes les opérations de persistance de l'application.
type Store interface {
	TicketStore
	OperatorStore
	SessionStore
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

// columnAddition décrit l'ajout idempotent d'une colonne à une table existante
// (les CREATE TABLE IF NOT EXISTS ne modifient pas les tables déjà créées).
type columnAddition struct {
	table      string
	column     string
	definition string
}

var columnAdditions = []columnAddition{
	{
		table:      "operators",
		column:     "active",
		definition: "ALTER TABLE operators ADD COLUMN active INTEGER NOT NULL DEFAULT 1",
	},
}

// Migrate crée les tables nécessaires si elles n'existent pas encore, puis
// ajoute les colonnes manquantes sur les tables existantes.
func Migrate(ctx context.Context, db *sql.DB, dialect Dialect) error {
	for _, statement := range dialect.Schema() {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply migration: %w", err)
		}
	}

	return applyColumnAdditions(ctx, db, dialect, columnAdditions)
}

// applyColumnAdditions ajoute chaque colonne manquante d'une liste.
func applyColumnAdditions(ctx context.Context, db *sql.DB, dialect Dialect, additions []columnAddition) error {
	for _, addition := range additions {
		exists, err := columnExists(ctx, db, dialect, addition.table, addition.column)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := db.ExecContext(ctx, addition.definition); err != nil {
				return fmt.Errorf("add column %s.%s: %w", addition.table, addition.column, err)
			}
		}
	}

	return nil
}

// columnExists indique si `table` possède déjà une colonne `column`.
func columnExists(ctx context.Context, db *sql.DB, dialect Dialect, table, column string) (bool, error) {
	var count int
	query := dialect.Rebind(dialect.ColumnExistsQuery(table))
	if err := db.QueryRowContext(ctx, query, column).Scan(&count); err != nil {
		return false, fmt.Errorf("check column %s.%s: %w", table, column, err)
	}
	return count > 0, nil
}
