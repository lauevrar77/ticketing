package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

// CreateTicket insère un nouveau ticket.
func (s *Store) CreateTicket(ctx context.Context, ticket *models.Ticket) error {
	_, err := s.db.ExecContext(ctx, s.queries.InsertTicket(),
		ticket.PublicToken,
		ticket.Title,
		ticket.Description,
		ticket.ReporterName,
		ticket.ReporterEmail,
		string(ticket.Status),
		ticket.CreatedAt,
		ticket.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert ticket: %w", err)
	}
	return nil
}

// GetTicketByToken renvoie le ticket correspondant au jeton public, ou
// services.ErrNotFound si aucun ticket ne correspond.
func (s *Store) GetTicketByToken(ctx context.Context, token string) (*models.Ticket, error) {
	ticket, err := scanTicket(s.db.QueryRowContext(ctx, s.queries.SelectTicketByToken(), token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, services.ErrNotFound
		}
		return nil, err
	}
	return ticket, nil
}

// ListTickets renvoie tous les tickets, du plus récent au plus ancien.
func (s *Store) ListTickets(ctx context.Context) ([]*models.Ticket, error) {
	rows, err := s.db.QueryContext(ctx, s.queries.ListTickets())
	if err != nil {
		return nil, fmt.Errorf("query tickets: %w", err)
	}
	defer rows.Close()

	tickets := make([]*models.Ticket, 0)
	for rows.Next() {
		ticket, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, nil
}

// SearchTickets renvoie les tickets dont le titre contient le terme, du plus
// récent au plus ancien.
func (s *Store) SearchTickets(ctx context.Context, term string) ([]*models.Ticket, error) {
	rows, err := s.db.QueryContext(ctx, s.queries.SearchTickets(term))
	if err != nil {
		return nil, fmt.Errorf("search tickets: %w", err)
	}
	defer rows.Close()

	tickets := make([]*models.Ticket, 0)
	for rows.Next() {
		ticket, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, nil
}

// UpdateTicketWithComment met à jour le statut d'un ticket et enregistre le
// commentaire qui l'accompagne.
func (s *Store) UpdateTicketWithComment(ctx context.Context, ticketID int64, comment *models.Comment) error {
	if _, err := s.db.ExecContext(ctx, s.queries.UpdateTicketStatus(),
		string(comment.NewStatus),
		comment.CreatedAt,
		ticketID,
	); err != nil {
		return fmt.Errorf("update ticket status: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, s.queries.InsertComment(),
		comment.TicketID,
		comment.Author,
		comment.Body,
		string(comment.OldStatus),
		string(comment.NewStatus),
		comment.CreatedAt,
	); err != nil {
		return fmt.Errorf("insert comment: %w", err)
	}

	return nil
}

// CreateComment enregistre un commentaire isolé sur un ticket, sans changer son
// statut.
func (s *Store) CreateComment(ctx context.Context, comment *models.Comment) error {
	if _, err := s.db.ExecContext(ctx, s.queries.InsertComment(),
		comment.TicketID,
		comment.Author,
		comment.Body,
		string(comment.OldStatus),
		string(comment.NewStatus),
		comment.CreatedAt,
	); err != nil {
		return fmt.Errorf("insert comment: %w", err)
	}
	return nil
}

// ListComments renvoie les commentaires d'un ticket, du plus ancien au plus récent.
func (s *Store) ListComments(ctx context.Context, ticketID int64) ([]*models.Comment, error) {
	rows, err := s.db.QueryContext(ctx, s.queries.ListComments(), ticketID)
	if err != nil {
		return nil, fmt.Errorf("query comments: %w", err)
	}
	defer rows.Close()

	comments := make([]*models.Comment, 0)
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, nil
}

// scanTicket lit une ligne de ticket.
func scanTicket(row scanner) (*models.Ticket, error) {
	var ticket models.Ticket
	if err := row.Scan(
		&ticket.ID,
		&ticket.PublicToken,
		&ticket.Title,
		&ticket.Description,
		&ticket.ReporterName,
		&ticket.ReporterEmail,
		&ticket.Status,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &ticket, nil
}

// scanComment lit une ligne de commentaire.
func scanComment(row scanner) (*models.Comment, error) {
	var comment models.Comment
	if err := row.Scan(
		&comment.ID,
		&comment.TicketID,
		&comment.Author,
		&comment.Body,
		&comment.OldStatus,
		&comment.NewStatus,
		&comment.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &comment, nil
}
