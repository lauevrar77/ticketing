// Package auth contient la logique métier d'authentification et de session.
package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

// Service orchestre la connexion, la déconnexion et la résolution de session.
type Service struct {
	operators  services.OperatorRepository
	sessions   services.SessionRepository
	tokens     services.TokenGenerator
	hasher     services.PasswordHasher
	now        func() time.Time
	sessionTTL time.Duration
}

// New construit le service d'authentification.
func New(
	operators services.OperatorRepository,
	sessions services.SessionRepository,
	tokens services.TokenGenerator,
	hasher services.PasswordHasher,
	now func() time.Time,
	sessionTTL time.Duration,
) *Service {
	return &Service{
		operators:  operators,
		sessions:   sessions,
		tokens:     tokens,
		hasher:     hasher,
		now:        now,
		sessionTTL: sessionTTL,
	}
}

// Login vérifie les identifiants et crée une session.
//
// ⚠️ Vulnérabilité volontaire : la vérification du mot de passe se fait dans la
// requête SQL (AuthenticateOperator), construite par concaténation. Voir
// docs/vulnerabilities/sql-injection.
func (s *Service) Login(ctx context.Context, email, password string) (string, *models.Operator, error) {
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return "", nil, fmt.Errorf("hash password: %w", err)
	}

	operator, err := s.operators.AuthenticateOperator(ctx, strings.TrimSpace(email), hash)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return "", nil, services.ErrInvalidCredentials
		}
		return "", nil, fmt.Errorf("authenticate operator: %w", err)
	}

	if !operator.Active {
		return "", nil, services.ErrInvalidCredentials
	}

	token, err := s.tokens.Token()
	if err != nil {
		return "", nil, fmt.Errorf("generate session token: %w", err)
	}

	now := s.now()
	session := &models.Session{
		Token:      token,
		OperatorID: operator.ID,
		CreatedAt:  now,
		ExpiresAt:  now.Add(s.sessionTTL),
	}
	if err := s.sessions.CreateSession(ctx, session); err != nil {
		return "", nil, fmt.Errorf("persist session: %w", err)
	}

	return token, operator, nil
}

// Logout supprime la session courante.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return services.ErrInvalidSession
	}
	if err := s.sessions.DeleteSession(ctx, token); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// OperatorForSession renvoie l'opérateur associé à une session valide.
func (s *Service) OperatorForSession(ctx context.Context, token string) (*models.Operator, error) {
	if token == "" {
		return nil, services.ErrInvalidSession
	}

	session, err := s.sessions.GetSession(ctx, token)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return nil, services.ErrInvalidSession
		}
		return nil, fmt.Errorf("get session: %w", err)
	}

	if session.Expired(s.now()) {
		if err := s.sessions.DeleteSession(ctx, token); err != nil {
			return nil, fmt.Errorf("delete expired session: %w", err)
		}
		return nil, services.ErrInvalidSession
	}

	operator, err := s.operators.GetOperatorByID(ctx, session.OperatorID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return nil, services.ErrInvalidSession
		}
		return nil, fmt.Errorf("get operator: %w", err)
	}

	if !operator.Active {
		return nil, services.ErrInvalidSession
	}

	return operator, nil
}
