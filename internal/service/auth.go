package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/store"
)

// Login vérifie les identifiants de l'opérateur et crée une session. Il renvoie
// le jeton de session et l'opérateur authentifié.
func (s *Service) Login(ctx context.Context, email, password string) (string, *model.Operator, error) {
	operator, err := s.store.GetOperatorByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, fmt.Errorf("get operator: %w", err)
	}

	if !operator.Active {
		return "", nil, ErrInvalidCredentials
	}

	if !s.hasher.Verify(operator.PasswordHash, password) {
		return "", nil, ErrInvalidCredentials
	}

	token, err := s.tokens.Token()
	if err != nil {
		return "", nil, fmt.Errorf("generate session token: %w", err)
	}

	now := s.now()
	session := &model.Session{
		Token:      token,
		OperatorID: operator.ID,
		CreatedAt:  now,
		ExpiresAt:  now.Add(s.sessionTTL),
	}
	if err := s.store.CreateSession(ctx, session); err != nil {
		return "", nil, fmt.Errorf("persist session: %w", err)
	}

	return token, operator, nil
}

// Logout supprime la session correspondant au jeton fourni.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return ErrInvalidSession
	}
	if err := s.store.DeleteSession(ctx, token); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// OperatorForSession renvoie l'opérateur associé à une session valide, ou
// ErrInvalidSession si la session est absente, inconnue ou expirée.
func (s *Service) OperatorForSession(ctx context.Context, token string) (*model.Operator, error) {
	if token == "" {
		return nil, ErrInvalidSession
	}

	session, err := s.store.GetSession(ctx, token)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrInvalidSession
		}
		return nil, fmt.Errorf("get session: %w", err)
	}

	if session.Expired(s.now()) {
		if err := s.store.DeleteSession(ctx, token); err != nil {
			return nil, fmt.Errorf("delete expired session: %w", err)
		}
		return nil, ErrInvalidSession
	}

	operator, err := s.store.GetOperatorByID(ctx, session.OperatorID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrInvalidSession
		}
		return nil, fmt.Errorf("get operator: %w", err)
	}

	if !operator.Active {
		return nil, ErrInvalidSession
	}

	return operator, nil
}
