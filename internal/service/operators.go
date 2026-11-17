package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/store"
)

// ChangePassword vérifie le mot de passe actuel de l'opérateur puis le
// remplace par `newPassword`.
func (s *Service) ChangePassword(ctx context.Context, operatorID int64, current, newPassword string) error {
	operator, err := s.store.GetOperatorByID(ctx, operatorID)
	if err != nil {
		return fmt.Errorf("get operator: %w", err)
	}

	if !s.hasher.Verify(operator.PasswordHash, current) {
		return ErrInvalidCredentials
	}

	if len(newPassword) < MinPasswordLength {
		return ErrPasswordTooShort
	}

	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	if err := s.store.UpdateOperatorPassword(ctx, operatorID, hash); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	return nil
}

// ListOperators renvoie tous les opérateurs, par ordre de création.
func (s *Service) ListOperators(ctx context.Context) ([]*model.Operator, error) {
	operators, err := s.store.ListOperators(ctx)
	if err != nil {
		return nil, fmt.Errorf("list operators: %w", err)
	}
	return operators, nil
}

// SetOperatorActive active ou désactive un opérateur. Un opérateur ne peut pas
// se désactiver lui-même.
func (s *Service) SetOperatorActive(ctx context.Context, actorID, targetID int64, active bool) error {
	if !active && actorID == targetID {
		return ErrSelfDeactivation
	}

	if _, err := s.store.GetOperatorByID(ctx, targetID); err != nil {
		return fmt.Errorf("get operator: %w", err)
	}

	if err := s.store.SetOperatorActive(ctx, targetID, active); err != nil {
		return fmt.Errorf("set operator active: %w", err)
	}

	return nil
}

// CreateOperator crée un opérateur actif avec un mot de passe généré. Le mot de
// passe en clair est renvoyé une seule fois, pour affichage au créateur.
func (s *Service) CreateOperator(ctx context.Context, in model.NewOperator) (*model.Operator, string, error) {
	email := strings.TrimSpace(in.Email)
	if email == "" {
		return nil, "", ErrEmailRequired
	}

	if _, err := s.store.GetOperatorByEmail(ctx, email); err == nil {
		return nil, "", ErrEmailTaken
	} else if !errors.Is(err, store.ErrNotFound) {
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

	operator := &model.Operator{
		Email:        email,
		FirstName:    strings.TrimSpace(in.FirstName),
		LastName:     strings.TrimSpace(in.LastName),
		PasswordHash: hash,
		Active:       true,
		CreatedAt:    s.now(),
	}

	if err := s.store.CreateOperator(ctx, operator); err != nil {
		return nil, "", fmt.Errorf("create operator: %w", err)
	}

	return operator, password, nil
}
