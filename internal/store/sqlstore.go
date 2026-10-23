package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"osl.ifapme.be/internal/model"
)

// SQLStore est l'implémentation SQL de Store, commune à tous les dialectes
// supportés.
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

// scanner est l'interface minimale commune à *sql.Row et *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// GetTicketByToken renvoie le ticket correspondant au jeton public, ou
// ErrNotFound si aucun ticket ne correspond.
func (s *SQLStore) GetTicketByToken(ctx context.Context, token string) (*model.Ticket, error) {
	query := s.dialect.Rebind(selectTicketByTokenSQL)

	ticket, err := scanTicket(s.db.QueryRowContext(ctx, query, token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return ticket, nil
}

const listTicketsSQL = `SELECT
	id, public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at
	FROM tickets ORDER BY created_at DESC, id DESC`

// ListTickets renvoie tous les tickets, du plus récent au plus ancien.
func (s *SQLStore) ListTickets(ctx context.Context) ([]*model.Ticket, error) {
	rows, err := s.db.QueryContext(ctx, s.dialect.Rebind(listTicketsSQL))
	if err != nil {
		return nil, fmt.Errorf("query tickets: %w", err)
	}
	defer rows.Close()

	tickets := make([]*model.Ticket, 0)
	for rows.Next() {
		ticket, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, nil
}

const updateTicketStatusSQL = `UPDATE tickets SET status = ?, updated_at = ? WHERE id = ?`

const insertCommentSQL = `INSERT INTO ticket_comments
	(ticket_id, author, body, old_status, new_status, created_at)
	VALUES (?, ?, ?, ?, ?, ?)`

// UpdateTicketWithComment met à jour le statut d'un ticket et enregistre le
// commentaire qui l'accompagne.
func (s *SQLStore) UpdateTicketWithComment(ctx context.Context, ticketID int64, c *model.Comment) error {
	if _, err := s.db.ExecContext(ctx, s.dialect.Rebind(updateTicketStatusSQL),
		string(c.NewStatus),
		c.CreatedAt.Format(time.RFC3339),
		ticketID,
	); err != nil {
		return fmt.Errorf("update ticket status: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, s.dialect.Rebind(insertCommentSQL),
		c.TicketID,
		c.Author,
		c.Body,
		string(c.OldStatus),
		string(c.NewStatus),
		c.CreatedAt.Format(time.RFC3339),
	); err != nil {
		return fmt.Errorf("insert comment: %w", err)
	}

	return nil
}

// scanTicket lit une ligne de ticket et convertit ses dates.
func scanTicket(row scanner) (*model.Ticket, error) {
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
		return nil, err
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

const listCommentsSQL = `SELECT
	id, ticket_id, author, body, old_status, new_status, created_at
	FROM ticket_comments WHERE ticket_id = ? ORDER BY created_at ASC, id ASC`

// ListComments renvoie les commentaires d'un ticket, du plus ancien au plus
// récent.
func (s *SQLStore) ListComments(ctx context.Context, ticketID int64) ([]*model.Comment, error) {
	rows, err := s.db.QueryContext(ctx, s.dialect.Rebind(listCommentsSQL), ticketID)
	if err != nil {
		return nil, fmt.Errorf("query comments: %w", err)
	}
	defer rows.Close()

	comments := make([]*model.Comment, 0)
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, nil
}

// scanComment lit une ligne de commentaire et convertit sa date.
func scanComment(row scanner) (*model.Comment, error) {
	var (
		c                    model.Comment
		oldStatus, newStatus string
		createdAt            string
	)
	if err := row.Scan(
		&c.ID,
		&c.TicketID,
		&c.Author,
		&c.Body,
		&oldStatus,
		&newStatus,
		&createdAt,
	); err != nil {
		return nil, err
	}

	c.OldStatus = model.Status(oldStatus)
	c.NewStatus = model.Status(newStatus)

	parsedCreated, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse comment created_at: %w", err)
	}
	c.CreatedAt = parsedCreated

	return &c, nil
}
