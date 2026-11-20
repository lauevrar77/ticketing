// Package operator contient la logique métier de gestion des opérateurs.
package operator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

// MinPasswordLength est la longueur minimale d'un mot de passe opérateur.
const MinPasswordLength = 8

// Service orchestre la gestion des comptes opérateurs.
type Service struct {
	operators services.OperatorRepository
	tokens    services.TokenGenerator
	hasher    services.PasswordHasher
	now       func() time.Time
}

// New construit le service des opérateurs.
func New(
	operators services.OperatorRepository,
	tokens services.TokenGenerator,
	hasher services.PasswordHasher,
	now func() time.Time,
) *Service {
	return &Service{operators: operators, tokens: tokens, hasher: hasher, now: now}
}

// ChangePassword vérifie le mot de passe actuel puis enregistre le nouveau.
func (s *Service) ChangePassword(ctx context.Context, operatorID int64, current, newPassword string) error {
	operator, err := s.operators.GetOperatorByID(ctx, operatorID)
	if err != nil {
		return fmt.Errorf("get operator: %w", err)
	}

	if !s.hasher.Verify(operator.PasswordHash, current) {
		return services.ErrInvalidCredentials
	}

	if len(newPassword) < MinPasswordLength {
		return services.ErrPasswordTooShort
	}

	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	if err := s.operators.UpdateOperatorPassword(ctx, operatorID, hash); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	return nil
}

// ListOperators renvoie tous les opérateurs.
func (s *Service) ListOperators(ctx context.Context) ([]*models.Operator, error) {
	operators, err := s.operators.ListOperators(ctx)
	if err != nil {
		return nil, fmt.Errorf("list operators: %w", err)
	}
	return operators, nil
}

// SetOperatorActive active ou désactive un opérateur.
func (s *Service) SetOperatorActive(ctx context.Context, actorID, targetID int64, active bool) error {
	if !active && actorID == targetID {
		return services.ErrSelfDeactivation
	}

	if _, err := s.operators.GetOperatorByID(ctx, targetID); err != nil {
		return fmt.Errorf("get operator: %w", err)
	}

	if err := s.operators.SetOperatorActive(ctx, targetID, active); err != nil {
		return fmt.Errorf("set operator active: %w", err)
	}

	return nil
}

// CreateOperator crée un opérateur actif et renvoie son mot de passe en clair.
func (s *Service) CreateOperator(ctx context.Context, in models.NewOperator) (*models.Operator, string, error) {
	email := strings.TrimSpace(in.Email)
	if email == "" {
		return nil, "", services.ErrEmailRequired
	}

	if _, err := s.operators.GetOperatorByEmail(ctx, email); err == nil {
		return nil, "", services.ErrEmailTaken
	} else if !errors.Is(err, services.ErrNotFound) {
		return nil, "", fmt.Errorf("get operator: %w", err)
	}

	password, err := s.tokens.Token()
	if err != nil {
		return nil, "", fmt.Errorf("generate password: %w", err)
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return nil, "", fmt.Errorf("hash password: %w", err)
	}

	operator := &models.Operator{
		Email:        email,
		FirstName:    strings.TrimSpace(in.FirstName),
		LastName:     strings.TrimSpace(in.LastName),
		PasswordHash: hash,
		Active:       true,
		CreatedAt:    s.now(),
	}

	if err := s.operators.CreateOperator(ctx, operator); err != nil {
		return nil, "", fmt.Errorf("create operator: %w", err)
	}

	return operator, password, nil
}
