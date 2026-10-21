package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"osl.ifapme.be/internal/model"
)

// SQLStore est l'implémentation SQL de TicketStore, commune à tous les
// dialectes supportés.
type SQLStore struct {
	db      *sql.DB
	dialect Dialect
}

// NewSQLStore construit un store adossé au pool de connexions et au dialecte.
func NewSQLStore(db *sql.DB, dialect Dialect) *SQLStore {
	return &SQLStore{db: db, dialect: dialect}
}

const insertTicketSQL = `INSERT INTO tickets
	(public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

// CreateTicket insère un nouveau ticket.
func (s *SQLStore) CreateTicket(ctx context.Context, t *model.Ticket) error {
	query := s.dialect.Rebind(insertTicketSQL)

	_, err := s.db.ExecContext(ctx, query,
		t.PublicToken,
		t.Title,
		t.Description,
		t.ReporterName,
		t.ReporterEmail,
		string(t.Status),
		t.CreatedAt.Format(time.RFC3339),
		t.UpdatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert ticket: %w", err)
	}

	return nil
}

const selectTicketByTokenSQL = `SELECT
	id, public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at
	FROM tickets WHERE public_token = ?`

// GetTicketByToken renvoie le ticket correspondant au jeton public, ou
// ErrNotFound si aucun ticket ne correspond.
func (s *SQLStore) GetTicketByToken(ctx context.Context, token string) (*model.Ticket, error) {
	query := s.dialect.Rebind(selectTicketByTokenSQL)

	row := s.db.QueryRowContext(ctx, query, token)

	var (
		t                    model.Ticket
		status               string
		createdAt, updatedAt string
	)
	if err := row.Scan(
		&t.ID,
		&t.PublicToken,
		&t.Title,
		&t.Description,
		&t.ReporterName,
		&t.ReporterEmail,
		&status,
		&createdAt,
		&updatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan ticket: %w", err)
	}

	t.Status = model.Status(status)

	parsedCreated, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse created_at: %w", err)
	}
	t.CreatedAt = parsedCreated

	parsedUpdated, err := time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse updated_at: %w", err)
	}
	t.UpdatedAt = parsedUpdated

	return &t, nil
}
