// Package ticket contient la logique métier des tickets.
package ticket

import (
	"context"
	"fmt"
	"strings"
	"time"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

// MaxTitleLength est la longueur maximale autorisée pour un titre.
const MaxTitleLength = 120

// Service orchestre la création, la consultation et la mise à jour des tickets.
type Service struct {
	repository services.TicketRepository
	tokens     services.TokenGenerator
	now        func() time.Time
}

// New construit le service des tickets.
func New(repository services.TicketRepository, tokens services.TokenGenerator, now func() time.Time) *Service {
	return &Service{repository: repository, tokens: tokens, now: now}
}

// Create valide la saisie, génère le jeton public et persiste le ticket.
func (s *Service) Create(ctx context.Context, in models.NewTicket) (*models.Ticket, error) {
	if err := validateNew(in); err != nil {
		return nil, err
	}

	token, err := s.tokens.Token()
	if err != nil {
		return nil, fmt.Errorf("create ticket token: %w", err)
	}

	now := s.now()
	ticket := &models.Ticket{
		PublicToken:   token,
		Title:         strings.TrimSpace(in.Title),
		Description:   strings.TrimSpace(in.Description),
		ReporterName:  strings.TrimSpace(in.ReporterName),
		ReporterEmail: strings.TrimSpace(in.ReporterEmail),
		Status:        models.StatusNew,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repository.CreateTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("persist ticket: %w", err)
	}

	return ticket, nil
}

// Get renvoie le ticket correspondant à son jeton public.
func (s *Service) Get(ctx context.Context, token string) (*models.Ticket, error) {
	if token == "" {
		return nil, services.ErrInvalidToken
	}
	return s.repository.GetTicketByToken(ctx, token)
}

// ListTickets renvoie tous les tickets, du plus récent au plus ancien.
func (s *Service) ListTickets(ctx context.Context) ([]*models.Ticket, error) {
	tickets, err := s.repository.ListTickets(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tickets: %w", err)
	}
	return tickets, nil
}

// Search renvoie les tickets dont le titre contient le terme, du plus récent
// au plus ancien.
func (s *Service) Search(ctx context.Context, term string) ([]*models.Ticket, error) {
	tickets, err := s.repository.SearchTickets(ctx, term)
	if err != nil {
		return nil, fmt.Errorf("search tickets: %w", err)
	}
	return tickets, nil
}

// ListComments renvoie les commentaires d'un ticket, du plus ancien au plus récent.
func (s *Service) ListComments(ctx context.Context, ticketID int64) ([]*models.Comment, error) {
	comments, err := s.repository.ListComments(ctx, ticketID)
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	return comments, nil
}

// AddComment enregistre un commentaire sur le ticket identifié par son jeton,
// sans exiger de session opérateur ni changer le statut du ticket.
func (s *Service) AddComment(ctx context.Context, token, author, body string) (*models.Comment, error) {
	ticket, err := s.Get(ctx, token)
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return nil, services.ErrCommentRequired
	}

	comment := &models.Comment{
		TicketID:  ticket.ID,
		Author:    strings.TrimSpace(author),
		Body:      trimmed,
		CreatedAt: s.now(),
	}

	if err := s.repository.CreateComment(ctx, comment); err != nil {
		return nil, fmt.Errorf("create comment: %w", err)
	}

	return comment, nil
}

// UpdateTicket change le statut d'un ticket et enregistre le commentaire associé.
func (s *Service) UpdateTicket(ctx context.Context, token, author string, status models.Status, comment string) (*models.Ticket, error) {
	ticket, err := s.Get(ctx, token)
	if err != nil {
		return nil, err
	}

	if !status.Valid() {
		return nil, services.ErrInvalidStatus
	}

	body := strings.TrimSpace(comment)
	if body == "" {
		return nil, services.ErrCommentRequired
	}

	now := s.now()
	entry := &models.Comment{
		TicketID:  ticket.ID,
		Author:    author,
		Body:      body,
		OldStatus: ticket.Status,
		NewStatus: status,
		CreatedAt: now,
	}

	if err := s.repository.UpdateTicketWithComment(ctx, ticket.ID, entry); err != nil {
		return nil, fmt.Errorf("update ticket: %w", err)
	}

	ticket.Status = status
	ticket.UpdatedAt = now

	return ticket, nil
}

// validateNew vérifie les champs obligatoires d'un nouveau ticket.
func validateNew(in models.NewTicket) error {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return services.ErrTitleRequired
	}
	if len(title) > MaxTitleLength {
		return services.ErrTitleTooLong
	}
	if strings.TrimSpace(in.Description) == "" {
		return services.ErrDescriptionRequired
	}
	return nil
}
