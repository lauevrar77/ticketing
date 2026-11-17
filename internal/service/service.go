// Package service contient la logique métier de gestion des tickets.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/random"
	"osl.ifapme.be/internal/store"
)

// Erreurs exposées aux couches supérieures.
var (
	// ErrTitleRequired : le titre est manquant.
	ErrTitleRequired = errors.New("title is required")
	// ErrTitleTooLong : le titre dépasse la longueur maximale.
	ErrTitleTooLong = errors.New("title is too long")
	// ErrDescriptionRequired : la description est manquante.
	ErrDescriptionRequired = errors.New("description is required")
	// ErrInvalidToken : le jeton fourni est vide.
	ErrInvalidToken = errors.New("invalid token")
	// ErrInvalidCredentials : l'email est inconnu ou le mot de passe est erroné.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidSession : la session est absente, inconnue ou expirée.
	ErrInvalidSession = errors.New("invalid session")
	// ErrInvalidStatus : le statut fourni n'est pas un statut connu.
	ErrInvalidStatus = errors.New("invalid status")
	// ErrCommentRequired : le commentaire accompagnant la modification est vide.
	ErrCommentRequired = errors.New("comment is required")
	// ErrEmailRequired : l'email de l'opérateur est manquant.
	ErrEmailRequired = errors.New("email is required")
	// ErrEmailTaken : un opérateur utilise déjà cet email.
	ErrEmailTaken = errors.New("email already taken")
	// ErrPasswordTooShort : le nouveau mot de passe est trop court.
	ErrPasswordTooShort = errors.New("password is too short")
	// ErrSelfDeactivation : un opérateur ne peut pas se désactiver lui-même.
	ErrSelfDeactivation = errors.New("cannot deactivate yourself")
)

// MaxTitleLength est la longueur maximale autorisée pour un titre.
const MaxTitleLength = 120

// MinPasswordLength est la longueur minimale d'un mot de passe opérateur.
const MinPasswordLength = 8

// PasswordHasher hache et vérifie les mots de passe des opérateurs.
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Verify(encoded, plain string) bool
}

// Service orchestre la création et la consultation des tickets, ainsi que
// l'authentification et les sessions des opérateurs.
type Service struct {
	store      store.Store
	tokens     random.Generator
	hasher     PasswordHasher
	now        func() time.Time
	sessionTTL time.Duration
}

// New construit le service avec ses dépendances.
func New(st store.Store, tokens random.Generator, hasher PasswordHasher, now func() time.Time, sessionTTL time.Duration) *Service {
	return &Service{store: st, tokens: tokens, hasher: hasher, now: now, sessionTTL: sessionTTL}
}

// Create valide la saisie, génère le jeton public et persiste le ticket.
func (s *Service) Create(ctx context.Context, in model.NewTicket) (*model.Ticket, error) {
	if err := validateNew(in); err != nil {
		return nil, err
	}

	token, err := s.tokens.Token()
	if err != nil {
		return nil, fmt.Errorf("create ticket token: %w", err)
	}

	now := s.now()
	ticket := &model.Ticket{
		PublicToken:   token,
		Title:         strings.TrimSpace(in.Title),
		Description:   strings.TrimSpace(in.Description),
		ReporterName:  strings.TrimSpace(in.ReporterName),
		ReporterEmail: strings.TrimSpace(in.ReporterEmail),
		Status:        model.StatusNew,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.store.CreateTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("persist ticket: %w", err)
	}

	return ticket, nil
}

// Get renvoie le ticket correspondant à un jeton public.
func (s *Service) Get(ctx context.Context, token string) (*model.Ticket, error) {
	if token == "" {
		return nil, ErrInvalidToken
	}
	return s.store.GetTicketByToken(ctx, token)
}

// ListTickets renvoie tous les tickets, du plus récent au plus ancien.
func (s *Service) ListTickets(ctx context.Context) ([]*model.Ticket, error) {
	tickets, err := s.store.ListTickets(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tickets: %w", err)
	}
	return tickets, nil
}

// ListComments renvoie les commentaires d'un ticket, du plus ancien au plus
// récent.
func (s *Service) ListComments(ctx context.Context, ticketID int64) ([]*model.Comment, error) {
	comments, err := s.store.ListComments(ctx, ticketID)
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	return comments, nil
}

// UpdateTicket change le statut d'un ticket et enregistre le commentaire qui
// l'accompagne. Le statut doit être valide et le commentaire non vide.
func (s *Service) UpdateTicket(ctx context.Context, token, author string, status model.Status, comment string) (*model.Ticket, error) {
	ticket, err := s.Get(ctx, token)
	if err != nil {
		return nil, err
	}

	if !status.Valid() {
		return nil, ErrInvalidStatus
	}

	body := strings.TrimSpace(comment)
	if body == "" {
		return nil, ErrCommentRequired
	}

	now := s.now()
	entry := &model.Comment{
		TicketID:  ticket.ID,
		Author:    author,
		Body:      body,
		OldStatus: ticket.Status,
		NewStatus: status,
		CreatedAt: now,
	}

	if err := s.store.UpdateTicketWithComment(ctx, ticket.ID, entry); err != nil {
		return nil, fmt.Errorf("update ticket: %w", err)
	}

	ticket.Status = status
	ticket.UpdatedAt = now

	return ticket, nil
}

func validateNew(in model.NewTicket) error {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return ErrTitleRequired
	}
	if len(title) > MaxTitleLength {
		return ErrTitleTooLong
	}
	if strings.TrimSpace(in.Description) == "" {
		return ErrDescriptionRequired
	}
	return nil
}
