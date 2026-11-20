package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

// CreateSession enregistre une nouvelle session.
func (s *Store) CreateSession(ctx context.Context, session *models.Session) error {
	_, err := s.db.ExecContext(ctx, s.queries.InsertSession(),
		session.Token,
		session.OperatorID,
		session.CreatedAt,
		session.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

// GetSession renvoie la session correspondant au jeton, ou services.ErrNotFound.
func (s *Store) GetSession(ctx context.Context, token string) (*models.Session, error) {
	var session models.Session
	if err := s.db.QueryRowContext(ctx, s.queries.SelectSession(), token).Scan(
		&session.Token,
		&session.OperatorID,
		&session.CreatedAt,
		&session.ExpiresAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, services.ErrNotFound
		}
		return nil, fmt.Errorf("scan session: %w", err)
	}
	return &session, nil
}

// DeleteSession supprime une session. Supprimer une session inexistante n'est
// pas une erreur.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	if _, err := s.db.ExecContext(ctx, s.queries.DeleteSession(), token); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
