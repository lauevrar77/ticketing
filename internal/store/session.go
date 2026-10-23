package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"osl.ifapme.be/internal/model"
)

const insertSessionSQL = `INSERT INTO sessions
	(token, operator_id, created_at, expires_at)
	VALUES (?, ?, ?, ?)`

// CreateSession enregistre une nouvelle session.
func (s *SQLStore) CreateSession(ctx context.Context, session *model.Session) error {
	_, err := s.db.ExecContext(ctx, s.dialect.Rebind(insertSessionSQL),
		session.Token,
		session.OperatorID,
		session.CreatedAt.Format(time.RFC3339),
		session.ExpiresAt.Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

const selectSessionSQL = `SELECT
	token, operator_id, created_at, expires_at
	FROM sessions WHERE token = ?`

// GetSession renvoie la session correspondant au jeton, ou ErrNotFound.
func (s *SQLStore) GetSession(ctx context.Context, token string) (*model.Session, error) {
	row := s.db.QueryRowContext(ctx, s.dialect.Rebind(selectSessionSQL), token)

	var (
		session              model.Session
		createdAt, expiresAt string
	)
	if err := row.Scan(&session.Token, &session.OperatorID, &createdAt, &expiresAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan session: %w", err)
	}

	parsedCreated, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse session created_at: %w", err)
	}
	session.CreatedAt = parsedCreated

	parsedExpires, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("parse session expires_at: %w", err)
	}
	session.ExpiresAt = parsedExpires

	return &session, nil
}

const deleteSessionSQL = `DELETE FROM sessions WHERE token = ?`

// DeleteSession supprime la session correspondant au jeton. Supprimer une
// session inexistante n'est pas une erreur.
func (s *SQLStore) DeleteSession(ctx context.Context, token string) error {
	if _, err := s.db.ExecContext(ctx, s.dialect.Rebind(deleteSessionSQL), token); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
