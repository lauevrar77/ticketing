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

// Erreurs de validation exposées aux couches supérieures.
var (
	// ErrTitleRequired : le titre est manquant.
	ErrTitleRequired = errors.New("title is required")
	// ErrTitleTooLong : le titre dépasse la longueur maximale.
	ErrTitleTooLong = errors.New("title is too long")
	// ErrDescriptionRequired : la description est manquante.
	ErrDescriptionRequired = errors.New("description is required")
	// ErrInvalidToken : le jeton fourni est vide.
	ErrInvalidToken = errors.New("invalid token")
)

// MaxTitleLength est la longueur maximale autorisée pour un titre.
const MaxTitleLength = 120

// Service orchestre la création et la consultation des tickets.
type Service struct {
	store  store.TicketStore
	tokens random.Generator
	now    func() time.Time
}

// New construit le service avec ses dépendances.
func New(st store.TicketStore, tokens random.Generator, now func() time.Time) *Service {
	return &Service{store: st, tokens: tokens, now: now}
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
